// spatial_cast streams direct hardware frames from a connected PICO Space Pro
// over ADB (`screencap --spatial`) and exposes an HTTP server with MJPEG/JPEG
// and JSON health endpoints for OBS Browser Source or local browser preview.
import Foundation
import Darwin

struct Config {
    var adbPath: String = "/opt/homebrew/bin/adb"
    var serial: String = ProcessInfo.processInfo.environment["ADB_SERIAL"] ?? ""
    var size: String = "1280x720"
    var bindHost: String = "127.0.0.1"
    var port: UInt16 = 18999
}

func resolveAdbPath(preferred: String) -> String {
    if FileManager.default.isExecutableFile(atPath: preferred) {
        return preferred
    }
    for candidate in ["/opt/homebrew/bin/adb", "/usr/local/bin/adb", "/usr/bin/adb"] {
        if FileManager.default.isExecutableFile(atPath: candidate) {
            return candidate
        }
    }
    return "adb"
}

func parseConfig() -> Config {
    var cfg = Config()
    let args = CommandLine.arguments
    var i = 1
    while i < args.count {
        switch args[i] {
        case "--serial":
            if i + 1 < args.count { cfg.serial = args[i + 1]; i += 1 }
        case "--size":
            if i + 1 < args.count { cfg.size = args[i + 1]; i += 1 }
        case "--port":
            if i + 1 < args.count, let p = UInt16(args[i + 1]) { cfg.port = p; i += 1 }
        case "--bind":
            if i + 1 < args.count { cfg.bindHost = args[i + 1]; i += 1 }
        case "--adb":
            if i + 1 < args.count { cfg.adbPath = args[i + 1]; i += 1 }
        case "-h", "--help":
            print("Usage: spatial-cast [--serial SERIAL] [--size WxH] [--port PORT] [--bind IP] [--adb PATH]")
            exit(0)
        default:
            fputs("Unknown argument: \(args[i])\n", stderr)
            exit(2)
        }
        i += 1
    }
    cfg.adbPath = resolveAdbPath(preferred: cfg.adbPath)
    return cfg
}

final class FrameBroker: @unchecked Sendable {
    private let lock = NSCondition()
    private(set) var latestJPEG = Data()
    private(set) var realFrames: UInt64 = 0
    private(set) var lastCaptureMs: Double = 0
    private(set) var lastError: String = ""
    private let startTime = CFAbsoluteTimeGetCurrent()
    private let resolution: String

    init(resolution: String) {
        self.resolution = resolution
    }

    func setError(_ msg: String) {
        lock.lock()
        lastError = msg
        lock.unlock()
    }

    func publish(jpeg: Data, ms: Double) {
        lock.lock()
        latestJPEG = jpeg
        realFrames &+= 1
        lastCaptureMs = ms
        lastError = ""
        lock.broadcast()
        lock.unlock()
    }

    func waitForNextFrame(after lastId: UInt64, timeoutSec: Double = 1.0) -> (UInt64, Data)? {
        lock.lock()
        defer { lock.unlock() }
        if realFrames == lastId || latestJPEG.isEmpty {
            _ = lock.wait(until: Date(timeIntervalSinceNow: timeoutSec))
        }
        if latestJPEG.isEmpty || realFrames == lastId {
            return nil
        }
        return (realFrames, latestJPEG)
    }

    func currentFrame(timeoutSec: Double = 3.0) -> Data? {
        lock.lock()
        defer { lock.unlock() }
        if latestJPEG.isEmpty {
            _ = lock.wait(until: Date(timeIntervalSinceNow: timeoutSec))
        }
        return latestJPEG.isEmpty ? nil : latestJPEG
    }

    func healthJSON() -> Data {
        lock.lock()
        let elapsed = max(0.001, CFAbsoluteTimeGetCurrent() - startTime)
        let fps = round((Double(realFrames) / elapsed) * 100.0) / 100.0
        let obj: [String: Any] = [
            "ok": !latestJPEG.isEmpty,
            "real_frames": realFrames,
            "real_fps": fps,
            "mode": "direct_spatial_jpeg",
            "resolution": resolution,
            "capture_ms": round(lastCaptureMs * 10.0) / 10.0,
            "bytes": latestJPEG.count,
            "last_error": lastError
        ]
        lock.unlock()
        return (try? JSONSerialization.data(withJSONObject: obj)) ?? Data("{}".utf8)
    }
}

func extractJPEG(from data: Data) -> Data? {
    guard data.count >= 4 else { return nil }
    return data.withUnsafeBytes { raw -> Data? in
        guard let ptr = raw.bindMemory(to: UInt8.self).baseAddress else { return nil }
        let n = data.count
        let startScanLimit = min(n - 1, 256)
        var startIdx = -1
        for i in 0..<startScanLimit {
            if ptr[i] == 0xFF && ptr[i + 1] == 0xD8 {
                startIdx = i
                break
            }
        }
        if startIdx < 0 { return nil }

        let endScanLow = max(startIdx + 2, n - 512)
        var endIdx = -1
        var j = n - 2
        while j >= endScanLow {
            if ptr[j] == 0xFF && ptr[j + 1] == 0xD9 {
                endIdx = j + 2
                break
            }
            j -= 1
        }
        guard endIdx > startIdx else { return nil }
        return data.subdata(in: startIdx..<endIdx)
    }
}

func captureLoop(cfg: Config, broker: FrameBroker) {
    while true {
        var sleepSec: Double = 0.0
        autoreleasepool {
            let t0 = CFAbsoluteTimeGetCurrent()
            let proc = Process()
            proc.executableURL = cfg.adbPath.contains("/")
                ? URL(fileURLWithPath: cfg.adbPath)
                : URL(fileURLWithPath: "/usr/bin/env")
            var args: [String] = []
            if !cfg.adbPath.contains("/") {
                args.append(cfg.adbPath)
            }
            if !cfg.serial.isEmpty {
                args.append(contentsOf: ["-s", cfg.serial])
            }
            args.append(contentsOf: ["exec-out", "screencap", "--spatial", "--size", cfg.size, "-j"])
            proc.arguments = args

            let outPipe = Pipe()
            let errPipe = Pipe()
            proc.standardOutput = outPipe
            proc.standardError = errPipe
            defer {
                try? outPipe.fileHandleForReading.close()
                try? outPipe.fileHandleForWriting.close()
                try? errPipe.fileHandleForReading.close()
                try? errPipe.fileHandleForWriting.close()
            }

            do {
                try proc.run()
            } catch {
                broker.setError("adb launch: \(error)")
                sleepSec = 1.0
                return
            }

            let outData = outPipe.fileHandleForReading.readDataToEndOfFile()
            let errData = errPipe.fileHandleForReading.readDataToEndOfFile()
            proc.waitUntilExit()
            let ms = (CFAbsoluteTimeGetCurrent() - t0) * 1000.0

            if let jpg = extractJPEG(from: outData), jpg.count > 1000 {
                broker.publish(jpeg: jpg, ms: ms)
            } else {
                let errText = String(data: errData.prefix(120), encoding: .utf8)?
                    .trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
                broker.setError("no jpeg len=\(outData.count) rc=\(proc.terminationStatus) err=\(errText)")
                sleepSec = proc.terminationStatus != 0 ? 1.0 : 0.2
            }
        }
        if sleepSec > 0 {
            Thread.sleep(forTimeInterval: sleepSec)
        }
    }
}

let indexHTML = """
<!doctype html>
<html>
<head>
<meta charset="utf-8">
<title>PICO Space Pro Direct Spatial Cast</title>
<style>
  html, body { margin: 0; padding: 0; width: 100%; height: 100%; background: #000; overflow: hidden; }
  img { width: 100vw; height: 100vh; object-fit: contain; display: block; }
</style>
</head>
<body>
<img id="v" src="/stream.mjpg" alt="PICO Space Pro Spatial Stream">
<script>
  (() => {
    const img = document.getElementById("v");
    let lastLoad = Date.now();
    const reconnect = () => {
      img.src = "/stream.mjpg?t=" + Date.now();
      lastLoad = Date.now();
    };
    img.addEventListener("load", () => { lastLoad = Date.now(); });
    img.addEventListener("error", () => { setTimeout(reconnect, 800); });
    setInterval(() => {
      if (Date.now() - lastLoad > 5000) reconnect();
    }, 3000);
  })();
</script>
</body>
</html>
""".data(using: .utf8)!

func sendAll(fd: Int32, data: Data) -> Bool {
    data.withUnsafeBytes { raw in
        guard let base = raw.baseAddress else { return true }
        var sent = 0
        while sent < data.count {
            let n = Darwin.send(fd, base.advanced(by: sent), data.count - sent, 0)
            if n <= 0 { return false }
            sent += n
        }
        return true
    }
}

func handleClient(_ fd: Int32, broker: FrameBroker) {
    defer { Darwin.close(fd) }
    var noSig: Int32 = 1
    setsockopt(fd, SOL_SOCKET, SO_NOSIGPIPE, &noSig, socklen_t(MemoryLayout<Int32>.size))

    var buf = [UInt8](repeating: 0, count: 4096)
    let n = Darwin.recv(fd, &buf, buf.count - 1, 0)
    guard n > 0 else { return }

    let req = String(bytes: buf[0..<n], encoding: .utf8) ?? ""
    let firstLine = req.split(separator: "\r\n", maxSplits: 1).first ?? ""
    let parts = firstLine.split(separator: " ")
    let rawPath = parts.count >= 2 ? String(parts[1]) : "/"
    let path = rawPath.split(separator: "?", maxSplits: 1).first.map(String.init) ?? "/"

    if path == "/" || path == "/index.html" {
        let hdr = "HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: \(indexHTML.count)\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n"
        _ = sendAll(fd: fd, data: Data(hdr.utf8))
        _ = sendAll(fd: fd, data: indexHTML)
    } else if path == "/health" {
        let json = broker.healthJSON()
        let hdr = "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: \(json.count)\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n"
        _ = sendAll(fd: fd, data: Data(hdr.utf8))
        _ = sendAll(fd: fd, data: json)
    } else if path == "/frame.jpg" {
        guard let jpg = broker.currentFrame() else {
            _ = sendAll(fd: fd, data: Data("HTTP/1.1 503 Service Unavailable\r\nContent-Length: 0\r\n\r\n".utf8))
            return
        }
        let hdr = "HTTP/1.1 200 OK\r\nContent-Type: image/jpeg\r\nContent-Length: \(jpg.count)\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n"
        _ = sendAll(fd: fd, data: Data(hdr.utf8))
        _ = sendAll(fd: fd, data: jpg)
    } else if path == "/stream.mjpg" {
        let hdr = "HTTP/1.1 200 OK\r\nAge: 0\r\nCache-Control: no-cache, private\r\nPragma: no-cache\r\nContent-Type: multipart/x-mixed-replace; boundary=frame\r\n\r\n"
        guard sendAll(fd: fd, data: Data(hdr.utf8)) else { return }
        var lastId: UInt64 = 0
        while true {
            guard let (newId, jpg) = broker.waitForNextFrame(after: lastId, timeoutSec: 1.0) else { continue }
            lastId = newId
            let fh = "--frame\r\nContent-Type: image/jpeg\r\nContent-Length: \(jpg.count)\r\n\r\n"
            if !sendAll(fd: fd, data: Data(fh.utf8)) || !sendAll(fd: fd, data: jpg) || !sendAll(fd: fd, data: Data("\r\n".utf8)) {
                return
            }
        }
    } else {
        _ = sendAll(fd: fd, data: Data("HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\n\r\n".utf8))
    }
}

let cfg = parseConfig()
let broker = FrameBroker(resolution: cfg.size)
signal(SIGPIPE, SIG_IGN)

DispatchQueue.global(qos: .userInteractive).async {
    captureLoop(cfg: cfg, broker: broker)
}

let srv = socket(AF_INET, SOCK_STREAM, 0)
var yes: Int32 = 1
setsockopt(srv, SOL_SOCKET, SO_REUSEADDR, &yes, socklen_t(MemoryLayout<Int32>.size))

var addr = sockaddr_in()
addr.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
addr.sin_family = sa_family_t(AF_INET)
addr.sin_port = cfg.port.bigEndian
guard inet_pton(AF_INET, cfg.bindHost, &addr.sin_addr) == 1 else {
    fputs("Invalid bind IPv4 address: \(cfg.bindHost)\n", stderr)
    exit(2)
}

let bindRc = withUnsafePointer(to: &addr) {
    $0.withMemoryRebound(to: sockaddr.self, capacity: 1) {
        Darwin.bind(srv, $0, socklen_t(MemoryLayout<sockaddr_in>.size))
    }
}
if bindRc != 0 || Darwin.listen(srv, 32) != 0 {
    perror("bind/listen")
    exit(1)
}

print("PICO Space Pro spatial cast listening on http://\(cfg.bindHost):\(cfg.port)/ (size=\(cfg.size))")
fflush(stdout)

while true {
    let client = accept(srv, nil, nil)
    if client >= 0 {
        DispatchQueue.global(qos: .userInitiated).async {
            handleClient(client, broker: broker)
        }
    }
}

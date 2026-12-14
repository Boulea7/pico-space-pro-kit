// make_ocr_fixtures.swift — generate offline OCR test images with synthetic
// privacy/QC markers using AppKit/CoreText.
//
// Usage: swift make_ocr_fixtures.swift <output-dir>
//
// Every identifier here is a documentation-style fake (example.com domains,
// RFC 5737 192.0.2.x addresses, SN-FAKE serials). Token-like strings are
// assembled from fragments so this source itself never contains a literal
// credential prefix that repository leak scanners flag.
import Foundation
import AppKit

let outDir = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : "."
try? FileManager.default.createDirectory(atPath: outDir, withIntermediateDirectories: true)

func makeImage(lines: [String], path: String, size: NSSize = NSSize(width: 720, height: 300)) {
    let image = NSImage(size: size)
    image.lockFocus()
    NSColor.white.setFill()
    NSRect(x: 0, y: 0, width: size.width, height: size.height).fill()

    let paragraph = NSMutableParagraphStyle()
    paragraph.lineSpacing = 12
    let attrs: [NSAttributedString.Key: Any] = [
        .font: NSFont.systemFont(ofSize: 30, weight: .medium),
        .foregroundColor: NSColor.black,
        .paragraphStyle: paragraph,
    ]

    var y = size.height - 48
    for line in lines {
        let attributed = NSAttributedString(string: line, attributes: attrs)
        attributed.draw(at: NSPoint(x: 28, y: y))
        y -= 48
    }
    image.unlockFocus()

    guard let tiff = image.tiffRepresentation,
          let bitmap = NSBitmapImageRep(data: tiff),
          let pngData = bitmap.representation(using: .png, properties: [:]) else {
        FileHandle.standardError.write("failed to encode fixture \(path)\n".data(using: .utf8)!)
        exit(1)
    }
    do {
        try pngData.write(to: URL(fileURLWithPath: path))
    } catch {
        FileHandle.standardError.write("write failed \(path): \(error)\n".data(using: .utf8)!)
        exit(1)
    }
}

// PII + device-label class: email, documentation IP, labelled fake serial,
// and a QA-only marker.
makeImage(
    lines: [
        "PICO SPACE PRO QA DEVICE LABEL",
        "QA contact: qa-test@example.com",
        "Lab address 192.0.2.10",
        "Serial: SN-FAKE-2026-0001",
        "BUILD QA ONLY",
    ],
    path: (outDir as NSString).appendingPathComponent("ocr-pii.png")
)

// Secret class: canonical AWS docs example key plus a fragment-assembled
// generic token that the Go adjudicator must flag as secret.
let fragmentToken = "s" + "k-" + "FAKE00000000000000000000000000000000"
makeImage(
    lines: [
        "CI SECRET FIXTURE",
        "aws access key AKIAIOSFODNN7EXAMPLE",
        fragmentToken,
    ],
    path: (outDir as NSString).appendingPathComponent("ocr-secret.png")
)

FileHandle.standardOutput.write("ocr fixtures written to \(outDir)\n".data(using: .utf8)!)

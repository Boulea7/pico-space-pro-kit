package mac

// AudioGuardSwiftSource is the zero-polling CoreAudio Swift daemon embedded into `spacepro mac audio-guard`.
// It attaches CoreAudio property listeners (kAudioHardwarePropertyDefaultInputDevice,
// kAudioHardwarePropertyDevices, kAudioDevicePropertyMute, kAudioDevicePropertyVolumeScalar)
// to prevent PICO Connect / ps_server from hijacking DefaultInput to "PICO 虚拟麦克风" or
// silently muting the user's preferred physical microphone.
const AudioGuardSwiftSource = `import CoreAudio
import Foundation

struct AudioInputSnapshot: Codable {
    let id: UInt32
    let uid: String
    let name: String
    let isDefaultInput: Bool
    let isDenied: Bool
    let isPreferred: Bool
    let muted: Bool?
    let volume: Float?
}

struct AuditSnapshot: Codable {
    let preferMic: String
    let denyPatterns: [String]
    let defaultInputID: UInt32
    let defaultInputUID: String
    let defaultInputName: String
    let defaultIsDenied: Bool
    let preferredFound: Bool
    let preferredID: UInt32?
    let preferredName: String?
    let preferredMuted: Bool?
    let preferredVolume: Float?
    let inputs: [AudioInputSnapshot]
}

final class SpaceProMicGuard {
    let preferMic: String
    let denyPatterns: [String]
    let queue = DispatchQueue(label: "com.boulea7.spacepro-mic-guard", qos: .userInitiated)

    private var watchedDeviceID: AudioDeviceID = 0
    private var muteListenerBlock: AudioObjectPropertyListenerBlock?
    private var volumeListenerBlock: AudioObjectPropertyListenerBlock?
    private var systemDefaultBlock: AudioObjectPropertyListenerBlock?
    private var systemDevicesBlock: AudioObjectPropertyListenerBlock?
    private var lastKnownGoodVolume: Float = 1.0
    private var followUpWork: DispatchWorkItem?

    init(preferMic: String, denyPatterns: [String]) {
        self.preferMic = preferMic
        self.denyPatterns = denyPatterns
    }

    func log(_ msg: String) {
        let fmt = ISO8601DateFormatter()
        fmt.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        let ts = fmt.string(from: Date())
        let line = "[\(ts)] \(msg)\n"
        if let data = line.data(using: .utf8) {
            FileHandle.standardOutput.write(data)
        }
    }

    func isDenied(name: String, uid: String) -> Bool {
        let lowerName = name.lowercased()
        let lowerUID = uid.lowercased()
        for pat in denyPatterns {
            let p = pat.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
            if p.isEmpty { continue }
            if lowerName.contains(p) || lowerUID.contains(p) {
                return true
            }
        }
        return false
    }

    func matchesPreferred(name: String, uid: String) -> Bool {
        let target = preferMic.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        if target.isEmpty { return false }
        return name.lowercased().contains(target) || uid.lowercased().contains(target)
    }

    func getStringProperty(objectID: AudioObjectID, selector: AudioObjectPropertySelector) -> String {
        var addr = AudioObjectPropertyAddress(
            mSelector: selector,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        var cfStr: Unmanaged<CFString>?
        var size = UInt32(MemoryLayout<Unmanaged<CFString>?>.size)
        let status = AudioObjectGetPropertyData(objectID, &addr, 0, nil, &size, &cfStr)
        guard status == noErr, let str = cfStr?.takeRetainedValue() else {
            return ""
        }
        return str as String
    }

    func hasInputStreams(deviceID: AudioDeviceID) -> Bool {
        var addr = AudioObjectPropertyAddress(
            mSelector: kAudioDevicePropertyStreams,
            mScope: kAudioDevicePropertyScopeInput,
            mElement: kAudioObjectPropertyElementMain
        )
        var size: UInt32 = 0
        let status = AudioObjectGetPropertyDataSize(deviceID, &addr, 0, nil, &size)
        return status == noErr && size > 0
    }

    func getAllInputDeviceIDs() -> [AudioDeviceID] {
        var addr = AudioObjectPropertyAddress(
            mSelector: kAudioHardwarePropertyDevices,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        var size: UInt32 = 0
        guard AudioObjectGetPropertyDataSize(AudioObjectID(kAudioObjectSystemObject), &addr, 0, nil, &size) == noErr, size > 0 else {
            return []
        }
        let count = Int(size) / MemoryLayout<AudioDeviceID>.size
        var devices = Array(repeating: AudioDeviceID(0), count: count)
        guard AudioObjectGetPropertyData(AudioObjectID(kAudioObjectSystemObject), &addr, 0, nil, &size, &devices) == noErr else {
            return []
        }
        return devices.filter { hasInputStreams(deviceID: $0) }
    }

    func getDefaultInputDeviceID() -> AudioDeviceID {
        var addr = AudioObjectPropertyAddress(
            mSelector: kAudioHardwarePropertyDefaultInputDevice,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        var devID: AudioDeviceID = 0
        var size = UInt32(MemoryLayout<AudioDeviceID>.size)
        _ = AudioObjectGetPropertyData(AudioObjectID(kAudioObjectSystemObject), &addr, 0, nil, &size, &devID)
        return devID
    }

    func setDefaultInputDeviceID(_ devID: AudioDeviceID) -> OSStatus {
        var addr = AudioObjectPropertyAddress(
            mSelector: kAudioHardwarePropertyDefaultInputDevice,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        var mutableID = devID
        let size = UInt32(MemoryLayout<AudioDeviceID>.size)
        return AudioObjectSetPropertyData(AudioObjectID(kAudioObjectSystemObject), &addr, 0, nil, size, &mutableID)
    }

    func getMuteState(deviceID: AudioDeviceID) -> Bool? {
        for ch: UInt32 in [0, 1] {
            var addr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyMute,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: ch
            )
            if !AudioObjectHasProperty(deviceID, &addr) { continue }
            var muted: UInt32 = 0
            var size = UInt32(MemoryLayout<UInt32>.size)
            if AudioObjectGetPropertyData(deviceID, &addr, 0, nil, &size, &muted) == noErr {
                return muted != 0
            }
        }
        return nil
    }

    func getInputVolume(deviceID: AudioDeviceID) -> Float? {
        for ch: UInt32 in [0, 1] {
            var addr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyVolumeScalar,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: ch
            )
            if !AudioObjectHasProperty(deviceID, &addr) { continue }
            var vol: Float32 = 0
            var size = UInt32(MemoryLayout<Float32>.size)
            if AudioObjectGetPropertyData(deviceID, &addr, 0, nil, &size, &vol) == noErr {
                return Float(vol)
            }
        }
        return nil
    }

    func unmuteAndRestoreVolume(deviceID: AudioDeviceID, name: String, reason: String) {
        for ch: UInt32 in [0, 1, 2] {
            var muteAddr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyMute,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: ch
            )
            if AudioObjectHasProperty(deviceID, &muteAddr) {
                var muted: UInt32 = 0
                var size = UInt32(MemoryLayout<UInt32>.size)
                if AudioObjectGetPropertyData(deviceID, &muteAddr, 0, nil, &size, &muted) == noErr && muted != 0 {
                    var unmuteVal: UInt32 = 0
                    let st = AudioObjectSetPropertyData(deviceID, &muteAddr, 0, nil, size, &unmuteVal)
                    if st == noErr {
                        log("unmuted \(name) (ch=\(ch)) reason=\(reason)")
                    } else {
                        log("failed unmute \(name) (ch=\(ch)) status=\(st)")
                    }
                }
            }

            var volAddr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyVolumeScalar,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: ch
            )
            if AudioObjectHasProperty(deviceID, &volAddr) {
                var vol: Float32 = 0
                var size = UInt32(MemoryLayout<Float32>.size)
                if AudioObjectGetPropertyData(deviceID, &volAddr, 0, nil, &size, &vol) == noErr {
                    if vol >= 0.05 {
                        lastKnownGoodVolume = max(0.5, Float(vol))
                    } else {
                        var restore: Float32 = Float32(lastKnownGoodVolume)
                        let st = AudioObjectSetPropertyData(deviceID, &volAddr, 0, nil, size, &restore)
                        if st == noErr {
                            log(String(format: "restored %@ volume %.2f -> %.2f (ch=%u) reason=%@", name, vol, restore, ch, reason))
                        }
                    }
                }
            }
        }
    }

    func resolvePreferredDevice() -> (AudioDeviceID, String, String)? {
        let inputs = getAllInputDeviceIDs()
        if !preferMic.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            for devID in inputs {
                let name = getStringProperty(objectID: devID, selector: kAudioObjectPropertyName)
                let uid = getStringProperty(objectID: devID, selector: kAudioDevicePropertyDeviceUID)
                if matchesPreferred(name: name, uid: uid) && !isDenied(name: name, uid: uid) {
                    return (devID, name, uid)
                }
            }
            return nil
        }
        // Generic fallback: pick current default if non-denied, else first non-denied physical mic.
        let cur = getDefaultInputDeviceID()
        if cur != 0 {
            let name = getStringProperty(objectID: cur, selector: kAudioObjectPropertyName)
            let uid = getStringProperty(objectID: cur, selector: kAudioDevicePropertyDeviceUID)
            if !name.isEmpty && !isDenied(name: name, uid: uid) {
                return (cur, name, uid)
            }
        }
        for devID in inputs {
            let name = getStringProperty(objectID: devID, selector: kAudioObjectPropertyName)
            let uid = getStringProperty(objectID: devID, selector: kAudioDevicePropertyDeviceUID)
            if !isDenied(name: name, uid: uid) {
                return (devID, name, uid)
            }
        }
        return nil
    }

    func snapshot() -> AuditSnapshot {
        let defaultID = getDefaultInputDeviceID()
        let defaultName = getStringProperty(objectID: defaultID, selector: kAudioObjectPropertyName)
        let defaultUID = getStringProperty(objectID: defaultID, selector: kAudioDevicePropertyDeviceUID)
        let preferred = resolvePreferredDevice()
        var rows: [AudioInputSnapshot] = []
        for devID in getAllInputDeviceIDs() {
            let name = getStringProperty(objectID: devID, selector: kAudioObjectPropertyName)
            let uid = getStringProperty(objectID: devID, selector: kAudioDevicePropertyDeviceUID)
            let denied = isDenied(name: name, uid: uid)
            let isPref = preferred?.0 == devID
            rows.append(AudioInputSnapshot(
                id: devID,
                uid: uid,
                name: name,
                isDefaultInput: devID == defaultID,
                isDenied: denied,
                isPreferred: isPref,
                muted: getMuteState(deviceID: devID),
                volume: getInputVolume(deviceID: devID)
            ))
        }
        return AuditSnapshot(
            preferMic: preferMic,
            denyPatterns: denyPatterns,
            defaultInputID: defaultID,
            defaultInputUID: defaultUID,
            defaultInputName: defaultName,
            defaultIsDenied: isDenied(name: defaultName, uid: defaultUID),
            preferredFound: preferred != nil,
            preferredID: preferred?.0,
            preferredName: preferred?.1,
            preferredMuted: preferred.flatMap { getMuteState(deviceID: $0.0) },
            preferredVolume: preferred.flatMap { getInputVolume(deviceID: $0.0) },
            inputs: rows
        )
    }

    private func detachDeviceListeners() {
        guard watchedDeviceID != 0 else { return }
        if let block = muteListenerBlock {
            var addr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyMute,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: kAudioObjectPropertyElementWildcard
            )
            AudioObjectRemovePropertyListenerBlock(watchedDeviceID, &addr, queue, block)
            muteListenerBlock = nil
        }
        if let block = volumeListenerBlock {
            var addr = AudioObjectPropertyAddress(
                mSelector: kAudioDevicePropertyVolumeScalar,
                mScope: kAudioDevicePropertyScopeInput,
                mElement: kAudioObjectPropertyElementWildcard
            )
            AudioObjectRemovePropertyListenerBlock(watchedDeviceID, &addr, queue, block)
            volumeListenerBlock = nil
        }
        watchedDeviceID = 0
    }

    private func ensureDeviceListeners(deviceID: AudioDeviceID, name: String) {
        if watchedDeviceID == deviceID { return }
        detachDeviceListeners()
        watchedDeviceID = deviceID

        let mBlock: AudioObjectPropertyListenerBlock = { [weak self] _, _ in
            self?.enforce(reason: "mic-mute-changed", scheduleFollowUp: true)
        }
        var muteAddr = AudioObjectPropertyAddress(
            mSelector: kAudioDevicePropertyMute,
            mScope: kAudioDevicePropertyScopeInput,
            mElement: kAudioObjectPropertyElementWildcard
        )
        let st1 = AudioObjectAddPropertyListenerBlock(deviceID, &muteAddr, queue, mBlock)
        if st1 == noErr {
            muteListenerBlock = mBlock
            log("attached mute listener to \(name) (id=\(deviceID))")
        } else {
            log("failed attaching mute listener to \(name) (id=\(deviceID)) status=\(st1)")
        }

        let vBlock: AudioObjectPropertyListenerBlock = { [weak self] _, _ in
            self?.enforce(reason: "mic-volume-changed", scheduleFollowUp: true)
        }
        var volAddr = AudioObjectPropertyAddress(
            mSelector: kAudioDevicePropertyVolumeScalar,
            mScope: kAudioDevicePropertyScopeInput,
            mElement: kAudioObjectPropertyElementWildcard
        )
        if AudioObjectAddPropertyListenerBlock(deviceID, &volAddr, queue, vBlock) == noErr {
            volumeListenerBlock = vBlock
        }
    }

    func enforce(reason: String, scheduleFollowUp: Bool = false) {
        guard let (prefID, prefName, _) = resolvePreferredDevice() else {
            if watchedDeviceID != 0 {
                detachDeviceListeners()
                log("preferred mic disconnected; waiting for reconnect")
            }
            return
        }
        ensureDeviceListeners(deviceID: prefID, name: prefName)
        unmuteAndRestoreVolume(deviceID: prefID, name: prefName, reason: reason)

        let curID = getDefaultInputDeviceID()
        let curName = getStringProperty(objectID: curID, selector: kAudioObjectPropertyName)
        let curUID = getStringProperty(objectID: curID, selector: kAudioDevicePropertyDeviceUID)
        if curID != prefID && isDenied(name: curName, uid: curUID) {
            let st = setDefaultInputDeviceID(prefID)
            if st == noErr {
                log("restored DefaultInput from \(curName) (id=\(curID)) to \(prefName) (id=\(prefID)) reason=\(reason)")
            } else {
                log("failed restoring DefaultInput to \(prefName) status=\(st)")
            }
        }

        if scheduleFollowUp {
            followUpWork?.cancel()
            let work = DispatchWorkItem { [weak self] in
                self?.enforce(reason: "mic-mute-followup", scheduleFollowUp: false)
            }
            followUpWork = work
            queue.asyncAfter(deadline: .now() + 0.25, execute: work)
        }
    }

    func startDaemon() {
        log("starting spacepro-mic-guard (prefer=\(preferMic.isEmpty ? "auto" : preferMic))")
        queue.sync {
            enforce(reason: "startup")
        }

        let defBlock: AudioObjectPropertyListenerBlock = { [weak self] _, _ in
            self?.enforce(reason: "default-input-changed", scheduleFollowUp: true)
        }
        var defAddr = AudioObjectPropertyAddress(
            mSelector: kAudioHardwarePropertyDefaultInputDevice,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        if AudioObjectAddPropertyListenerBlock(AudioObjectID(kAudioObjectSystemObject), &defAddr, queue, defBlock) == noErr {
            systemDefaultBlock = defBlock
        }

        let devBlock: AudioObjectPropertyListenerBlock = { [weak self] _, _ in
            self?.enforce(reason: "devices-changed", scheduleFollowUp: true)
        }
        var devAddr = AudioObjectPropertyAddress(
            mSelector: kAudioHardwarePropertyDevices,
            mScope: kAudioObjectPropertyScopeGlobal,
            mElement: kAudioObjectPropertyElementMain
        )
        if AudioObjectAddPropertyListenerBlock(AudioObjectID(kAudioObjectSystemObject), &devAddr, queue, devBlock) == noErr {
            systemDevicesBlock = devBlock
        }

        dispatchMain()
    }
}

var preferMic = ""
var denyPatterns = ["PICO 虚拟麦克风", "PicoVirtualMicrophone", "PICO Virtual Mic"]
var auditJSON = false
var runOnce = false

let args = Array(CommandLine.arguments.dropFirst())
var i = 0
while i < args.count {
    switch args[i] {
    case "--prefer-mic":
        if i + 1 < args.count {
            preferMic = args[i + 1]
            i += 2
            continue
        }
    case "--deny-mic":
        if i + 1 < args.count {
            denyPatterns = args[i + 1].split(separator: ",").map { String($0).trimmingCharacters(in: .whitespacesAndNewlines) }.filter { !$0.isEmpty }
            i += 2
            continue
        }
    case "--audit-json":
        auditJSON = true
    case "--once":
        runOnce = true
    default:
        break
    }
    i += 1
}

let guardDaemon = SpaceProMicGuard(preferMic: preferMic, denyPatterns: denyPatterns)
if auditJSON {
    let encoder = JSONEncoder()
    encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
    if let data = try? encoder.encode(guardDaemon.snapshot()), let out = String(data: data, encoding: .utf8) {
        print(out)
        exit(0)
    }
    exit(1)
}
if runOnce {
    guardDaemon.enforce(reason: "once")
    exit(0)
}
guardDaemon.startDaemon()
`

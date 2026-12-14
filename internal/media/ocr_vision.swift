// spacepro media OCR helper — macOS Vision framework text recognition.
//
// Invoked by internal/media via `swift <this-file> <image> [image...]`.
// It prints a single JSON array to stdout:
//   [{"image":"<path>","blocks":[{"text":"...","confidence":0.99,
//     "bbox":{"x":0.0,"y":0.0,"w":0.5,"h":0.1}}]}]
// Bounding boxes are normalized (0..1) with a top-left origin; Vision's
// native boxes use a bottom-left origin, so y is flipped here.
//
// The helper only extracts text blocks. Secret/PII adjudication and redaction
// happen in Go; raw text is never written into spacepro JSON envelopes.
import Foundation
import Vision
import AppKit

struct BBox: Codable {
    let x: Double
    let y: Double
    let w: Double
    let h: Double
}

struct Block: Codable {
    let text: String
    let confidence: Double
    let bbox: BBox
}

struct ImageResult: Codable {
    let image: String
    let blocks: [Block]
    let error: String?
}

let args = Array(CommandLine.arguments.dropFirst())
if args.isEmpty {
    FileHandle.standardError.write("usage: ocr_vision <image> [image ...]\n".data(using: .utf8)!)
    exit(2)
}

// Chinese (Simplified/Traditional) first because PICO store evidence is often
// zh-Hans UI; English covers serials, emails and debug markers.
let languages = ["zh-Hans", "zh-Hant", "en-US"]

var results: [ImageResult] = []
for path in args {
    guard let image = NSImage(contentsOfFile: path),
          let cgImage = image.cgImage(forProposedRect: nil, context: nil, hints: nil) else {
        results.append(ImageResult(image: path, blocks: [], error: "cannot_load_image"))
        continue
    }

    let request = VNRecognizeTextRequest()
    request.recognitionLevel = .accurate
    request.usesLanguageCorrection = true
    do {
        request.recognitionLanguages = languages
    } catch {
        // Keep the engine default languages if the preferred set is rejected.
    }

    let handler = VNImageRequestHandler(cgImage: cgImage, options: [:])
    do {
        try handler.perform([request])
    } catch {
        results.append(ImageResult(image: path, blocks: [], error: String(describing: error)))
        continue
    }

    var blocks: [Block] = []
    for observation in request.results ?? [] {
        guard let candidate = observation.topCandidates(1).first else { continue }
        let box = observation.boundingBox
        blocks.append(Block(
            text: candidate.string,
            confidence: Double(candidate.confidence),
            bbox: BBox(
                x: Double(box.origin.x),
                y: Double(1.0 - box.origin.y - box.size.height),
                w: Double(box.size.width),
                h: Double(box.size.height)
            )
        ))
    }
    results.append(ImageResult(image: path, blocks: blocks, error: nil))
}

let encoder = JSONEncoder()
encoder.outputFormatting = [.withoutEscapingSlashes]
do {
    let data = try encoder.encode(results)
    FileHandle.standardOutput.write(data)
    FileHandle.standardOutput.write("\n".data(using: .utf8)!)
    exit(0)
} catch {
    FileHandle.standardError.write("ocr encode failed: \(error)\n".data(using: .utf8)!)
    exit(1)
}

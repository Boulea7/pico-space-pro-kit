import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";
import { createHash } from "node:crypto";

import {
  NAME_RE,
  readPngDimensions,
  readJpegDimensions,
  validateStore,
} from "./validate-store-assets.mjs";

const here = dirname(fileURLToPath(import.meta.url));

function pngBuffer(w, h) {
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  const len = Buffer.alloc(4);
  len.writeUInt32BE(13, 0);
  const type = Buffer.from("IHDR", "ascii");
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // color type RGB
  const crc = Buffer.alloc(4);
  return Buffer.concat([sig, len, type, ihdr, crc]);
}

function jpegBuffer(w, h) {
  const soi = Buffer.from([0xff, 0xd8]);
  // APP0/JFIF segment (length 16)
  const app0Payload = Buffer.from("JFIF\0\x01\x01\0\0\x01\0\x01\0\0", "binary");
  const app0 = Buffer.alloc(4 + app0Payload.length);
  app0[0] = 0xff;
  app0[1] = 0xe0;
  app0.writeUInt16BE(app0Payload.length + 2, 2);
  app0Payload.copy(app0, 4);
  // SOF0 segment, 3 components
  const payload = Buffer.alloc(15);
  payload[0] = 8; // precision
  payload.writeUInt16BE(h, 1);
  payload.writeUInt16BE(w, 3);
  payload[5] = 3; // components
  const sof = Buffer.alloc(4 + payload.length);
  sof[0] = 0xff;
  sof[1] = 0xc0;
  sof.writeUInt16BE(payload.length + 2, 2);
  payload.copy(sof, 4);
  const eoi = Buffer.from([0xff, 0xd9]);
  return Buffer.concat([soi, app0, sof, eoi]);
}

test("PNG dimension parser reads IHDR width/height", () => {
  assert.deepEqual(readPngDimensions(pngBuffer(1024, 1024)), { width: 1024, height: 1024 });
  assert.deepEqual(readPngDimensions(pngBuffer(2560, 1440)), { width: 2560, height: 1440 });
  assert.throws(() => readPngDimensions(Buffer.from("not a png")), /bad signature/);
});

test("JPEG dimension parser walks markers to SOF0", () => {
  assert.deepEqual(readJpegDimensions(jpegBuffer(2560, 1440)), { width: 2560, height: 1440 });
  assert.deepEqual(readJpegDimensions(jpegBuffer(1024, 1024)), { width: 1024, height: 1024 });
  assert.throws(() => readJpegDimensions(Buffer.from([0xff, 0xd8, 0xff, 0xd9])), /SOF marker/);
});

test("naming convention accepts canonical paths and rejects others", () => {
  const ok = [
    "gazedrop/detail/gazedrop-detail-01-send-preview-2560x1440.jpg",
    "tracing-table/icon/tracing-table-icon-layer2-pencil-1024x1024.png",
    "gazedrop/video/gazedrop-video-send-save-receipt-1920x1080.mp4",
    "gazedrop/video-cover/gazedrop-video-cover-2560x1440.jpg",
  ];
  for (const p of ok) assert.match(p, NAME_RE, p);
  const bad = [
    "GazeDrop XR/详情图/01-发送前预览.jpg", // spaces + CJK + no size suffix
    "gazedrop/detail/01-发送前预览-2560x1440.jpg", // CJK basename
    "gazedrop/detail/gazedrop-detail-01.jpg", // missing dimensions
    "gazedrop/detail/gazedrop-detail-01-2560x1440.gif", // bad extension
    "gazedrop/../evil-2560x1440.jpg",
  ];
  for (const p of bad) assert.doesNotMatch(p, NAME_RE, p);
});

function buildTempStore() {
  const root = mkdtempSync(join(tmpdir(), "store-validate-"));
  const dir = join(root, "gazedrop", "icon");
  mkdirSync(dir, { recursive: true });
  const file = join(dir, "gazedrop-icon-flat-1024x1024.png");
  const buf = pngBuffer(1024, 1024);
  writeFileSync(file, buf);
  const hash = createHash("sha256").update(buf).digest("hex");
  const ledger = {
    schema: "spacepro-store-ledger/v1",
    assets: [
      {
        path: "gazedrop/icon/gazedrop-icon-flat-1024x1024.png",
        app: "gazedrop",
        type: "icon",
        width: 1024,
        height: 1024,
        bytes: buf.length,
        sha256: hash,
        desensitization_reviewed: true,
      },
    ],
  };
  writeFileSync(join(root, "LEDGER.json"), JSON.stringify(ledger));
  writeFileSync(join(root, "SHA256SUMS"), `${hash}  gazedrop/icon/gazedrop-icon-flat-1024x1024.png\n`);
  return { root, file, hash };
}

test("validateStore accepts a consistent synthetic store", () => {
  const { root } = buildTempStore();
  const result = validateStore(root);
  assert.equal(result.ok, true, JSON.stringify(result.errors, null, 2));
  assert.equal(result.checked, 1);
});

test("validateStore catches hash and ledger drift", () => {
  const { root, file } = buildTempStore();
  // Tamper the asset bytes without updating the ledger.
  writeFileSync(file, Buffer.concat([readFileSync(file), Buffer.from([0])]));
  const bad = validateStore(root);
  assert.equal(bad.ok, false);
  assert.ok(bad.errors.some((e) => e.includes("sha256 mismatch")));

  // Restore bytes but drop the review flag.
  const { root: root2 } = buildTempStore();
  const ledgerPath = join(root2, "LEDGER.json");
  const ledger = JSON.parse(readFileSync(ledgerPath, "utf8"));
  ledger.assets[0].desensitization_reviewed = false;
  writeFileSync(ledgerPath, JSON.stringify(ledger));
  const noReview = validateStore(root2);
  assert.ok(noReview.errors.some((e) => e.includes("desensitization_reviewed")));
});

test("validateStore passes the real ingested store next to this test", () => {
  const ledgerExists = (() => {
    try {
      return readFileSync(join(here, "LEDGER.json"), "utf8").length > 0;
    } catch {
      return false;
    }
  })();
  if (!ledgerExists) return; // store/ not present in a stripped checkout
  const result = validateStore(here);
  assert.equal(result.ok, true, JSON.stringify(result.errors, null, 2));
  assert.equal(result.checked, 25);
});

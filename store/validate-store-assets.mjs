#!/usr/bin/env node
// store/validate-store-assets.mjs
// Zero-dependency validator for the public PICO Store asset library under store/.
// Checks: naming convention, JPEG/PNG dimensions, JPEG size ceiling, SHA-256
// ledger consistency (store/LEDGER.json) and store/SHA256SUMS coverage.
//
// Usage:
//   node store/validate-store-assets.mjs            # validate the store/ next to this script
//   node store/validate-store-assets.mjs <dir>     # validate another store directory
//   node --test store/                              # unit + integration tests

import { createHash } from "node:crypto";
import { readFileSync, readdirSync, statSync, existsSync } from "node:fs";
import { join, relative, sep, dirname, basename, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const JPEG_MAX_BYTES = 4 * 1024 * 1024; // T28 gate: JPG < 4 MB

// Canonical asset relative path: <app-slug>/<type>/<name>-<W>x<H>.<ext>
// e.g. gazedrop/detail/gazedrop-detail-01-send-preview-2560x1440.jpg
export const NAME_RE =
  /^(?<app>[a-z0-9]+(?:-[a-z0-9]+)*)\/(?<type>[a-z0-9]+(?:-[a-z0-9]+)*)\/(?<base>[a-z0-9]+(?:-[a-z0-9]+)*)-(?<width>\d+)x(?<height>\d+)\.(?<ext>jpe?g|png|mp4)$/;

const SOF_MARKERS = new Set([0xc0, 0xc1, 0xc2, 0xc3, 0xc5, 0xc6, 0xc7, 0xc9, 0xca, 0xcb, 0xcd, 0xce, 0xcf]);

export function readPngDimensions(buf) {
  const sig = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
  if (buf.length < 24 || !buf.subarray(0, 8).equals(sig)) {
    throw new Error("not a PNG (bad signature)");
  }
  if (buf.toString("ascii", 12, 16) !== "IHDR") {
    throw new Error("PNG missing IHDR");
  }
  return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) };
}

export function readJpegDimensions(buf) {
  if (buf.length < 4 || buf[0] !== 0xff || buf[1] !== 0xd8) {
    throw new Error("not a JPEG (bad SOI)");
  }
  let pos = 2;
  while (pos + 4 < buf.length) {
    if (buf[pos] !== 0xff) {
      pos += 1;
      continue;
    }
    while (pos < buf.length && buf[pos] === 0xff) pos += 1; // fill bytes
    const marker = buf[pos];
    pos += 1;
    if (marker === 0xd9) break; // EOI
    if (marker === 0xd8) continue; // SOI inside
    if (pos + 2 > buf.length) break;
    const segLen = buf.readUInt16BE(pos);
    if (segLen < 2 || pos + segLen > buf.length) break;
    if (SOF_MARKERS.has(marker)) {
      // SOF payload: precision(1) height(2) width(2) ...
      const height = buf.readUInt16BE(pos + 3);
      const width = buf.readUInt16BE(pos + 5);
      return { width, height };
    }
    pos += segLen;
  }
  throw new Error("JPEG SOF marker not found");
}

export function readImageDimensions(file) {
  const buf = readFileSync(file);
  const ext = file.toLowerCase().endsWith(".png") ? "png" : "jpg";
  return ext === "png" ? readPngDimensions(buf) : readJpegDimensions(buf);
}

export function sha256File(file) {
  return createHash("sha256").update(readFileSync(file)).digest("hex");
}

function walkAssetFiles(storeDir) {
  const out = [];
  const apps = readdirSync(storeDir, { withFileTypes: true }).filter((d) => d.isDirectory());
  for (const app of apps) {
    const appDir = join(storeDir, app.name);
    for (const typeEntry of readdirSync(appDir, { withFileTypes: true })) {
      if (!typeEntry.isDirectory()) continue;
      const typeDir = join(appDir, typeEntry.name);
      for (const f of readdirSync(typeDir, { withFileTypes: true })) {
        if (f.isFile()) out.push(join(typeDir, f.name));
      }
    }
  }
  return out;
}

export function validateStore(storeDir) {
  const errors = [];
  const warnings = [];
  const checked = [];
  const rel = (p) => relative(storeDir, p).split(sep).join("/");

  const ledgerPath = join(storeDir, "LEDGER.json");
  if (!existsSync(ledgerPath)) {
    return { ok: false, errors: ["missing store/LEDGER.json"], warnings, checked };
  }
  let ledger;
  try {
    ledger = JSON.parse(readFileSync(ledgerPath, "utf8"));
  } catch (e) {
    return { ok: false, errors: [`LEDGER.json parse error: ${e.message}`], warnings, checked };
  }
  if (ledger.schema !== "spacepro-store-ledger/v1") {
    errors.push(`LEDGER.schema must be "spacepro-store-ledger/v1", got ${JSON.stringify(ledger.schema)}`);
  }
  const ledgerAssets = Array.isArray(ledger.assets) ? ledger.assets : [];
  const ledgerByPath = new Map();
  for (const a of ledgerAssets) {
    if (!a || typeof a.path !== "string") {
      errors.push("LEDGER asset entry missing string path");
      continue;
    }
    if (ledgerByPath.has(a.path)) errors.push(`duplicate LEDGER path: ${a.path}`);
    ledgerByPath.set(a.path, a);
  }

  // 1. Validate every ledger entry against disk and rules.
  for (const a of ledgerAssets) {
    const p = a.path;
    const m = NAME_RE.exec(p);
    if (!m) {
      errors.push(`name does not match convention: ${p}`);
      continue;
    }
    const { app, type, base, width, height, ext } = m.groups;
    const typePrefix = `${app}-${type}`;
    if (base !== typePrefix && !base.startsWith(`${typePrefix}-`)) {
      errors.push(`name prefix mismatch for ${p}: expected "${typePrefix}-..."`);
    }
    const file = join(storeDir, p);
    if (!existsSync(file) || !statSync(file).isFile()) {
      errors.push(`ledger asset missing on disk: ${p}`);
      continue;
    }
    const buf = readFileSync(file);
    const hash = createHash("sha256").update(buf).digest("hex");
    if (a.sha256 !== hash) errors.push(`sha256 mismatch: ${p} (ledger ${String(a.sha256).slice(0, 12)}… disk ${hash.slice(0, 12)}…)`);
    if (typeof a.bytes === "number" && a.bytes !== buf.length) {
      errors.push(`byte size mismatch: ${p} (ledger ${a.bytes}, disk ${buf.length})`);
    }
    if (ext === "jpg" || ext === "jpeg") {
      if (buf.length >= JPEG_MAX_BYTES) errors.push(`JPEG too large (${buf.length} >= ${JPEG_MAX_BYTES}): ${p}`);
      try {
        const dims = readJpegDimensions(buf);
        if (dims.width !== Number(width) || dims.height !== Number(height)) {
          errors.push(`filename dimensions ${width}x${height} != JPEG ${dims.width}x${dims.height}: ${p}`);
        }
        if (a.width !== dims.width || a.height !== dims.height) {
          errors.push(`ledger dimensions ${a.width}x${a.height} != JPEG ${dims.width}x${dims.height}: ${p}`);
        }
      } catch (e) {
        errors.push(`cannot read JPEG dimensions ${p}: ${e.message}`);
      }
    } else if (ext === "png") {
      try {
        const dims = readPngDimensions(buf);
        if (dims.width !== Number(width) || dims.height !== Number(height)) {
          errors.push(`filename dimensions ${width}x${height} != PNG ${dims.width}x${dims.height}: ${p}`);
        }
        if (a.width !== dims.width || a.height !== dims.height) {
          errors.push(`ledger dimensions ${a.width}x${a.height} != PNG ${dims.width}x${dims.height}: ${p}`);
        }
      } catch (e) {
        errors.push(`cannot read PNG dimensions ${p}: ${e.message}`);
      }
      if (Number(width) !== 1024 || Number(height) !== 1024) {
        errors.push(`icon PNG must be 1024x1024 per convention: ${p}`);
      }
    } else if (ext === "mp4") {
      warnings.push(`MP4 dimensions are ledger-declared only (zero-dep parser): ${p} ${a.width}x${a.height}`);
    }
    if (a.desensitization_reviewed !== true) {
      errors.push(`asset not marked desensitization_reviewed: ${p}`);
    }
    checked.push(p);
  }

  // 2. Every asset file on disk must be in the ledger.
  for (const file of walkAssetFiles(storeDir)) {
    const p = rel(file);
    if (!ledgerByPath.has(p)) errors.push(`asset on disk not in LEDGER.json: ${p}`);
    if (!NAME_RE.test(p)) errors.push(`asset path violates naming convention: ${p}`);
  }

  // 3. SHA256SUMS coverage and hashes.
  const sumsPath = join(storeDir, "SHA256SUMS");
  if (!existsSync(sumsPath)) {
    errors.push("missing store/SHA256SUMS");
  } else {
    const lines = readFileSync(sumsPath, "utf8").split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
    const sumsPaths = new Set();
    for (const line of lines) {
      const m = /^([0-9a-f]{64})  (.+)$/.exec(line);
      if (!m) {
        errors.push(`SHA256SUMS malformed line: ${line.slice(0, 40)}…`);
        continue;
      }
      const [, hash, p] = m;
      sumsPaths.add(p);
      const file = join(storeDir, p);
      if (!existsSync(file)) {
        errors.push(`SHA256SUMS entry missing: ${p}`);
        continue;
      }
      const actual = sha256File(file);
      if (actual !== hash) errors.push(`SHA256SUMS hash mismatch: ${p}`);
    }
    for (const p of ledgerByPath.keys()) {
      if (!sumsPaths.has(p)) errors.push(`asset missing from SHA256SUMS: ${p}`);
    }
    for (const p of sumsPaths) {
      if (!ledgerByPath.has(p)) errors.push(`SHA256SUMS entry not in LEDGER.json: ${p}`);
    }
  }

  return { ok: errors.length === 0, errors, warnings, checked: checked.length };
}

function main() {
  const storeDir = process.argv[2] ? resolveArg(process.argv[2]) : dirname(fileURLToPath(import.meta.url));
  const result = validateStore(storeDir);
  console.log(`store validation: ${result.checked} ledger assets checked in ${storeDir}`);
  for (const w of result.warnings) console.log(`[WARN] ${w}`);
  for (const e of result.errors) console.error(`[ERROR] ${e}`);
  if (result.ok) {
    console.log("All store assets pass naming, dimension, size, hash and ledger checks.");
    process.exit(0);
  }
  console.error(`store validation FAILED with ${result.errors.length} error(s).`);
  process.exit(1);
}

function resolveArg(p) {
  return p.startsWith("/") ? p : join(process.cwd(), p);
}

const invokedDirectly = process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href;
if (invokedDirectly) main();

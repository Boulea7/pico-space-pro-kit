# `store/` — PICO Store Asset Library · 商店素材库

This directory holds the reviewed, named and checksummed store assets for the kit's flagship examples and companion apps. It is the single staging area for PICO Store / Vibe Lab submissions; the machine-readable inventory is [`LEDGER.json`](LEDGER.json) and the hash manifest is [`SHA256SUMS`](SHA256SUMS).

本目录存放经脱敏审查、按统一命名约定入库并登记 SHA-256 台账的商店素材，是 PICO Store / Vibe Lab 提审素材的唯一暂存区。机器可读清单见 [`LEDGER.json`](LEDGER.json)，校验和清单见 [`SHA256SUMS`](SHA256SUMS)。

## 1. Layout and naming convention · 目录与命名约定

```text
store/<app-slug>/<asset-type>/<app-slug>-<asset-type>-[<nn>-]<english-slug>-<width>x<height>.<ext>
```

- `<app-slug>`: `gazedrop` (GazeDrop XR), `tracing-table` (描图台 Tracing Table).
- `<asset-type>` and required dimensions:

| Type directory | Content | Dimensions / format | Size rule |
| :--- | :--- | :--- | :--- |
| `icon/` | Flat launcher icon plus PICO R1001 three-layer source (`layer0-background`, `layer1-*`, `layer2-*`) | `1024x1024` PNG | — |
| `poster/` | Wide hero poster and square poster | wide `2560x1440` JPG; square `1024x1024` JPG | JPG `< 4 MiB` |
| `detail/` | Numbered detail screenshots (`01`–`06`, `01`–`05`) | `2560x1440` JPG | JPG `< 4 MiB` |
| `video-cover/` | Optional clip cover frame | `2560x1440` JPG | JPG `< 4 MiB` |
| `video/` | Optional store clip | `1920x1080` MP4 | — |

Filenames are ASCII kebab-case and always carry the real pixel dimensions, which the validator cross-checks against the encoded image and the ledger.

## 2. Current inventory · 当前入库清单（2026-12-04 首批 25 件）

| App | icon | poster | detail | video-cover | video | Total |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `gazedrop` (GazeDrop XR) | 4 | 2 | 6 | 1 | 1 | 14 |
| `tracing-table` (描图台 Tracing Table) | 4 | 2 | 5 | 0 | 0 | 11 |
| **Total** | **8** | **4** | **11** | **1** | **1** | **25** |

All 25 files are byte-identical to the locally prepared and hash-ledgered set; the ingestion verified 25/25 SHA-256 and byte counts. Full per-file hashes, dimensions and provenance notes are in [`LEDGER.json`](LEDGER.json).

## 3. Validate · 校验

```bash
# Zero-dependency gate: naming, dimensions, JPEG size ceiling, SHA-256 ledger, SHA256SUMS
node store/validate-store-assets.mjs

# Unit + integration tests (parser, convention, drift detection, real-tree check)
node --test store/

# Manual checksum verification (macOS / Linux)
(cd store && shasum -a 256 -c SHA256SUMS)   # macOS
# (cd store && sha256sum -c SHA256SUMS)     # Linux
```

The validator exits non-zero on any naming, dimension, size or hash drift. The `node --test store/` suite includes an integration test that validates the real ingested tree and asserts exactly 25 ledger assets.

## 4. Desensitization review record · 脱敏审查记录

- Date: 2026-12-04, first-round partition-E ingestion.
- Method: all 24 images were visually reviewed from labeled contact sheets; the single MP4 was reviewed through 8 frames extracted at 1 fps; every file hash and size was matched to the preparation ledger.
- Result: no device serial numbers, private/IP addresses, internal host or group names, personal names, credentials, tokens, faces, or third-party IP elements. The prepared crops removed pairing and identity regions; crop frames and source hashes remain in private notes and are not committed.
- Every ledger entry carries `"desensitization_reviewed": true`; the validator rejects entries without that flag.

## 5. Update workflow · 新增 / 替换素材流程

1. Prepare the asset at the required dimensions and JPEG size ceiling; run the same desensitization review (visual frame review for images and video; metadata/string scan).
2. Place it under the matching `store/<app>/<type>/` path with a convention-compliant ASCII name.
3. Add or update the entry in [`LEDGER.json`](LEDGER.json) (`path`, `encoding`, `width`, `height`, `bytes`, `sha256`, `desensitization_reviewed: true`).
4. Regenerate [`SHA256SUMS`](SHA256SUMS) (one `<sha256>  <store-relative-path>` line per asset).
5. Run `node store/validate-store-assets.mjs` and `node --test store/`; both must pass.
6. Commit the text files normally. The root `.gitignore` globally ignores `*.png`, `*.jpg` and `*.mp4`, so media files must be staged with `git add -f store/...` (intentional tracked media, same precedent as the Android resource PNGs already in the repository). A `.gitignore` exception for `store/` is requested from the repository-owner partition in the iteration contracts.

## 6. Known follow-ups · 已知后续

- The Tracing Table detail frames show the 2026-12-04 build; the opacity-label semantics and full English UI are corrected by the Android partition tasks T11/T12. After those land, the affected frames should be re-shot, replaced and the ledger hashes updated.
- Store shots captured from final signed release packages and from worn end-to-end acceptance are still real-device pending; the current set is the prepared QA/marketing asset set.
- The public photo used as transfer content inside the GazeDrop screenshots/posters must have its license and redistribution right re-checked against the repository asset-license policy before store submission; provenance source hashes are recorded in the private preparation ledger.

# Integration screenshots · 集成分支界面截图

These images are **test-fixture renders only**. They show the declarative QA
gallery UI produced by the merged `spacepro qa gallery build` pipeline from
[`fixture-gallery.manifest.json`](fixture-gallery.manifest.json), using only
repository-committed synthetic media: the `store/` GazeDrop XR and Tracing
Table asset libraries (named, SHA-256-ledgered renders) and the committed
Echo Garden / Perspective Postcards hero artwork. No real device frames,
account data, messages, or personal information appear in them.

这些截图全部来自**测试夹具渲染**：用合并后的 `spacepro qa gallery build`
按 [`fixture-gallery.manifest.json`](fixture-gallery.manifest.json) 生成静态
QA 画册，媒体仅取仓内已提交的合成素材（`store/` 两个应用的台账素材与
Echo Garden / Perspective Postcards 的门面渲染图），不含任何真实设备画面、
账号数据或个人信息。

| File | What it shows |
| :--- | :--- |
| [`qa-gallery-desktop.png`](qa-gallery-desktop.png) | Gallery at 1440 px width in the default dark theme: header, source-category filter (`All (9)` / `Render / 渲染 (9)`), four app sections and nine media cards with captions and category badges. |
| [`qa-gallery-light.png`](qa-gallery-light.png) | The same fixture gallery with the light theme variables forced by a temporary render-only style override (the gallery already ships a `prefers-color-scheme: light` palette). |

## Regeneration · 复现

From the repository root, with a built `spacepro` binary on `PATH` (or
`./bin/spacepro` after `make build`):

```bash
# 1. Build the fixture gallery into a temporary output directory.
spacepro qa gallery build \
  --manifest docs/iterate/shots/fixture-gallery.manifest.json \
  --workdir . \
  --out /tmp/kit-shots-gallery --json

# 2. Render the desktop screenshot with headless Chromium/Chrome.
CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
"$CHROME" --headless=new --disable-gpu --hide-scrollbars \
  --window-size=1440,2100 \
  --screenshot=docs/iterate/shots/qa-gallery-desktop.png \
  "file:///tmp/kit-shots-gallery/index.html"
```

The light variant is the same page with the gallery's light palette applied
(equivalent to emulating `prefers-color-scheme: light`); the committed
`qa-gallery-light.png` was produced with a render-only style override in the
temporary output copy. The gallery build runs all manifest assertions
(counts, file existence, source categories, SHA-256, copy hash match, HTML
structure); the fixture build reported 4 apps / 9 media / 9 images and every
check `ok` on the integrated tree (2026-12-04).

Earlier documentation renders from the zone E lane (README hero/gallery,
capability map, offline matrix) remain under
[`../evidence/`](../evidence/).

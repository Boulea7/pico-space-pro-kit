# WebSpatial + React 2.0 Starter (`@webspatial/react-sdk@2.0.0`)

Award-grade Vite + React 18 + TypeScript starter demonstrating **WebSpatial 2.0.0** on **PICO Space Pro** (`SpaceWebAppRuntime`, Chromium M138) without needing `@webspatial/vite-plugin` or native Android/Xcode wrappers.

## Spatial Ergonomics Highlights

- **Reusable Token Kit**: [`src/tokens/spatial-tokens.css`](./src/tokens/spatial-tokens.css) and [`src/tokens/spatialTokens.ts`](./src/tokens/spatialTokens.ts) define `--sp-hit-min: 60px`, `--sp-gap-min: 16px`, `--sp-destructive-gap: 24px`, concentric radii (`32px / 22px / 16px`), Cloud Crystal translucent surfaces, and `>= 17px` Medium+ calm typography.
- **Chrome Evacuation**: Collapsed leading vertical rail (`<= 3` primary views), single primary Cloud Crystal window header (`CE-004` / `CE-012`), and a single compact bottom pill ornament.
- **Multi-Window & Lifecycle Ready**: Supports `initScene()` detached inspector window (`?panel=inspector`), complete `CE-011` modal open -> save/reset -> cancel/Escape lifecycle, zero `autoFocus` keyboard traps (`SP-A11Y-001`), and zero hover-spam (`SP-ERG-003`).
- **Transparent System Baseplate**: `public/manifest.webmanifest` configures `"xr_main_scene"` with `"baseplate_visibility": "hidden"` and a delivered vector icon (`public/icon-spatial.svg`).

## Verify, Lint & Build Locally

```bash
cd examples/webspatial-react
npm install
npm run typecheck
npm run build

# Verify zero CE-001..CE-016 / ergonomics violations
node ../../tools/spatial-lint/cli.mjs --strict .
```

## Launch Directly on PICO Space Pro (`adb reverse`)

1. Start the local dev or preview server bound to `127.0.0.1:5173`:

```bash
npm run dev
```

2. Forward port `5173` over USB so the headset treats `http://localhost:5173` as a Secure Context, then launch via `pico-cli`:

```bash
adb reverse tcp:5173 tcp:5173
pico-cli url launch --manifest-url http://localhost:5173/manifest.webmanifest
```

3. Debug spatial DOM & Console from desktop Chrome at `chrome://inspect`.

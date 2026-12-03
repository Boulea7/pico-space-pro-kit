# WebSpatial + React 2.0 Flagship Starter (`@webspatial/react-sdk@2.0.0`)

2026 flagship Vite + React 18 + TypeScript starter calibrated for **PICO OS 6 / PICO Space Pro** (`SpaceWebAppRuntime`, Chromium M138) — zero native Android/Xcode wrappers required.

## 2026 Flagship Spatial Highlights

- **Native Bottom `<Ornament>` (`SP-WEBSPATIAL-001`)**: [`src/components/Ornament.tsx`](./src/components/Ornament.tsx) renders `<Ornament attachmentAnchor="bottom" contentAlignment="back">` with compile-time TypeScript enforcement that excludes disallowed `top` / `topFront` / `topBack` anchors.
- **Transparent Host Baseplate (`CE-001` & `#1209`)**: [`public/app.webmanifest`](./public/app.webmanifest) declares `"xr_main_scene": { "baseplate_visibility": "hidden" }` (strictly `snake_case`) paired with `--xr-background-material: transparent` on `html`, `body`, `#root`, windows, cards, and ornaments.
- **Smooth Spring Motion (`SP-ERG-003`)**: Calibrated Cloud Crystal spring curves (`--sp-spring-enter`, `--sp-spring-snappy`, `--sp-spring-settle`) animate view panels, modals, and ornaments cleanly while respecting `prefers-reduced-motion` and keeping gaze hover 100% calm (zero hover-spam layout shifts).
- **Simplified Chinese (`zh-CN` Default) + English i18n**: [`src/i18n/messages.ts`](./src/i18n/messages.ts) defaults to Simplified Chinese (`zh-CN`) with a live `EN / 中文` toggle in the bottom `<Ornament>` and automatic `?lang=` propagation to detached `initScene()` windows.
- **Reusable Token Kit**: [`src/tokens/spatial-tokens.css`](./src/tokens/spatial-tokens.css) and [`src/tokens/spatialTokens.ts`](./src/tokens/spatialTokens.ts) lock `--sp-hit-min: 60px`, `--sp-gap-min: 16px`, `--sp-destructive-gap: 24px`, concentric radii (`32px / 22px / 16px`), positive `--xr-back` Z-elevation (`#1340`), and `>= 17px` Medium+ typography.

## Verify, Lint & Build Locally

```bash
cd examples/webspatial-react
npm install
npm run typecheck
npm run build

# Verify zero CE-001..CE-016 / SP-ERG / SP-WEBSPATIAL-001 violations
node ../../tools/spatial-lint/cli.mjs --strict .
```

## Launch Directly on PICO Space Pro (`adb reverse`)

1. Start the local dev server bound to `127.0.0.1:5173`:

```bash
npm run dev
```

2. Forward port `5173` and launch via `pico-cli` (or `spacepro xr webspatial-dev` which auto-detects `/app.webmanifest`):

```bash
adb reverse tcp:5173 tcp:5173
pico-cli url launch --manifest-url http://localhost:5173/app.webmanifest
```

> Tip: After changing `public/app.webmanifest`, force-stop the cached runtime (`adb shell am force-stop com.picoxr.webapp.runtime`) before relaunching, and inspect live spatial DOM at `chrome://inspect/#devices` under `com.picoxr.webapp.*`.

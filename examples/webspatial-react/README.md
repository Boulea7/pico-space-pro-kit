# WebSpatial + React 2.0 Starter (`@webspatial/react-sdk@2.0.0`)

Minimal Vite + React 18 + TypeScript project demonstrating **WebSpatial 2.0.0** on **PICO Space Pro** (`SpaceWebAppRuntime`, Chromium M138) without needing `@webspatial/vite-plugin` or native Android/Xcode wrappers.

## Verify & Build Locally

```bash
cd examples/webspatial-react
npm install
npm run build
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

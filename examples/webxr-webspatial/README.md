# WebXR & WebSpatial Starter Demo

This starter verifies **WebXR** (`immersive-ar` VST passthrough, `bounded-floor` safety zone polygon, hand tracking / depth sensing optional features) and **WebSpatial DOM** hooks directly inside PICO Space Pro's Space Browser / `SpaceWebAppRuntime`.

## Run Over USB (`adb reverse` -> Secure Context `http://localhost:8080`)

WebXR requires a Secure Context (`https://` or `http://localhost`). Using `adb reverse` satisfies that requirement locally with zero self-signed certificate setup:

```bash
./scripts/serve-webxr-demo.sh
```

Then either:
- Open `http://localhost:8080/` inside the headset browser, or
- Pass `--launch` to invoke `pico-cli url launch --manifest-url http://localhost:8080/manifest.json`.

## Upgrading to Full WebSpatial + React (TypeScript / DOM)

For React/DOM apps that elevate HTML elements into PICO OS 6 3D panels (`enable-xr`, `--xr-back`, translucent glass materials) and run as standalone Spatial Apps in `SpaceWebAppRuntime`:

1. Initialize a React + Vite TypeScript project (`npm create vite@latest my-spatial-app -- --template react-ts`).
2. Follow [webspatial.dev](https://webspatial.dev/) to install `@webspatial/react-sdk` and configure the WebSpatial JSX runtime in `tsconfig.json` and `vite.config.ts`.
3. Tag interactive panels with `enable-xr` and depth CSS tokens (`--xr-back`), serve via `adb reverse`, and test in the headset browser ("Run as standalone app") or PICO Emulator.

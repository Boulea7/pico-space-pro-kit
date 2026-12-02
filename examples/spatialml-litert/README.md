# SpatialML (`LiteRT .tflite`) Starter & Pipeline Verification

On **PICO OS 6 / PICO Space Pro**, SpatialML (`SecureMR` + Qualcomm NPU/QNN JIT) executes **`.tflite` (LiteRT)** models directly—offline QNN context binary conversion is deprecated.

## 1. Host Verification (No External Dependencies Required)

Verify the sample SecureMR pipeline descriptor and FlatBuffer `TFL3` header parser:

```bash
python3 examples/spatialml-litert/inspect_litert_pipeline.py --self-test
python3 examples/spatialml-litert/inspect_litert_pipeline.py \
  --pipeline examples/spatialml-litert/sample_pipeline.json
```

If you have a `.tflite` file locally, inspect its FlatBuffer header as well:

```bash
python3 examples/spatialml-litert/inspect_litert_pipeline.py --model path/to/model.tflite
```

## 2. Official `pico-cli` & `pySpatialML` Workflows

- Check project SpatialML readiness or pull official Pipeline Zoo modules:

```bash
pico-cli spatialml doctor
pico-cli spatialml pipeline search face
pico-cli spatialml pipeline install picoxr/face-mediapipe-pipeline
```

- For full Python 3.13 operator tracing (`py2smr`) and tensor visualization (`ai-edge-litert==2.1.5`):

```bash
python3.13 -m pip install pyspatialml-pico
pyspatialml model info path/to/model.tflite
```

## 3. Kotlin (`com.pico.spatial.ml`) & Unity (`ByteDance.PICO.SecureMR`) Integration

- **Kotlin**: Add `com.pico.spatial.ml:securemr` and `com.pico.spatial.ml:readback` (see [`SpatialMLReadbackSnippet.kt`](SpatialMLReadbackSnippet.kt) for `SharedMemory` model upload and `readbackContentSuspend()`).
- **Unity**: Use [`SpaceProSecureMRLiteRTStub.cs`](../unity-spatial/Assets/Scripts/SpaceProSecureMRLiteRTStub.cs) (`SecureMRModelType.LiteRtModel` + `SecureMRModelTarget.Npu`).

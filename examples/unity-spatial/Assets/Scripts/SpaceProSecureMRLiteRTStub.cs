using UnityEngine;

#if !ENABLE_PICO_OPENXR_SDK && ENABLE_PICO_XR_SDK
using ByteDance.PICO.SecureMR;
#endif

namespace SpaceProKit.Samples
{
    /// <summary>
    /// Minimal reference showing how PICO Unity SDK 6.3.2 configures LiteRT (.tflite)
    /// inference on NPU/GPU/CPU inside SecureMR (PXR_SecureMRProvider).
    /// Note: Offline QNN context binaries are deprecated; use LiteRtModel (.tflite).
    /// </summary>
    public class SpaceProSecureMRLiteRTStub : MonoBehaviour
    {
        [Tooltip("Assign a compiled .tflite model imported as a Unity TextAsset.")]
        public TextAsset liteRtModelAsset;

        public string modelName = "mobilenet_or_custom";

        private void Awake()
        {
            if (liteRtModelAsset == null)
            {
                Debug.LogWarning("[SpaceProSecureMR] Assign a .tflite TextAsset in the Inspector.");
                return;
            }

#if !ENABLE_PICO_OPENXR_SDK && ENABLE_PICO_XR_SDK
            var config = new ModelOperatorConfiguration(
                liteRtModelAsset.bytes,
                SecureMRModelType.LiteRtModel,
                modelName,
                new LiteRtModelConfiguration(SecureMRModelTarget.Npu, 0)
            );
            Debug.Log($"[SpaceProSecureMR] Prepared LiteRT ModelOperatorConfiguration ({liteRtModelAsset.bytes.Length} bytes) targeting NPU.");
#else
            Debug.Log("[SpaceProSecureMR] Switch PICO > Portal to PICO XR mode to instantiate ByteDance.PICO.SecureMR.");
#endif
        }
    }
}

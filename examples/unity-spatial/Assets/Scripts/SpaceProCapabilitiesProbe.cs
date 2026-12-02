using System.Collections.Generic;
using UnityEngine;
using UnityEngine.XR;

#if ENABLE_PICO_XR_SDK
using ByteDance.PICO.XR;
#endif

namespace SpaceProKit.Samples
{
    /// <summary>
    /// Logs active XR display subsystem refresh rate and runtime mode on PICO Space Pro.
    /// Compatible with PICO XR, Unity OpenXR, and PICO Spatial (SpatialAdapter) modes.
    /// </summary>
    public class SpaceProCapabilitiesProbe : MonoBehaviour
    {
        private void Start()
        {
            var displays = new List<XRDisplaySubsystem>();
            SubsystemManager.GetSubsystems(displays);

            Debug.Log($"[SpacePro] Active XRDisplaySubsystems: {displays.Count}");
            foreach (var display in displays)
            {
                if (display.TryGetDisplayRefreshRate(out float hz))
                {
                    Debug.Log($"[SpacePro] Current XR refresh rate: {hz:F1} Hz (running={display.running})");
                }
            }

#if PICO_MS_SDK
            Debug.Log("[SpacePro] Build mode: PICO Spatial (Shared Space / SpatialAdapter 6.3.0)");
#elif ENABLE_PICO_OPENXR_SDK
            Debug.Log("[SpacePro] Build mode: Unity OpenXR (Full Space)");
#elif ENABLE_PICO_XR_SDK
            Debug.Log($"[SpacePro] Build mode: PICO XR SDK {PXR_Plugin.PXR_SDK_Version} (Full Space)");
#else
            Debug.Log("[SpacePro] Build mode: Editor / Generic XR");
#endif
        }
    }
}

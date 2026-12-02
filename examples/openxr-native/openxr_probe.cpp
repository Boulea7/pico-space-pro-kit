// Minimal OpenXR 1.x capability probe for PICO Space Pro (Android 16 / PICO OS 6).
// Enumerates active runtime extensions and checks capabilities verified against libpxrruntime.so.
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

#include <openxr/openxr.h>

namespace {

bool hasExtension(const std::vector<std::string>& exts, const char* target) {
    return std::find(exts.begin(), exts.end(), target) != exts.end();
}

}  // namespace

int main() {
    uint32_t extCount = 0;
    XrResult res = xrEnumerateInstanceExtensionProperties(nullptr, 0, &extCount, nullptr);
    if (XR_FAILED(res) || extCount == 0) {
        std::cerr << "xrEnumerateInstanceExtensionProperties failed: " << res << "\n";
        return 1;
    }

    std::vector<XrExtensionProperties> props(extCount, {XR_TYPE_EXTENSION_PROPERTIES});
    res = xrEnumerateInstanceExtensionProperties(nullptr, extCount, &extCount, props.data());
    if (XR_FAILED(res)) {
        std::cerr << "Failed reading OpenXR extensions: " << res << "\n";
        return 1;
    }

    std::vector<std::string> names;
    names.reserve(props.size());
    for (const auto& p : props) {
        names.emplace_back(p.extensionName);
    }
    std::sort(names.begin(), names.end());

    std::cout << "Reported OpenXR instance extensions (" << names.size() << "):\n";
    for (const auto& name : names) {
        std::cout << "  - " << name << "\n";
    }

    std::cout << "\nKey Space Pro capability checks:\n";
    std::cout << "  Passthrough (FB/PICO)     : "
              << (hasExtension(names, "XR_FB_passthrough") || hasExtension(names, "XR_PICO_passthrough")) << "\n";
    std::cout << "  PICO Camera Image         : "
              << hasExtension(names, "XR_PICO_camera_image") << "\n";
    std::cout << "  Environment Depth (META)  : "
              << hasExtension(names, "XR_META_environment_depth") << "\n";
    std::cout << "  Guardian / Boundary (PICO): "
              << (hasExtension(names, "XR_PICO_boundary") || hasExtension(names, "XR_PICO_virtual_boundary")) << "\n";
    std::cout << "  Hand Tracking (EXT/KHR)   : "
              << (hasExtension(names, "XR_EXT_hand_tracking") || hasExtension(names, "XR_KHR_hand_tracking")) << "\n";
    std::cout << "  Eye Tracking & ETFR       : "
              << (hasExtension(names, "XR_PICO_eye_tracking") || hasExtension(names, "XR_META_foveation_eye_tracked")) << "\n";
    std::cout << "  Facial Simulation (BD)    : "
              << hasExtension(names, "XR_BD_facial_simulation") << "\n";
    std::cout << "  Spatial Mesh (EXT/BD/PICO): "
              << (hasExtension(names, "XR_EXT_spatial_mesh_tracking") || hasExtension(names, "XR_BD_spatial_mesh") ||
                  hasExtension(names, "XR_PICO_spatial_mesh"))
              << "\n";
    std::cout << "  Spatial Anchors (EXT/BD)  : "
              << (hasExtension(names, "XR_EXT_spatial_anchor") || hasExtension(names, "XR_BD_spatial_anchor")) << "\n";
    std::cout << "  Display Refresh Rate (FB) : "
              << hasExtension(names, "XR_FB_display_refresh_rate") << "\n";
    std::cout << "  SecureMR & Tensor Readback: "
              << (hasExtension(names, "XR_PICO_secure_mixed_reality") && hasExtension(names, "XR_PICO_readback_tensor"))
              << "\n";

    // After creating an XrInstance and XrSession with GraphicsBindingOpenGLESAndroidKHR:
    // Query safety boundary dimensions using:
    //   XrExtent2Df bounds{};
    //   xrGetReferenceSpaceBoundsRect(session, XR_REFERENCE_SPACE_TYPE_STAGE, &bounds);
    return 0;
}

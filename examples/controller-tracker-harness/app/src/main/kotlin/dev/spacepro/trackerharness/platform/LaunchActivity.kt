package dev.spacepro.trackerharness.platform

import android.os.Build
import android.os.Bundle
import android.window.OnBackInvokedCallback
import android.window.OnBackInvokedDispatcher
import com.pico.spatial.ui.platform.stub.SpatialLaunchActivity
import dev.spacepro.trackerharness.spatial.HarnessController

/**
 * Spatial entry Activity registering Android 13+ [OnBackInvokedCallback] (plus API 32 fallback)
 * so PICO OS 6 Left-Y / Right-B Back events are intercepted live by [HarnessController] without
 * terminating the application while the Back-Guard shield is armed.
 */
class LaunchActivity : SpatialLaunchActivity() {
    private var backCallback: OnBackInvokedCallback? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val cb = OnBackInvokedCallback {
                val handled = HarnessController.getInstance(applicationContext).handleSystemBackInvoked()
                if (!handled) {
                    finish()
                }
            }
            backCallback = cb
            onBackInvokedDispatcher.registerOnBackInvokedCallback(
                OnBackInvokedDispatcher.PRIORITY_DEFAULT,
                cb,
            )
        }
    }

    @Suppress("DEPRECATION")
    @Deprecated("Fallback for API 32 devices")
    override fun onBackPressed() {
        val handled = HarnessController.getInstance(applicationContext).handleSystemBackInvoked()
        if (!handled) {
            super.onBackPressed()
        }
    }

    override fun onDestroy() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            backCallback?.let { cb ->
                runCatching { onBackInvokedDispatcher.unregisterOnBackInvokedCallback(cb) }
            }
            backCallback = null
        }
        super.onDestroy()
    }
}

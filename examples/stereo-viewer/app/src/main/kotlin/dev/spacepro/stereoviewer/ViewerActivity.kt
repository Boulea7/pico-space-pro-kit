package dev.spacepro.stereoviewer

import android.app.Application
import android.content.Intent
import android.os.Bundle
import androidx.activity.result.contract.ActivityResultContracts
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.SpatialAppScope
import com.pico.spatial.ui.foundation.dsl.launch
import com.pico.spatial.ui.platform.stub.SpatialLaunchActivity

class ViewerApplication : Application() {
    lateinit var viewer: ViewerController
        private set

    override fun onCreate() {
        super.onCreate()
        viewer = ViewerController(this)
        launch(::content)
    }

    private fun content(scope: SpatialAppScope) = with(scope) {
        DefaultWindowContainer { PicoTheme { SelectionSound { ViewerScreen(viewer) } } }
    }
}

class ViewerActivity : SpatialLaunchActivity() {
    private val viewer get() = (application as ViewerApplication).viewer
    private val mediaPicker = registerForActivityResult(ActivityResultContracts.OpenDocument()) {
        it?.let { uri -> viewer.openExternal(uri, persistableOffered = true) }
    }
    private val depthPicker = registerForActivityResult(ActivityResultContracts.OpenDocument()) {
        it?.let { uri -> viewer.openMap(uri, persistableOffered = true) }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        viewer.attach(this)
        acceptMediaIntent(intent, restoring = savedInstanceState != null)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        if (acceptMediaIntent(intent)) setIntent(intent)
    }

    private fun acceptMediaIntent(intent: Intent?, restoring: Boolean = false): Boolean {
        val launch = resolveMediaLaunch(intent, restoring, viewer.hasSelection()) ?: return false
        viewer.openExternal(launch.uri, persistableOffered = launch.persistableOffered)
        return true
    }

    internal fun pickMedia() = mediaPicker.launch(arrayOf("image/*", "video/*"))
    internal fun pickDepth() = depthPicker.launch(arrayOf("image/*"))

    override fun onResume() {
        super.onResume()
        viewer.resume(this)
    }

    override fun onPause() {
        viewer.pause(this)
        super.onPause()
    }

    override fun onDestroy() {
        viewer.detach(this)
        super.onDestroy()
    }
}

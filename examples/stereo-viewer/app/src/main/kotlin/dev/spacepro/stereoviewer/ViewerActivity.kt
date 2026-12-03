package dev.spacepro.stereoviewer

import android.app.Application
import android.content.ContentResolver
import android.content.Intent
import android.os.Bundle
import androidx.activity.result.contract.ActivityResultContracts
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.SpatialAppScope
import com.pico.spatial.ui.foundation.dsl.launch
import com.pico.spatial.ui.platform.stub.SpatialLaunchActivity

internal fun shouldOpenViewIntent(action: String?, scheme: String?, restoring: Boolean, hasSelection: Boolean): Boolean =
    action == Intent.ACTION_VIEW && scheme == ContentResolver.SCHEME_CONTENT && (!restoring || !hasSelection)

class ViewerApplication : Application() {
    lateinit var viewer: ViewerController
        private set

    override fun onCreate() {
        super.onCreate()
        viewer = ViewerController(this)
        launch(::content)
    }

    private fun content(scope: SpatialAppScope) = with(scope) {
        DefaultWindowContainer { PicoTheme { ViewerScreen(viewer) } }
    }
}

class ViewerActivity : SpatialLaunchActivity() {
    private val viewer get() = (application as ViewerApplication).viewer
    private val mediaPicker = registerForActivityResult(ActivityResultContracts.OpenDocument()) {
        it?.let { uri -> viewer.open(uri) }
    }
    private val depthPicker = registerForActivityResult(ActivityResultContracts.OpenDocument()) {
        it?.let { uri -> viewer.openMap(uri) }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        viewer.attach(this)
        acceptViewIntent(intent, restoring = savedInstanceState != null)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        acceptViewIntent(intent)
    }

    private fun acceptViewIntent(intent: Intent?, restoring: Boolean = false) {
        val uri = intent?.data ?: return
        if (shouldOpenViewIntent(intent.action, uri.scheme, restoring, viewer.hasSelection())) viewer.open(uri)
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

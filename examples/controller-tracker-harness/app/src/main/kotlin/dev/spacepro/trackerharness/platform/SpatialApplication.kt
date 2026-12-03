package dev.spacepro.trackerharness.platform

import android.app.Application
import com.pico.spatial.ui.foundation.dsl.launch
import dev.spacepro.trackerharness.spatial.HarnessController
import dev.spacepro.trackerharness.trackerHarnessMainApp

class SpatialApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        val controller = HarnessController.getInstance(applicationContext)
        launch {
            trackerHarnessMainApp(scope = this, controller = controller)
        }
    }
}

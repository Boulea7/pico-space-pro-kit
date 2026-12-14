package com.example.spacepro.platform

import android.app.Application
import com.example.spacepro.mainApp
import com.example.spacepro.state.SpatialStarterController
import com.pico.spatial.ui.foundation.dsl.launch

class SpatialApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        SpatialStarterController.shared.restoreAppearance(getSharedPreferences("appearance", MODE_PRIVATE))
        launch(::mainApp)
    }
}

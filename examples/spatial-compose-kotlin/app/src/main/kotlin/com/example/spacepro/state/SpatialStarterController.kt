package com.example.spacepro.state

import android.content.SharedPreferences
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.example.spacepro.i18n.StarterLocale
import com.example.spacepro.i18n.StarterStrings

enum class SpatialRoute {
    WORKSPACE,
    TOKENS,
    MULTIWIN,
}

/**
 * Shared state holder bridging PICO Spatial Compose UI and LaunchActivity's OnBackInvokedCallback.
 * Defaults to Simplified Chinese (StarterLocale.ZH_CN) with live English toggle.
 */
class SpatialStarterController {
    var locale by mutableStateOf(StarterLocale.ZH_CN)
        private set

    var activeRoute by mutableStateOf(SpatialRoute.WORKSPACE)
        private set

    var commitCount by mutableIntStateOf(0)
        private set

    var audioCueCount by mutableIntStateOf(0)
        private set

    var inspectorOpen by mutableStateOf(false)
        private set

    private var appearance: SharedPreferences? = null
    var opaqueSurfaces by mutableStateOf(false)
        private set

    fun restoreAppearance(preferences: SharedPreferences) {
        appearance = preferences
        opaqueSurfaces = preferences.getBoolean("opaqueSurfaces", false)
    }

    fun chooseOpaqueSurfaces(opaque: Boolean) {
        opaqueSurfaces = opaque
        appearance?.edit()?.putBoolean("opaqueSurfaces", opaque)?.apply()
    }

    var statusText by mutableStateOf(StarterStrings.forLocale(StarterLocale.ZH_CN).statusReady)
        private set

    val copy
        get() = StarterStrings.forLocale(locale)

    fun selectRoute(route: SpatialRoute) {
        activeRoute = route
        val label = copy.tabLabels[route].orEmpty()
        statusText = copy.statusSwitchedTab(label)
    }

    fun recordCommit() {
        commitCount += 1
        statusText = copy.statusCommitted(commitCount)
    }

    fun recordAudioCue(audioResourceLoaded: Boolean) {
        audioCueCount += 1
        statusText = copy.statusAudioPlayed(audioCueCount, audioResourceLoaded)
    }

    fun openInspector() {
        inspectorOpen = true
        statusText = copy.statusInspectorOpened
    }

    fun closeInspector() {
        if (!inspectorOpen) return
        inspectorOpen = false
        statusText = copy.statusInspectorClosed
    }

    fun toggleInspector() {
        if (inspectorOpen) closeInspector() else openInspector()
    }

    fun resetSession() {
        commitCount = 0
        audioCueCount = 0
        inspectorOpen = false
        statusText = copy.statusReset
    }

    fun toggleLocale() {
        locale = if (locale == StarterLocale.ZH_CN) StarterLocale.EN_US else StarterLocale.ZH_CN
        statusText = copy.statusLocaleSwitched
    }

    /**
     * Handles Android 13+/16 & PICO 6DoF controller Y/B back gesture:
     * 1) Dismiss open Subwindow inspector first
     * 2) Return from secondary tab to primary WORKSPACE tab
     * 3) Return false at root so the system closes cleanly
     */
    fun handleSpatialBackNavigation(): Boolean {
        if (inspectorOpen) {
            closeInspector()
            return true
        }
        if (activeRoute != SpatialRoute.WORKSPACE) {
            selectRoute(SpatialRoute.WORKSPACE)
            return true
        }
        return false
    }

    companion object {
        val shared: SpatialStarterController = SpatialStarterController()
    }
}

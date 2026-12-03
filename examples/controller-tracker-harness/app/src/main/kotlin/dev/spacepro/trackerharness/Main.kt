package dev.spacepro.trackerharness

import androidx.compose.runtime.CompositionLocalProvider
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.Immersion
import com.pico.spatial.ui.foundation.dsl.SpatialAppScope
import com.pico.spatial.ui.foundation.dsl.Stage
import com.pico.spatial.ui.platform.LocalControllerHapticConfiguration
import dev.spacepro.trackerharness.spatial.HarnessController
import dev.spacepro.trackerharness.spatial.ZeroHoverBuzzHapticConfiguration
import dev.spacepro.trackerharness.ui.TrackerHarnessStageScreen
import dev.spacepro.trackerharness.ui.TrackerHarnessWorkspaceRoot

const val TRACKER_HARNESS_STAGE_ID = "TrackerHarnessFullStage"

/**
 * PICO OS 6 Spatial Compose 6.3.4 entrypoint:
 * 1. [DefaultWindowContainer] (`TrackerHarnessDeck`): Shared Space Day-1 Controller & Motion Tracker diagnostic cockpit.
 * 2. [Stage] (`TrackerHarnessFullStage`): Full Space Mixed Reality Stage activating real hardware TrackingPack streams
 *    (`ControllerTrackingProvider`, `BodyTrackingProvider`, `MotionTrackingProvider`, `Hand`, `Eye`, `HMD`).
 *
 * Wraps every container in [ZeroHoverBuzzHapticConfiguration] so passive gaze/ray hover never triggers motor chatter.
 */
fun trackerHarnessMainApp(
    scope: SpatialAppScope,
    controller: HarnessController,
) = with(scope) {
    DefaultWindowContainer {
        PicoTheme {
            CompositionLocalProvider(
                LocalControllerHapticConfiguration provides ZeroHoverBuzzHapticConfiguration,
            ) {
                TrackerHarnessWorkspaceRoot(controller = controller)
            }
        }
    }

    Stage(
        id = TRACKER_HARNESS_STAGE_ID,
        immersion = Immersion(0, 0, 100),
    ) {
        PicoTheme {
            CompositionLocalProvider(
                LocalControllerHapticConfiguration provides ZeroHoverBuzzHapticConfiguration,
            ) {
                TrackerHarnessStageScreen(controller = controller)
            }
        }
    }
}

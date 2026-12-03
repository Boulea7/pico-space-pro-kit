package dev.spacepro.trackerharness.spatial

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import com.pico.spatial.ui.platform.ControllerHapticConfiguration
import com.pico.spatial.ui.platform.HandController
import com.pico.spatial.ui.platform.HandControllerHapticType
import com.pico.spatial.ui.platform.LocalHandControllerHaptic
import com.pico.spatial.ui.platform.SpatialHandControllerHaptic
import dev.spacepro.trackerharness.model.HapticPulseSpec
import dev.spacepro.trackerharness.model.HapticTarget

/**
 * Enforces PICO Space Pro's "Zero Hover Buzz" anti-fatigue ergonomics redline:
 * provides [HandControllerHapticType.None] for hover, press, and step defaults so
 * passive gaze or controller ray sweep never triggers unwanted motor chatter.
 */
val ZeroHoverBuzzHapticConfiguration: ControllerHapticConfiguration =
    ControllerHapticConfiguration(
        hover = HandControllerHapticType.None,
        press = HandControllerHapticType.None,
        step = HandControllerHapticType.None,
        none = HandControllerHapticType.None,
    )

/**
 * Clean Compose-facing 50-500 Hz HyperSense broadband LRA haptic facade built directly
 * on top of PICO Spatial SDK 6.3.4's [LocalHandControllerHaptic] and
 * [HandControllerHapticType.custom].
 */
class SpatialHapticFeedback(
    private val platformHaptic: SpatialHandControllerHaptic,
) {
    /**
     * Fires a single deliberate 50-500 Hz pulse on the chosen controller(s).
     * Never call from hover handlers — only on intentional press/pinch commit.
     */
    fun controllerHapticFeedback(
        amplitude: Float = 0.45f,
        frequencyHz: Int = 170,
        durationMs: Int = 18,
        target: HapticTarget = HapticTarget.RIGHT,
        enabled: Boolean = true,
    ): Boolean {
        if (!enabled) return false
        val spec = HapticPulseSpec(
            frequencyHz = frequencyHz,
            amplitude = amplitude,
            durationMs = durationMs,
            target = target,
        ).clamped()
        val hapticType = HandControllerHapticType.custom(
            level = spec.toSdkLevel(),
            frequency = spec.frequencyHz,
            duration = spec.durationMs,
        ).coerceToValidRange()
        return dispatch(hapticType, spec.target)
    }

    /**
     * Immediately halts any active vibration on the target controller(s) by sending
     * a zero-level, zero-duration pulse.
     */
    fun stopAll(target: HapticTarget = HapticTarget.BOTH): Boolean {
        val stopType = HandControllerHapticType.custom(
            level = 0,
            frequency = 150,
            duration = 0,
        )
        return dispatch(stopType, target)
    }

    private fun dispatch(type: HandControllerHapticType, target: HapticTarget): Boolean {
        val targets = when (target) {
            HapticTarget.LEFT -> listOf(HandController.Left)
            HapticTarget.RIGHT -> listOf(HandController.Right)
            HapticTarget.BOTH -> listOf(HandController.Left, HandController.Right)
        }
        var dispatched = false
        for (hand in targets) {
            val ok = runCatching {
                platformHaptic.feedback(type, hand)
                true
            }.getOrDefault(false)
            if (ok) dispatched = true
        }
        return dispatched
    }
}

/**
 * Remembers a [SpatialHapticFeedback] bound to PICO OS 6's [LocalHandControllerHaptic].
 */
@Composable
fun rememberSpatialHapticFeedback(): SpatialHapticFeedback {
    val platformHaptic = LocalHandControllerHaptic.current
    return remember(platformHaptic) { SpatialHapticFeedback(platformHaptic) }
}

package dev.spacepro.trackerharness

import dev.spacepro.trackerharness.i18n.HarnessI18n
import dev.spacepro.trackerharness.model.AppLanguage
import dev.spacepro.trackerharness.model.BackGuardMachine
import dev.spacepro.trackerharness.model.BackGuardState
import dev.spacepro.trackerharness.model.BackSource
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.DriftDetector
import dev.spacepro.trackerharness.model.DriftReasonCode
import dev.spacepro.trackerharness.model.DriftSeverity
import dev.spacepro.trackerharness.model.HapticPulseSpec
import dev.spacepro.trackerharness.model.InputTier
import dev.spacepro.trackerharness.model.InputTierArbiter
import dev.spacepro.trackerharness.model.QuatData
import dev.spacepro.trackerharness.model.QuaternionMath
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class HarnessModelsTest {

    @Test
    fun `quaternion euler roundtrip and angular delta are accurate`() {
        val identity = QuatData(0f, 0f, 0f, 1f)
        val yaw45 = QuaternionMath.fromEulerDegrees(pitchDeg = 0f, yawDeg = 45f, rollDeg = 0f)
        val delta = QuaternionMath.angularDeltaDegrees(identity, yaw45)
        assertEquals(45f, delta, 0.5f)
        val euler = QuaternionMath.toEulerDegrees(yaw45)
        assertEquals(45f, euler.yaw, 0.5f)
    }

    @Test
    fun `5-tier input arbiter prioritizes 6DoF controller and falls back cleanly`() {
        assertEquals(
            InputTier.SPACE_CONTROLLER,
            InputTierArbiter.resolveActiveTier(
                controllerConnected = true,
                controllerRecentlyActive = true,
                externalHidConnected = true,
                directHandNearTouch = true,
                handTrackingActive = true,
                eyeTrackingActive = true,
            ),
        )
        assertEquals(
            InputTier.DIRECT_HAND,
            InputTierArbiter.resolveActiveTier(
                controllerConnected = true,
                controllerRecentlyActive = false,
                externalHidConnected = false,
                directHandNearTouch = true,
                handTrackingActive = true,
                eyeTrackingActive = true,
            ),
        )
        assertEquals(
            InputTier.EYE_PINCH,
            InputTierArbiter.resolveActiveTier(
                controllerConnected = false,
                controllerRecentlyActive = false,
                externalHidConnected = true,
                directHandNearTouch = false,
                handTrackingActive = false,
                eyeTrackingActive = true,
            ),
        )
        assertEquals(
            InputTier.KEYBOARD_MOUSE_GAMEPAD,
            InputTierArbiter.resolveActiveTier(
                controllerConnected = false,
                controllerRecentlyActive = false,
                externalHidConnected = true,
                directHandNearTouch = false,
                handTrackingActive = false,
                eyeTrackingActive = false,
            ),
        )
        assertEquals(
            InputTier.VOICE_CHIPS,
            InputTierArbiter.resolveActiveTier(
                controllerConnected = false,
                controllerRecentlyActive = false,
                externalHidConnected = false,
                directHandNearTouch = false,
                handTrackingActive = false,
                eyeTrackingActive = false,
            ),
        )
    }

    @Test
    fun `trigger hysteresis engages at 0_75 and releases at 0_45`() {
        assertFalse(InputTierArbiter.applyTriggerHysteresis(previousCommitted = false, analogValue = 0.70f))
        assertTrue(InputTierArbiter.applyTriggerHysteresis(previousCommitted = false, analogValue = 0.78f))
        assertTrue(InputTierArbiter.applyTriggerHysteresis(previousCommitted = true, analogValue = 0.52f))
        assertFalse(InputTierArbiter.applyTriggerHysteresis(previousCommitted = true, analogValue = 0.40f))
    }

    @Test
    fun `haptic spec clamps strictly to 50-500 Hz broadband range and 0-255 SDK level`() {
        val low = HapticPulseSpec(frequencyHz = 10, amplitude = -0.2f, durationMs = 2).clamped()
        assertEquals(50, low.frequencyHz)
        assertEquals(0f, low.amplitude, 0.001f)
        assertEquals(8, low.durationMs)
        assertEquals(0, low.toSdkLevel())

        val high = HapticPulseSpec(frequencyHz = 999, amplitude = 1.5f, durationMs = 999).clamped()
        assertEquals(500, high.frequencyHz)
        assertEquals(1f, high.amplitude, 0.001f)
        assertEquals(200, high.durationMs)
        assertEquals(255, high.toSdkLevel())
        assertTrue(HapticPulseSpec.ZERO_HOVER_BUZZ_ENFORCED)
    }

    @Test
    fun `body skeleton defines all 24 joints with 3 waist-ankle primary anchors`() {
        assertEquals(24, BodyJointId.entries.size)
        val anchors = BodyJointId.entries.filter { it.isPrimaryTrackerAnchor }
        assertEquals(listOf(BodyJointId.PELVIS, BodyJointId.LEFT_ANKLE, BodyJointId.RIGHT_ANKLE), anchors)
    }

    @Test
    fun `drift detector flags magnetic yaw divergence, angular spike, and uncalibrated states`() {
        val hmd = QuatData(0f, 0f, 0f, 1f)
        val pelvisDrifted = QuaternionMath.fromEulerDegrees(0f, 70f, 0f)
        val magneticDrift = DriftDetector.assess(
            bodyStatus = "VALID",
            bodyMessage = "NO_ERROR",
            previousPelvis = pelvisDrifted,
            currentPelvis = pelvisDrifted,
            hmdRotation = hmd,
            frameAgeMs = 15L,
            hasLiveData = true,
        )
        assertEquals(DriftSeverity.WARNING, magneticDrift.severity)
        assertEquals(DriftReasonCode.MAGNETIC_YAW_DIVERGENCE, magneticDrift.reason)

        val spike = DriftDetector.assess(
            bodyStatus = "VALID",
            bodyMessage = "NO_ERROR",
            previousPelvis = hmd,
            currentPelvis = QuaternionMath.fromEulerDegrees(0f, 40f, 0f),
            hmdRotation = hmd,
            frameAgeMs = 15L,
            hasLiveData = true,
        )
        assertEquals(DriftSeverity.WARNING, spike.severity)
        assertEquals(DriftReasonCode.ANGULAR_SPIKE, spike.reason)

        val uncalibrated = DriftDetector.assess(
            bodyStatus = "INVALID",
            bodyMessage = "TRACKER_NOT_CALIBRATED",
            previousPelvis = null,
            currentPelvis = null,
            hmdRotation = null,
            frameAgeMs = 0L,
            hasLiveData = false,
        )
        assertEquals(DriftSeverity.WARNING, uncalibrated.severity)
        assertEquals(DriftReasonCode.TRACKER_NOT_CALIBRATED, uncalibrated.reason)
    }

    @Test
    fun `back guard intercepts Left-Y and Right-B cleanly and dismisses layered modal first`() {
        val initial = BackGuardState(guardArmed = true, verificationModalOpen = true)
        val r1 = BackGuardMachine.onBackInvoked(initial, BackSource.LEFT_Y, 1000L, "12:00:01")
        assertTrue(r1.consumed)
        assertFalse(r1.nextState.verificationModalOpen)
        assertEquals(1, r1.nextState.interceptedCount)
        assertEquals(1, r1.nextState.leftYCount)
        assertTrue(r1.nextState.events.first().dismissedModal)

        val r2 = BackGuardMachine.onBackInvoked(r1.nextState, BackSource.RIGHT_B, 2000L, "12:00:02")
        assertTrue(r2.consumed)
        assertEquals(2, r2.nextState.interceptedCount)
        assertEquals(1, r2.nextState.rightBCount)
        assertFalse(r2.nextState.events.first().dismissedModal)

        val disarmed = r2.nextState.copy(guardArmed = false)
        val r3 = BackGuardMachine.onBackInvoked(disarmed, BackSource.SYSTEM_BACK, 3000L, "12:00:03")
        assertFalse(r3.consumed)
    }

    @Test
    fun `bilingual i18n copy covers both Simplified Chinese and English cleanly`() {
        val zh = HarnessI18n.copyFor(AppLanguage.ZH_CN)
        val en = HarnessI18n.copyFor(AppLanguage.EN_US)
        assertTrue(zh.appTitle.isNotBlank())
        assertTrue(en.appTitle.isNotBlank())
        assertEquals(4, zh.tabShort.size)
        assertEquals(4, en.tabShort.size)
        assertEquals(5, zh.tierNames.size)
        assertEquals(5, en.tierNames.size)
        assertTrue(zh.driftMetricsFormat(12.5f, 3.2f).contains("Δ偏航"))
        assertTrue(en.driftMetricsFormat(12.5f, 3.2f).contains("ΔYaw"))
    }
}

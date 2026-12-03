package dev.spacepro.trackerharness.model

import kotlin.math.abs
import kotlin.math.acos
import kotlin.math.asin
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.roundToInt
import kotlin.math.sin
import kotlin.math.sqrt

enum class AppLanguage {
    ZH_CN,
    EN_US,
}

enum class HarnessTab {
    CONTROLLERS,
    HAPTICS,
    BODY_TRACKERS,
    BACK_GUARD,
}

enum class InputTier(val level: Int) {
    EYE_PINCH(1),
    DIRECT_HAND(2),
    SPACE_CONTROLLER(3),
    KEYBOARD_MOUSE_GAMEPAD(4),
    VOICE_CHIPS(5),
}

enum class HapticTarget {
    LEFT,
    RIGHT,
    BOTH,
}

enum class SkeletonProjection {
    FRONT_2D,
    SIDE_2D,
    TOP_DOWN,
    ORBIT_3D,
}

enum class DriftSeverity {
    NOMINAL,
    CAUTION,
    WARNING,
}

enum class CalibrationStatus {
    IDLE,
    COUNTDOWN,
    COMPLETED,
    FALLBACK_GUIDED,
}

enum class BackSource {
    LEFT_Y,
    RIGHT_B,
    SYSTEM_BACK,
}

data class Vec3(
    val x: Float = 0f,
    val y: Float = 0f,
    val z: Float = 0f,
)

data class QuatData(
    val x: Float = 0f,
    val y: Float = 0f,
    val z: Float = 0f,
    val w: Float = 1f,
)

data class EulerDeg(
    val pitch: Float = 0f,
    val yaw: Float = 0f,
    val roll: Float = 0f,
)

/**
 * Pure quaternion & drift math helpers (100% JVM unit-testable).
 */
object QuaternionMath {
    private const val RAD_TO_DEG = 57.2957795f

    fun norm(q: QuatData): Float = sqrt(q.x * q.x + q.y * q.y + q.z * q.z + q.w * q.w)

    fun normalize(q: QuatData): QuatData {
        val len = norm(q)
        if (len < 1e-6f) return QuatData(0f, 0f, 0f, 1f)
        return QuatData(q.x / len, q.y / len, q.z / len, q.w / len)
    }

    /**
     * Converts a right-handed OpenXR/PICO quaternion to Euler pitch/yaw/roll in degrees.
     */
    fun toEulerDegrees(q: QuatData): EulerDeg {
        val n = normalize(q)
        val sinrCosp = 2f * (n.w * n.x + n.y * n.z)
        val cosrCosp = 1f - 2f * (n.x * n.x + n.y * n.y)
        val pitch = atan2(sinrCosp, cosrCosp) * RAD_TO_DEG

        val sinp = (2f * (n.w * n.y - n.z * n.x)).coerceIn(-1f, 1f)
        val yaw = asin(sinp) * RAD_TO_DEG

        val sinyCosp = 2f * (n.w * n.z + n.x * n.y)
        val cosyCosp = 1f - 2f * (n.y * n.y + n.z * n.z)
        val roll = atan2(sinyCosp, cosyCosp) * RAD_TO_DEG

        return EulerDeg(pitch = pitch, yaw = yaw, roll = roll)
    }

    /**
     * Shortest angular separation between two orientations in degrees [0, 180].
     */
    fun angularDeltaDegrees(a: QuatData, b: QuatData): Float {
        val na = normalize(a)
        val nb = normalize(b)
        val dot = abs(na.x * nb.x + na.y * nb.y + na.z * nb.z + na.w * nb.w).coerceIn(0f, 1f)
        return 2f * acos(dot) * RAD_TO_DEG
    }

    /**
     * Projects the local -Z forward vector onto the horizontal XZ plane and returns heading yaw in degrees.
     */
    fun horizontalYawDegrees(q: QuatData): Float {
        val n = normalize(q)
        val fx = -2f * (n.x * n.z + n.w * n.y)
        val fz = -(1f - 2f * (n.x * n.x + n.y * n.y))
        return atan2(fx, -fz) * RAD_TO_DEG
    }

    fun shortestAngleDiffDegrees(aDeg: Float, bDeg: Float): Float {
        var diff = (aDeg - bDeg) % 360f
        if (diff > 180f) diff -= 360f
        if (diff < -180f) diff += 360f
        return abs(diff)
    }

    fun fromEulerDegrees(pitchDeg: Float, yawDeg: Float, rollDeg: Float): QuatData {
        val p = pitchDeg / RAD_TO_DEG * 0.5f
        val y = yawDeg / RAD_TO_DEG * 0.5f
        val r = rollDeg / RAD_TO_DEG * 0.5f
        val cp = cos(p)
        val sp = sin(p)
        val cy = cos(y)
        val sy = sin(y)
        val cr = cos(r)
        val sr = sin(r)
        return normalize(
            QuatData(
                x = sp * cy * cr - cp * sy * sr,
                y = cp * sy * cr + sp * cy * sr,
                z = cp * cy * sr - sp * sy * cr,
                w = cp * cy * cr + sp * sy * sr,
            ),
        )
    }
}

data class ControllerSideSnapshot(
    val connected: Boolean = false,
    val position: Vec3 = Vec3(),
    val rotation: QuatData = QuatData(),
    val eulerDeg: EulerDeg = EulerDeg(),
    val triggerValue: Float = 0f,
    val triggerPressed: Boolean = false,
    val triggerTouched: Boolean = false,
    val gripValue: Float = 0f,
    val gripPressed: Boolean = false,
    val thumbstickX: Float = 0f,
    val thumbstickY: Float = 0f,
    val thumbstickPressed: Boolean = false,
    val thumbstickTouched: Boolean = false,
    val primaryButtonPressed: Boolean = false,
    val primaryButtonTouched: Boolean = false,
    val secondaryButtonPressed: Boolean = false,
    val secondaryButtonTouched: Boolean = false,
    val batteryPercent: Int? = null,
    val sampleRateHz: Int = 0,
    val lastUpdateEpochMs: Long = 0L,
)

data class ControllerTelemetryState(
    val supportState: String = "STANDBY",
    val providerState: String = "STOPPED",
    val left: ControllerSideSnapshot = ControllerSideSnapshot(),
    val right: ControllerSideSnapshot = ControllerSideSnapshot(),
    val hmdActive: Boolean = false,
    val hmdRotation: QuatData = QuatData(),
    val eyeTrackingActive: Boolean = false,
    val handTrackingActive: Boolean = false,
    val directHandNearTouch: Boolean = false,
    val externalHidConnected: Boolean = false,
    val externalHidName: String = "",
    val activeTier: InputTier = InputTier.EYE_PINCH,
    val lastHandoffNote: String = "",
)

/**
 * Resolves the active input tier across the 5-tier PICO Space Pro fallback ladder.
 */
object InputTierArbiter {
    const val TRIGGER_ENGAGE_THRESHOLD = 0.75f
    const val TRIGGER_RELEASE_THRESHOLD = 0.45f

    fun resolveActiveTier(
        controllerConnected: Boolean,
        controllerRecentlyActive: Boolean,
        externalHidConnected: Boolean,
        directHandNearTouch: Boolean,
        handTrackingActive: Boolean,
        eyeTrackingActive: Boolean,
    ): InputTier =
        when {
            controllerConnected && controllerRecentlyActive -> InputTier.SPACE_CONTROLLER
            directHandNearTouch && handTrackingActive -> InputTier.DIRECT_HAND
            eyeTrackingActive || handTrackingActive -> InputTier.EYE_PINCH
            externalHidConnected -> InputTier.KEYBOARD_MOUSE_GAMEPAD
            else -> InputTier.VOICE_CHIPS
        }

    fun applyTriggerHysteresis(previousCommitted: Boolean, analogValue: Float): Boolean =
        when {
            !previousCommitted && analogValue >= TRIGGER_ENGAGE_THRESHOLD -> true
            previousCommitted && analogValue <= TRIGGER_RELEASE_THRESHOLD -> false
            else -> previousCommitted
        }
}

/**
 * Validated HyperSense 50-500 Hz broadband LRA pulse parameters.
 */
data class HapticPulseSpec(
    val frequencyHz: Int = 170,
    val amplitude: Float = 0.45f,
    val durationMs: Int = 18,
    val target: HapticTarget = HapticTarget.RIGHT,
) {
    fun clamped(): HapticPulseSpec =
        copy(
            frequencyHz = frequencyHz.coerceIn(MIN_FREQUENCY_HZ, MAX_FREQUENCY_HZ),
            amplitude = amplitude.coerceIn(0f, 1f),
            durationMs = durationMs.coerceIn(MIN_DURATION_MS, MAX_DURATION_MS),
        )

    fun toSdkLevel(): Int = (amplitude.coerceIn(0f, 1f) * 255f).roundToInt().coerceIn(0, 255)

    companion object {
        const val MIN_FREQUENCY_HZ = 50
        const val MAX_FREQUENCY_HZ = 500
        const val MIN_DURATION_MS = 8
        const val MAX_DURATION_MS = 200
        const val ZERO_HOVER_BUZZ_ENFORCED = true
    }
}

enum class HapticPresetId(
    val frequencyHz: Int,
    val amplitude: Float,
    val durationMs: Int,
) {
    ELASTIC_THUMP(75, 0.60f, 55),
    CRISP_COMMIT(170, 0.45f, 18),
    DETENT_TICK(300, 0.30f, 12),
    BROADBAND_PING(450, 0.35f, 15),
}

data class HapticPulseRecord(
    val id: Long,
    val timestampLabel: String,
    val target: HapticTarget,
    val frequencyHz: Int,
    val amplitude: Float,
    val durationMs: Int,
    val deliveredToHardware: Boolean,
)

data class HapticTesterState(
    val masterEnabled: Boolean = true,
    val hoverBuzzBlockedCount: Int = 0,
    val spec: HapticPulseSpec = HapticPulseSpec(),
    val sweepRunning: Boolean = false,
    val sweepCurrentHz: Int = 0,
    val lastPulseEpochMs: Long = 0L,
    val pulseCount: Int = 0,
    val recentPulses: List<HapticPulseRecord> = emptyList(),
)

/**
 * Standard 24-joint PICO Body Tracking topology (`BodyTrackerRole` / `XR_BD_body_tracking`, Index 0..23).
 */
enum class BodyJointId(
    val index: Int,
    val zhLabel: String,
    val enLabel: String,
    val isPrimaryTrackerAnchor: Boolean = false,
) {
    PELVIS(0, "骨盆 / 腰部主锚点", "Pelvis (Waist Anchor)", isPrimaryTrackerAnchor = true),
    LEFT_HIP(1, "左髋", "Left Hip"),
    RIGHT_HIP(2, "右髋", "Right Hip"),
    SPINE1(3, "下脊柱", "Spine 1"),
    LEFT_KNEE(4, "左膝", "Left Knee"),
    RIGHT_KNEE(5, "右膝", "Right Knee"),
    SPINE2(6, "中脊柱", "Spine 2"),
    LEFT_ANKLE(7, "左踝锚点", "Left Ankle Anchor", isPrimaryTrackerAnchor = true),
    RIGHT_ANKLE(8, "右踝锚点", "Right Ankle Anchor", isPrimaryTrackerAnchor = true),
    SPINE3(9, "胸廓", "Spine 3"),
    LEFT_FOOT(10, "左脚掌", "Left Foot"),
    RIGHT_FOOT(11, "右脚掌", "Right Foot"),
    NECK(12, "颈部", "Neck"),
    LEFT_COLLAR(13, "左锁骨", "Left Collar"),
    RIGHT_COLLAR(14, "右锁骨", "Right Collar"),
    HEAD(15, "头部 (HMD)", "Head (HMD)"),
    LEFT_SHOULDER(16, "左肩", "Left Shoulder"),
    RIGHT_SHOULDER(17, "右肩", "Right Shoulder"),
    LEFT_ELBOW(18, "左肘", "Left Elbow"),
    RIGHT_ELBOW(19, "右肘", "Right Elbow"),
    LEFT_WRIST(20, "左腕", "Left Wrist"),
    RIGHT_WRIST(21, "右腕", "Right Wrist"),
    LEFT_HAND(22, "左手", "Left Hand"),
    RIGHT_HAND(23, "右手", "Right Hand"),
    ;

    companion object {
        val SKELETON_BONES: List<Pair<BodyJointId, BodyJointId>> = listOf(
            PELVIS to SPINE1,
            SPINE1 to SPINE2,
            SPINE2 to SPINE3,
            SPINE3 to NECK,
            NECK to HEAD,
            SPINE3 to LEFT_COLLAR,
            LEFT_COLLAR to LEFT_SHOULDER,
            LEFT_SHOULDER to LEFT_ELBOW,
            LEFT_ELBOW to LEFT_WRIST,
            LEFT_WRIST to LEFT_HAND,
            SPINE3 to RIGHT_COLLAR,
            RIGHT_COLLAR to RIGHT_SHOULDER,
            RIGHT_SHOULDER to RIGHT_ELBOW,
            RIGHT_ELBOW to RIGHT_WRIST,
            RIGHT_WRIST to RIGHT_HAND,
            PELVIS to LEFT_HIP,
            LEFT_HIP to LEFT_KNEE,
            LEFT_KNEE to LEFT_ANKLE,
            LEFT_ANKLE to LEFT_FOOT,
            PELVIS to RIGHT_HIP,
            RIGHT_HIP to RIGHT_KNEE,
            RIGHT_KNEE to RIGHT_ANKLE,
            RIGHT_ANKLE to RIGHT_FOOT,
        )
    }
}

data class JointSnapshot(
    val id: BodyJointId,
    val position: Vec3,
    val rotation: QuatData,
    val eulerDeg: EulerDeg = QuaternionMath.toEulerDegrees(rotation),
)

data class MotionTrackerNodeSnapshot(
    val trackerId: Long,
    val slotLabel: String,
    val connected: Boolean = false,
    val batteryPercent: Int? = null,
    val chargingState: String = "UNKNOWN",
    val position: Vec3 = Vec3(),
    val rotation: QuatData = QuatData(),
    val lastKeyEventMs: Long = 0L,
)

enum class DriftReasonCode {
    OK,
    SDK_LIMITED_OR_INVALID,
    TRACKER_OCCLUDED,
    TRACKER_NOT_CALIBRATED,
    QUATERNION_NORM_ANOMALY,
    MAGNETIC_YAW_DIVERGENCE,
    ANGULAR_SPIKE,
    FRAME_STALE,
}

data class DriftAssessment(
    val severity: DriftSeverity = DriftSeverity.NOMINAL,
    val reason: DriftReasonCode = DriftReasonCode.OK,
    val pelvisHeadYawDeltaDeg: Float = 0f,
    val maxAngularJumpDeg: Float = 0f,
    val staleDurationMs: Long = 0L,
)

/**
 * Real-time heuristic detector for magnetic-interference yaw drift, optical occlusion,
 * quaternion corruption, and uncalibrated body-tracker states.
 */
object DriftDetector {
    const val ANGULAR_SPIKE_WARNING_DEG = 28f
    const val YAW_DIVERGENCE_WARNING_DEG = 58f
    const val YAW_DIVERGENCE_CAUTION_DEG = 40f
    const val STALE_FRAME_WARNING_MS = 450L

    fun assess(
        bodyStatus: String,
        bodyMessage: String,
        previousPelvis: QuatData?,
        currentPelvis: QuatData?,
        hmdRotation: QuatData?,
        frameAgeMs: Long,
        hasLiveData: Boolean,
    ): DriftAssessment {
        if (!hasLiveData) {
            return when {
                bodyMessage.contains("NOT_CALIBRATED", ignoreCase = true) ->
                    DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.TRACKER_NOT_CALIBRATED)
                bodyMessage.contains("INVISIBILITY", ignoreCase = true) ->
                    DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.TRACKER_OCCLUDED)
                else -> DriftAssessment(DriftSeverity.NOMINAL, DriftReasonCode.OK)
            }
        }

        val pelvisQ = currentPelvis ?: QuatData()
        val normErr = abs(QuaternionMath.norm(pelvisQ) - 1f)
        val jumpDeg = if (previousPelvis != null) {
            QuaternionMath.angularDeltaDegrees(previousPelvis, pelvisQ)
        } else {
            0f
        }
        val yawDeltaDeg = if (hmdRotation != null) {
            QuaternionMath.shortestAngleDiffDegrees(
                QuaternionMath.horizontalYawDegrees(pelvisQ),
                QuaternionMath.horizontalYawDegrees(hmdRotation),
            )
        } else {
            0f
        }

        return when {
            bodyMessage.contains("NOT_CALIBRATED", ignoreCase = true) ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.TRACKER_NOT_CALIBRATED, yawDeltaDeg, jumpDeg, frameAgeMs)
            bodyMessage.contains("INVISIBILITY", ignoreCase = true) ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.TRACKER_OCCLUDED, yawDeltaDeg, jumpDeg, frameAgeMs)
            bodyMessage.contains("DATA_ERROR", ignoreCase = true) ||
                bodyMessage.contains("POSE_ERROR", ignoreCase = true) ||
                bodyStatus.equals("INVALID", ignoreCase = true) ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.SDK_LIMITED_OR_INVALID, yawDeltaDeg, jumpDeg, frameAgeMs)
            normErr > 0.08f ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.QUATERNION_NORM_ANOMALY, yawDeltaDeg, jumpDeg, frameAgeMs)
            jumpDeg >= ANGULAR_SPIKE_WARNING_DEG ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.ANGULAR_SPIKE, yawDeltaDeg, jumpDeg, frameAgeMs)
            yawDeltaDeg >= YAW_DIVERGENCE_WARNING_DEG ->
                DriftAssessment(DriftSeverity.WARNING, DriftReasonCode.MAGNETIC_YAW_DIVERGENCE, yawDeltaDeg, jumpDeg, frameAgeMs)
            frameAgeMs >= STALE_FRAME_WARNING_MS ->
                DriftAssessment(DriftSeverity.CAUTION, DriftReasonCode.FRAME_STALE, yawDeltaDeg, jumpDeg, frameAgeMs)
            bodyStatus.equals("LIMITED", ignoreCase = true) ->
                DriftAssessment(DriftSeverity.CAUTION, DriftReasonCode.SDK_LIMITED_OR_INVALID, yawDeltaDeg, jumpDeg, frameAgeMs)
            yawDeltaDeg >= YAW_DIVERGENCE_CAUTION_DEG ->
                DriftAssessment(DriftSeverity.CAUTION, DriftReasonCode.MAGNETIC_YAW_DIVERGENCE, yawDeltaDeg, jumpDeg, frameAgeMs)
            else ->
                DriftAssessment(DriftSeverity.NOMINAL, DriftReasonCode.OK, yawDeltaDeg, jumpDeg, frameAgeMs)
        }
    }
}

data class BodyTrackerTelemetryState(
    val bodySupportState: String = "STANDBY",
    val bodyProviderState: String = "STOPPED",
    val bodyStatus: String = "NONE",
    val bodyMessage: String = "NONE",
    val motionSupportState: String = "STANDBY",
    val motionProviderState: String = "STOPPED",
    val joints: Map<BodyJointId, JointSnapshot> = emptyMap(),
    val trackers: List<MotionTrackerNodeSnapshot> = emptyList(),
    val projection: SkeletonProjection = SkeletonProjection.ORBIT_3D,
    val orbitYawDeg: Float = 22f,
    val showAll24Table: Boolean = false,
    val drift: DriftAssessment = DriftAssessment(),
    val calibrationStatus: CalibrationStatus = CalibrationStatus.IDLE,
    val calibrationCountdownSec: Int = 0,
    val calibrationChannelNote: String = "",
    val sampleRateHz: Int = 0,
    val lastFrameEpochMs: Long = 0L,
)

data class BackInterceptionEvent(
    val seq: Int,
    val timestampLabel: String,
    val source: BackSource,
    val dismissedModal: Boolean,
    val appKeptAlive: Boolean,
)

data class BackGuardState(
    val guardArmed: Boolean = true,
    val verificationModalOpen: Boolean = false,
    val interceptedCount: Int = 0,
    val leftYCount: Int = 0,
    val rightBCount: Int = 0,
    val systemBackCount: Int = 0,
    val lastSource: BackSource? = null,
    val lastInterceptEpochMs: Long = 0L,
    val events: List<BackInterceptionEvent> = emptyList(),
)

data class BackInterceptionResult(
    val consumed: Boolean,
    val nextState: BackGuardState,
)

/**
 * Pure state machine for verifying Android 13+ OnBackInvokedCallback interception of
 * PICO 6DoF Left-Y / Right-B buttons without terminating the app.
 */
object BackGuardMachine {
    private const val MAX_EVENTS = 12

    fun onBackInvoked(
        current: BackGuardState,
        source: BackSource,
        nowMs: Long,
        timestampLabel: String,
    ): BackInterceptionResult {
        if (current.verificationModalOpen) {
            val nextSeq = current.interceptedCount + 1
            val ev = BackInterceptionEvent(
                seq = nextSeq,
                timestampLabel = timestampLabel,
                source = source,
                dismissedModal = true,
                appKeptAlive = true,
            )
            return BackInterceptionResult(
                consumed = true,
                nextState = current.copy(
                    verificationModalOpen = false,
                    interceptedCount = nextSeq,
                    leftYCount = current.leftYCount + if (source == BackSource.LEFT_Y) 1 else 0,
                    rightBCount = current.rightBCount + if (source == BackSource.RIGHT_B) 1 else 0,
                    systemBackCount = current.systemBackCount + if (source == BackSource.SYSTEM_BACK) 1 else 0,
                    lastSource = source,
                    lastInterceptEpochMs = nowMs,
                    events = (listOf(ev) + current.events).take(MAX_EVENTS),
                ),
            )
        }

        if (!current.guardArmed) {
            return BackInterceptionResult(consumed = false, nextState = current)
        }

        val nextSeq = current.interceptedCount + 1
        val ev = BackInterceptionEvent(
            seq = nextSeq,
            timestampLabel = timestampLabel,
            source = source,
            dismissedModal = false,
            appKeptAlive = true,
        )
        return BackInterceptionResult(
            consumed = true,
            nextState = current.copy(
                interceptedCount = nextSeq,
                leftYCount = current.leftYCount + if (source == BackSource.LEFT_Y) 1 else 0,
                rightBCount = current.rightBCount + if (source == BackSource.RIGHT_B) 1 else 0,
                systemBackCount = current.systemBackCount + if (source == BackSource.SYSTEM_BACK) 1 else 0,
                lastSource = source,
                lastInterceptEpochMs = nowMs,
                events = (listOf(ev) + current.events).take(MAX_EVENTS),
            ),
        )
    }
}

data class HarnessUiState(
    val language: AppLanguage = AppLanguage.ZH_CN,
    val activeTab: HarnessTab = HarnessTab.CONTROLLERS,
    val fullSpaceStageOpen: Boolean = false,
    val signalPreviewMode: Boolean = false,
    val previewInjectMagneticDrift: Boolean = false,
    val inspectorOpen: Boolean = false,
    val controllers: ControllerTelemetryState = ControllerTelemetryState(),
    val haptics: HapticTesterState = HapticTesterState(),
    val body: BodyTrackerTelemetryState = BodyTrackerTelemetryState(),
    val backGuard: BackGuardState = BackGuardState(),
)

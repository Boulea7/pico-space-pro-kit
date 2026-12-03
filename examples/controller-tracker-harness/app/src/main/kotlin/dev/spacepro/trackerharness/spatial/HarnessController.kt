package dev.spacepro.trackerharness.spatial

import android.content.Context
import com.pico.spatial.tracking.body.BodyTrackingProvider
import com.pico.spatial.tracking.motion.MotionTrackingProvider
import dev.spacepro.trackerharness.model.AppLanguage
import dev.spacepro.trackerharness.model.BackGuardMachine
import dev.spacepro.trackerharness.model.BackSource
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.CalibrationStatus
import dev.spacepro.trackerharness.model.ControllerSideSnapshot
import dev.spacepro.trackerharness.model.DriftDetector
import dev.spacepro.trackerharness.model.HapticPresetId
import dev.spacepro.trackerharness.model.HapticPulseRecord
import dev.spacepro.trackerharness.model.HapticTarget
import dev.spacepro.trackerharness.model.HarnessTab
import dev.spacepro.trackerharness.model.HarnessUiState
import dev.spacepro.trackerharness.model.InputTierArbiter
import dev.spacepro.trackerharness.model.JointSnapshot
import dev.spacepro.trackerharness.model.MotionTrackerNodeSnapshot
import dev.spacepro.trackerharness.model.QuatData
import dev.spacepro.trackerharness.model.QuaternionMath
import dev.spacepro.trackerharness.model.SkeletonProjection
import dev.spacepro.trackerharness.model.Vec3
import dev.spacepro.trackerharness.spatial.PicoSdkMappers.toQuatData
import dev.spacepro.trackerharness.spatial.PicoSdkMappers.toSnapshot
import dev.spacepro.trackerharness.spatial.PicoSdkMappers.toVec3
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import kotlin.math.cos
import kotlin.math.roundToInt
import kotlin.math.sin

/**
 * Process-wide reactive controller shared across [dev.spacepro.trackerharness.platform.LaunchActivity],
 * the Shared Space `DefaultWindowContainer`, and the Full Space `Stage`.
 */
class HarnessController private constructor(
    private val appContext: Context,
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)

    private val _state = MutableStateFlow(HarnessUiState())
    val state: StateFlow<HarnessUiState> = _state.asStateFlow()

    private var handles: LiveTrackingHandles? = null
    private var trackingJob: Job? = null
    private var previewJob: Job? = null
    private var calibrationJob: Job? = null
    private var sweepJob: Job? = null

    private var previousPelvisRotation: QuatData? = null
    private var lastControllerPoseMs: Long = 0L
    private var lastBodyPoseMs: Long = 0L
    private var lastLeftYDownMs: Long = 0L
    private var lastRightBDownMs: Long = 0L
    private var pulseSeq: Long = 0L

    private val clockFormatter = SimpleDateFormat("HH:mm:ss", Locale.US)

    fun startTrackingSession(inFullSpace: Boolean = false) {
        _state.update { it.copy(fullSpaceStageOpen = inFullSpace) }
        if (handles != null) {
            refreshProviderSnapshots()
            return
        }

        val started = HardwareTrackingStarter.startAll(
            onControllerAction = { actionData ->
                val now = System.currentTimeMillis()
                actionData.left?.let { leftAction ->
                    if (leftAction.yButtonPressed) lastLeftYDownMs = now
                }
                actionData.right?.let { rightAction ->
                    if (rightAction.bButtonPressed) lastRightBDownMs = now
                }
                _state.update { current ->
                    if (current.signalPreviewMode) return@update current
                    val updatedLeft = actionData.left?.let {
                        HardwareTrackingStarter.applyControllerAction(current.controllers.left, it, isLeft = true, nowMs = now)
                    } ?: current.controllers.left
                    val updatedRight = actionData.right?.let {
                        HardwareTrackingStarter.applyControllerAction(current.controllers.right, it, isLeft = false, nowMs = now)
                    } ?: current.controllers.right
                    val activeTier = InputTierArbiter.resolveActiveTier(
                        controllerConnected = updatedLeft.connected || updatedRight.connected,
                        controllerRecentlyActive = true,
                        externalHidConnected = current.controllers.externalHidConnected,
                        directHandNearTouch = current.controllers.directHandNearTouch,
                        handTrackingActive = current.controllers.handTrackingActive,
                        eyeTrackingActive = current.controllers.eyeTrackingActive,
                    )
                    current.copy(
                        controllers = current.controllers.copy(
                            left = updatedLeft,
                            right = updatedRight,
                            activeTier = activeTier,
                        ),
                    )
                }
            },
            onBodyStateChanged = { bodyState ->
                val statusName = bodyState.status.name
                val messageName = PicoSdkMappers.extractBodyStateMessage(bodyState)
                _state.update { current ->
                    if (current.signalPreviewMode) return@update current
                    val drift = DriftDetector.assess(
                        bodyStatus = statusName,
                        bodyMessage = messageName,
                        previousPelvis = previousPelvisRotation,
                        currentPelvis = current.body.joints[BodyJointId.PELVIS]?.rotation,
                        hmdRotation = current.controllers.hmdRotation.takeIf { current.controllers.hmdActive },
                        frameAgeMs = if (current.body.lastFrameEpochMs > 0L) {
                            (System.currentTimeMillis() - current.body.lastFrameEpochMs).coerceAtLeast(0L)
                        } else {
                            0L
                        },
                        hasLiveData = current.body.joints.isNotEmpty(),
                    )
                    current.copy(
                        body = current.body.copy(
                            bodyStatus = statusName,
                            bodyMessage = messageName,
                            drift = drift,
                        ),
                    )
                }
            },
            onMotionBattery = { info ->
                _state.update { current ->
                    if (current.signalPreviewMode) return@update current
                    val pct = if (info.batteryLevel <= 1.0f) {
                        (info.batteryLevel * 100f).roundToInt().coerceIn(0, 100)
                    } else {
                        info.batteryLevel.roundToInt().coerceIn(0, 100)
                    }
                    val updated = upsertTracker(current.body.trackers, info.id) { node ->
                        node.copy(
                            batteryPercent = pct,
                            chargingState = info.chargingState.name,
                        )
                    }
                    current.copy(body = current.body.copy(trackers = updated))
                }
            },
            onMotionConnection = { info ->
                _state.update { current ->
                    if (current.signalPreviewMode) return@update current
                    val updated = upsertTracker(current.body.trackers, info.id) { node ->
                        node.copy(connected = HardwareTrackingStarter.isConnectedState(info.connectionState))
                    }
                    current.copy(body = current.body.copy(trackers = updated))
                }
            },
            onMotionKey = { keyEvent ->
                val now = System.currentTimeMillis()
                _state.update { current ->
                    val updated = upsertTracker(current.body.trackers, keyEvent.id) { node ->
                        node.copy(lastKeyEventMs = now)
                    }
                    current.copy(body = current.body.copy(trackers = updated))
                }
            },
            onMotionIds = { collection ->
                _state.update { current ->
                    if (current.signalPreviewMode) return@update current
                    var list = current.body.trackers
                    collection.ids.forEach { id ->
                        list = upsertTracker(list, id) { it.copy(connected = true) }
                    }
                    current.copy(body = current.body.copy(trackers = list))
                }
            },
        )
        handles = started

        trackingJob?.cancel()
        trackingJob = scope.launch {
            // 1. Controller 6DoF poses
            started.controllerProvider?.let { ctrl ->
                launch {
                    runCatching {
                        ctrl.dataFlow.collect { data ->
                            val now = System.currentTimeMillis()
                            val hz = computeHz(lastControllerPoseMs, now)
                            lastControllerPoseMs = now
                            _state.update { current ->
                                if (current.signalPreviewMode) return@update current
                                val nextLeft = data.left?.let { pose ->
                                    val (pos, rot) = PicoSdkMappers.mapControllerPose(pose)
                                    current.controllers.left.copy(
                                        connected = true,
                                        position = pos,
                                        rotation = rot,
                                        eulerDeg = QuaternionMath.toEulerDegrees(rot),
                                        sampleRateHz = hz,
                                        lastUpdateEpochMs = now,
                                    )
                                } ?: current.controllers.left
                                val nextRight = data.right?.let { pose ->
                                    val (pos, rot) = PicoSdkMappers.mapControllerPose(pose)
                                    current.controllers.right.copy(
                                        connected = true,
                                        position = pos,
                                        rotation = rot,
                                        eulerDeg = QuaternionMath.toEulerDegrees(rot),
                                        sampleRateHz = hz,
                                        lastUpdateEpochMs = now,
                                    )
                                } ?: current.controllers.right
                                val activeTier = InputTierArbiter.resolveActiveTier(
                                    controllerConnected = nextLeft.connected || nextRight.connected,
                                    controllerRecentlyActive = true,
                                    externalHidConnected = current.controllers.externalHidConnected,
                                    directHandNearTouch = current.controllers.directHandNearTouch,
                                    handTrackingActive = current.controllers.handTrackingActive,
                                    eyeTrackingActive = current.controllers.eyeTrackingActive,
                                )
                                current.copy(
                                    controllers = current.controllers.copy(
                                        supportState = ctrl.supportState.name,
                                        providerState = ctrl.state.name,
                                        left = nextLeft,
                                        right = nextRight,
                                        activeTier = activeTier,
                                    ),
                                )
                            }
                        }
                    }
                }
            }

            // 2. HMD pose (reference heading for Pelvis yaw-divergence magnetic drift detection)
            started.hmdProvider?.let { hmd ->
                launch {
                    runCatching {
                        hmd.dataFlow.collect { data ->
                            val rot = data.hmdPose.rotation.toQuatData()
                            _state.update { current ->
                                if (current.signalPreviewMode) return@update current
                                current.copy(
                                    controllers = current.controllers.copy(
                                        hmdActive = true,
                                        hmdRotation = rot,
                                    ),
                                )
                            }
                        }
                    }
                }
            }

            // 3. Eye tracking availability (Tier 1)
            started.eyeProvider?.let { eye ->
                launch {
                    runCatching {
                        eye.dataFlow.collect {
                            _state.update { current ->
                                if (current.signalPreviewMode) return@update current
                                val ctrlRecent = (System.currentTimeMillis() - lastControllerPoseMs) < 3000L
                                val tier = InputTierArbiter.resolveActiveTier(
                                    controllerConnected = current.controllers.left.connected || current.controllers.right.connected,
                                    controllerRecentlyActive = ctrlRecent,
                                    externalHidConnected = current.controllers.externalHidConnected,
                                    directHandNearTouch = current.controllers.directHandNearTouch,
                                    handTrackingActive = current.controllers.handTrackingActive,
                                    eyeTrackingActive = true,
                                )
                                current.copy(
                                    controllers = current.controllers.copy(
                                        eyeTrackingActive = true,
                                        activeTier = tier,
                                    ),
                                )
                            }
                        }
                    }
                }
            }

            // 4. Hand tracking availability (Tier 1/2)
            started.handProvider?.let { hand ->
                launch {
                    runCatching {
                        hand.dataFlow.collect { data ->
                            val hasHand = data.left != null || data.right != null
                            val nearPinch = data.leftPinch?.isReady == true || data.rightPinch?.isReady == true
                            _state.update { current ->
                                if (current.signalPreviewMode) return@update current
                                val ctrlRecent = (System.currentTimeMillis() - lastControllerPoseMs) < 3000L
                                val tier = InputTierArbiter.resolveActiveTier(
                                    controllerConnected = current.controllers.left.connected || current.controllers.right.connected,
                                    controllerRecentlyActive = ctrlRecent,
                                    externalHidConnected = current.controllers.externalHidConnected,
                                    directHandNearTouch = nearPinch,
                                    handTrackingActive = hasHand,
                                    eyeTrackingActive = current.controllers.eyeTrackingActive,
                                )
                                current.copy(
                                    controllers = current.controllers.copy(
                                        handTrackingActive = hasHand,
                                        directHandNearTouch = nearPinch,
                                        activeTier = tier,
                                    ),
                                )
                            }
                        }
                    }
                }
            }

            // 5. 24-Joint Body Tracking live stream
            launch {
                runCatching {
                    BodyTrackingProvider.dataFlow.collect { data ->
                        val now = System.currentTimeMillis()
                        val hz = computeHz(lastBodyPoseMs, now)
                        lastBodyPoseMs = now
                        val jointMap = LinkedHashMap<BodyJointId, JointSnapshot>(24)
                        data.bodyPose.bodyJoints.forEach { joint ->
                            joint.toSnapshot()?.let { snap -> jointMap[snap.id] = snap }
                        }
                        val pelvisRot = jointMap[BodyJointId.PELVIS]?.rotation
                        val prevPelvis = previousPelvisRotation
                        if (pelvisRot != null) {
                            previousPelvisRotation = pelvisRot
                        }
                        _state.update { current ->
                            if (current.signalPreviewMode) return@update current
                            val drift = DriftDetector.assess(
                                bodyStatus = current.body.bodyStatus,
                                bodyMessage = current.body.bodyMessage,
                                previousPelvis = prevPelvis,
                                currentPelvis = pelvisRot,
                                hmdRotation = current.controllers.hmdRotation.takeIf { current.controllers.hmdActive },
                                frameAgeMs = 0L,
                                hasLiveData = jointMap.isNotEmpty(),
                            )
                            current.copy(
                                body = current.body.copy(
                                    bodySupportState = BodyTrackingProvider.supportState.name,
                                    bodyProviderState = BodyTrackingProvider.state.name,
                                    joints = jointMap,
                                    drift = drift,
                                    sampleRateHz = hz,
                                    lastFrameEpochMs = now,
                                ),
                            )
                        }
                    }
                }
            }

            // 6. Independent 3-Point Motion Tracker poses (Waist + Left/Right Ankle)
            launch {
                runCatching {
                    MotionTrackingProvider.dataFlow.collect { data ->
                        _state.update { current ->
                            if (current.signalPreviewMode) return@update current
                            var list = current.body.trackers
                            data.poses.forEach { pose ->
                                list = upsertTracker(list, pose.id) { node ->
                                    node.copy(
                                        connected = true,
                                        position = pose.position.toVec3(),
                                        rotation = pose.rotation.toQuatData(),
                                    )
                                }
                            }
                            current.copy(
                                body = current.body.copy(
                                    motionSupportState = MotionTrackingProvider.supportState.name,
                                    motionProviderState = MotionTrackingProvider.state.name,
                                    trackers = list,
                                ),
                            )
                        }
                    }
                }
            }

            // 7. Periodic low-cost 1 Hz housekeeping (controller battery probe, Tier 4 external HID probe, provider status)
            launch {
                while (isActive) {
                    refreshProviderSnapshots()
                    delay(1_200L)
                }
            }
        }
    }

    fun stopFullSpaceFlag() {
        _state.update { it.copy(fullSpaceStageOpen = false) }
    }

    fun refreshProviderSnapshots() {
        val hid = ExternalHidProbe.probe(appContext)
        val battery = ControllerBatteryProbe.read()
        val ctrlSupport = runCatching { handles?.controllerProvider?.supportState?.name }.getOrNull() ?: "STANDBY"
        val ctrlState = runCatching { handles?.controllerProvider?.state?.name }.getOrNull() ?: "STOPPED"
        val bodySupport = runCatching { BodyTrackingProvider.supportState.name }.getOrNull() ?: "STANDBY"
        val bodyState = runCatching { BodyTrackingProvider.state.name }.getOrNull() ?: "STOPPED"
        val motionSupport = runCatching { MotionTrackingProvider.supportState.name }.getOrNull() ?: "STANDBY"
        val motionState = runCatching { MotionTrackingProvider.state.name }.getOrNull() ?: "STOPPED"

        _state.update { current ->
            if (current.signalPreviewMode) return@update current
            val ctrlRecent = (System.currentTimeMillis() - lastControllerPoseMs) < 3_500L
            val nextLeft = if (battery.leftPercent != null) {
                current.controllers.left.copy(batteryPercent = battery.leftPercent)
            } else {
                current.controllers.left
            }
            val nextRight = if (battery.rightPercent != null) {
                current.controllers.right.copy(batteryPercent = battery.rightPercent)
            } else {
                current.controllers.right
            }
            val tier = InputTierArbiter.resolveActiveTier(
                controllerConnected = nextLeft.connected || nextRight.connected,
                controllerRecentlyActive = ctrlRecent,
                externalHidConnected = hid.connected,
                directHandNearTouch = current.controllers.directHandNearTouch,
                handTrackingActive = current.controllers.handTrackingActive,
                eyeTrackingActive = current.controllers.eyeTrackingActive,
            )
            current.copy(
                controllers = current.controllers.copy(
                    supportState = ctrlSupport,
                    providerState = ctrlState,
                    left = nextLeft,
                    right = nextRight,
                    externalHidConnected = hid.connected,
                    externalHidName = hid.label,
                    activeTier = tier,
                ),
                body = current.body.copy(
                    bodySupportState = bodySupport,
                    bodyProviderState = bodyState,
                    motionSupportState = motionSupport,
                    motionProviderState = motionState,
                ),
            )
        }
    }

    fun selectTab(tab: HarnessTab) {
        _state.update { it.copy(activeTab = tab) }
    }

    fun toggleLanguage() {
        _state.update { current ->
            val next = if (current.language == AppLanguage.ZH_CN) AppLanguage.EN_US else AppLanguage.ZH_CN
            current.copy(language = next)
        }
    }

    fun setInspectorOpen(open: Boolean) {
        _state.update { it.copy(inspectorOpen = open) }
    }

    fun setHapticsMasterEnabled(enabled: Boolean) {
        if (!enabled) {
            sweepJob?.cancel()
        }
        _state.update {
            it.copy(
                haptics = it.haptics.copy(
                    masterEnabled = enabled,
                    sweepRunning = if (!enabled) false else it.haptics.sweepRunning,
                ),
            )
        }
    }

    fun selectHapticTarget(target: HapticTarget) {
        _state.update { it.copy(haptics = it.haptics.copy(spec = it.haptics.spec.copy(target = target))) }
    }

    fun adjustHapticFrequency(deltaHz: Int) {
        _state.update { current ->
            val next = current.haptics.spec.copy(frequencyHz = current.haptics.spec.frequencyHz + deltaHz).clamped()
            current.copy(haptics = current.haptics.copy(spec = next))
        }
    }

    fun setHapticFrequency(hz: Int) {
        _state.update { current ->
            val next = current.haptics.spec.copy(frequencyHz = hz).clamped()
            current.copy(haptics = current.haptics.copy(spec = next))
        }
    }

    fun adjustHapticAmplitude(delta: Float) {
        _state.update { current ->
            val next = current.haptics.spec.copy(amplitude = current.haptics.spec.amplitude + delta).clamped()
            current.copy(haptics = current.haptics.copy(spec = next))
        }
    }

    fun adjustHapticDuration(deltaMs: Int) {
        _state.update { current ->
            val next = current.haptics.spec.copy(durationMs = current.haptics.spec.durationMs + deltaMs).clamped()
            current.copy(haptics = current.haptics.copy(spec = next))
        }
    }

    fun applyHapticPreset(preset: HapticPresetId, haptic: SpatialHapticFeedback) {
        val currentTarget = _state.value.haptics.spec.target
        val spec = _state.value.haptics.spec.copy(
            frequencyHz = preset.frequencyHz,
            amplitude = preset.amplitude,
            durationMs = preset.durationMs,
            target = currentTarget,
        ).clamped()
        _state.update { it.copy(haptics = it.haptics.copy(spec = spec)) }
        fireCurrentHapticPulse(haptic)
    }

    fun fireCurrentHapticPulse(haptic: SpatialHapticFeedback) {
        val hState = _state.value.haptics
        if (!hState.masterEnabled) return
        val spec = hState.spec.clamped()
        val delivered = haptic.controllerHapticFeedback(
            amplitude = spec.amplitude,
            frequencyHz = spec.frequencyHz,
            durationMs = spec.durationMs,
            target = spec.target,
            enabled = hState.masterEnabled,
        )
        recordHapticPulse(spec.target, spec.frequencyHz, spec.amplitude, spec.durationMs, delivered)
    }

    fun runFrequencySweep(haptic: SpatialHapticFeedback) {
        val hState = _state.value.haptics
        if (!hState.masterEnabled) return
        sweepJob?.cancel()
        sweepJob = scope.launch {
            val steps = listOf(50, 90, 170, 260, 350, 500)
            _state.update { it.copy(haptics = it.haptics.copy(sweepRunning = true)) }
            try {
                for (hz in steps) {
                    if (!_state.value.haptics.masterEnabled) break
                    val currentSpec = _state.value.haptics.spec
                    val delivered = haptic.controllerHapticFeedback(
                        amplitude = currentSpec.amplitude,
                        frequencyHz = hz,
                        durationMs = 24,
                        target = currentSpec.target,
                        enabled = true,
                    )
                    _state.update {
                        it.copy(
                            haptics = it.haptics.copy(
                                sweepCurrentHz = hz,
                                spec = it.haptics.spec.copy(frequencyHz = hz),
                            ),
                        )
                    }
                    recordHapticPulse(currentSpec.target, hz, currentSpec.amplitude, 24, delivered)
                    delay(320L)
                }
            } finally {
                _state.update { it.copy(haptics = it.haptics.copy(sweepRunning = false, sweepCurrentHz = 0)) }
            }
        }
    }

    fun stopAllHaptics(haptic: SpatialHapticFeedback) {
        sweepJob?.cancel()
        haptic.stopAll(HapticTarget.BOTH)
        _state.update { it.copy(haptics = it.haptics.copy(sweepRunning = false, sweepCurrentHz = 0)) }
    }

    private fun recordHapticPulse(
        target: HapticTarget,
        frequencyHz: Int,
        amplitude: Float,
        durationMs: Int,
        delivered: Boolean,
    ) {
        val now = System.currentTimeMillis()
        pulseSeq += 1
        val record = HapticPulseRecord(
            id = pulseSeq,
            timestampLabel = formatTime(now),
            target = target,
            frequencyHz = frequencyHz,
            amplitude = amplitude,
            durationMs = durationMs,
            deliveredToHardware = delivered,
        )
        _state.update { current ->
            current.copy(
                haptics = current.haptics.copy(
                    lastPulseEpochMs = now,
                    pulseCount = current.haptics.pulseCount + 1,
                    recentPulses = (listOf(record) + current.haptics.recentPulses).take(6),
                ),
            )
        }
    }

    fun selectProjection(projection: SkeletonProjection) {
        _state.update { it.copy(body = it.body.copy(projection = projection)) }
    }

    fun rotateOrbitYaw(deltaDeg: Float) {
        _state.update { current ->
            val nextYaw = (current.body.orbitYawDeg + deltaDeg) % 360f
            current.copy(body = current.body.copy(orbitYawDeg = nextYaw))
        }
    }

    fun toggleAll24JointsTable() {
        _state.update { current ->
            current.copy(body = current.body.copy(showAll24Table = !current.body.showAll24Table))
        }
    }

    /**
     * 1-pinch trigger for PICO's 5-second Single-Glance Motion Tracker calibration
     * (`BodyTrackingStartInfo(needCalibration = true)` + `StartMotionTrackerCalibApp`).
     */
    fun triggerFiveSecondCalibration() {
        val outcome = MotionTrackerCalibrationLauncher.triggerCalibration(appContext)
        calibrationJob?.cancel()
        calibrationJob = scope.launch {
            for (sec in 5 downTo 1) {
                _state.update { current ->
                    current.copy(
                        body = current.body.copy(
                            calibrationStatus = CalibrationStatus.COUNTDOWN,
                            calibrationCountdownSec = sec,
                            calibrationChannelNote = outcome.channelSummary,
                        ),
                    )
                }
                delay(1_000L)
            }
            val finalStatus = if (outcome.sdkNeedCalibrationRequested || outcome.externalCalibAppLaunched) {
                CalibrationStatus.COMPLETED
            } else {
                CalibrationStatus.FALLBACK_GUIDED
            }
            _state.update { current ->
                current.copy(
                    previewInjectMagneticDrift = false,
                    body = current.body.copy(
                        calibrationStatus = finalStatus,
                        calibrationCountdownSec = 0,
                        calibrationChannelNote = outcome.channelSummary,
                    ),
                )
            }
        }
    }

    fun setBackGuardArmed(armed: Boolean) {
        _state.update { current ->
            current.copy(backGuard = current.backGuard.copy(guardArmed = armed))
        }
    }

    fun setVerificationModalOpen(open: Boolean) {
        _state.update { current ->
            current.copy(backGuard = current.backGuard.copy(verificationModalOpen = open))
        }
    }

    fun resetBackGuardStats() {
        _state.update { current ->
            current.copy(
                backGuard = current.backGuard.copy(
                    interceptedCount = 0,
                    leftYCount = 0,
                    rightBCount = 0,
                    systemBackCount = 0,
                    lastSource = null,
                    events = emptyList(),
                ),
            )
        }
    }

    /**
     * Called directly from [dev.spacepro.trackerharness.platform.LaunchActivity]'s Android 13+
     * `OnBackInvokedCallback` (and API 32 `onBackPressed()` fallback).
     * Returns true when intercepted cleanly without killing the app.
     */
    fun handleSystemBackInvoked(explicitSource: BackSource? = null): Boolean {
        val now = System.currentTimeMillis()
        // Dismiss global Inspector modal first if open
        if (_state.value.inspectorOpen) {
            _state.update { it.copy(inspectorOpen = false) }
            return true
        }
        val inferredSource = explicitSource ?: inferBackSource(now)
        var consumed = false
        _state.update { current ->
            val result = BackGuardMachine.onBackInvoked(
                current = current.backGuard,
                source = inferredSource,
                nowMs = now,
                timestampLabel = formatTime(now),
            )
            consumed = result.consumed
            current.copy(backGuard = result.nextState)
        }
        return consumed
    }

    private fun inferBackSource(nowMs: Long): BackSource {
        val leftAge = nowMs - lastLeftYDownMs
        val rightAge = nowMs - lastRightBDownMs
        return when {
            leftAge in 0L..450L && leftAge <= rightAge -> BackSource.LEFT_Y
            rightAge in 0L..450L -> BackSource.RIGHT_B
            else -> BackSource.SYSTEM_BACK
        }
    }

    /**
     * Opt-in Signal Preview (Dry-Run) mode — strictly OFF by default so hardware telemetry is
     * never faked. Lets developers inspect the 24-joint visualizer, analog meters, and magnetic
     * drift alert UI before hardware arrives, and toggles straight back to Live Hardware anytime.
     */
    fun setSignalPreviewMode(enabled: Boolean) {
        previewJob?.cancel()
        if (!enabled) {
            _state.update { current ->
                current.copy(
                    signalPreviewMode = false,
                    previewInjectMagneticDrift = false,
                    controllers = current.controllers.copy(
                        left = ControllerSideSnapshot(),
                        right = ControllerSideSnapshot(),
                    ),
                    body = current.body.copy(
                        joints = emptyMap(),
                        trackers = emptyList(),
                        drift = DriftDetector.assess("NONE", "NONE", null, null, null, 0L, false),
                        sampleRateHz = 0,
                    ),
                )
            }
            refreshProviderSnapshots()
            return
        }

        _state.update { it.copy(signalPreviewMode = true) }
        previewJob = scope.launch {
            var phase = 0f
            while (isActive) {
                phase += 0.09f
                val now = System.currentTimeMillis()
                val injectDrift = _state.value.previewInjectMagneticDrift
                emitDryRunPreviewFrame(phase, now, injectDrift)
                delay(50L)
            }
        }
    }

    fun togglePreviewMagneticDrift() {
        _state.update { it.copy(previewInjectMagneticDrift = !it.previewInjectMagneticDrift) }
    }

    private fun emitDryRunPreviewFrame(phase: Float, nowMs: Long, injectMagneticDrift: Boolean) {
        val trigL = ((sin(phase * 1.1f) + 1f) * 0.5f).coerceIn(0f, 1f)
        val trigR = ((cos(phase * 0.9f) + 1f) * 0.5f).coerceIn(0f, 1f)
        val gripL = ((sin(phase * 0.6f + 1.2f) + 1f) * 0.45f).coerceIn(0f, 1f)
        val gripR = ((cos(phase * 0.7f + 0.5f) + 1f) * 0.45f).coerceIn(0f, 1f)
        val stickLX = (sin(phase * 0.8f) * 0.78f).coerceIn(-1f, 1f)
        val stickLY = (cos(phase * 0.8f) * 0.78f).coerceIn(-1f, 1f)
        val stickRX = (cos(phase * 1.0f) * 0.65f).coerceIn(-1f, 1f)
        val stickRY = (sin(phase * 1.3f) * 0.65f).coerceIn(-1f, 1f)

        val leftRot = QuaternionMath.fromEulerDegrees(sin(phase) * 14f, cos(phase * 0.7f) * 18f, sin(phase * 0.5f) * 9f)
        val rightRot = QuaternionMath.fromEulerDegrees(cos(phase) * 12f, -sin(phase * 0.7f) * 20f, cos(phase * 0.5f) * 10f)

        val pelvisYaw = if (injectMagneticDrift) 68f + sin(phase * 2.5f) * 12f else sin(phase * 0.6f) * 8f
        val pelvisRot = QuaternionMath.fromEulerDegrees(sin(phase * 0.5f) * 4f, pelvisYaw, cos(phase * 0.4f) * 3f)
        val leftAnkleRot = QuaternionMath.fromEulerDegrees(sin(phase) * 16f, 4f, 0f)
        val rightAnkleRot = QuaternionMath.fromEulerDegrees(-sin(phase) * 16f, -4f, 0f)

        val stride = sin(phase) * 0.14f
        val liftL = maxOf(0f, sin(phase)) * 0.08f
        val liftR = maxOf(0f, -sin(phase)) * 0.08f
        val swayX = sin(phase * 0.5f) * 0.04f

        val joints = linkedMapOf(
            BodyJointId.PELVIS to JointSnapshot(BodyJointId.PELVIS, Vec3(swayX, 0.96f, 0f), pelvisRot),
            BodyJointId.SPINE1 to JointSnapshot(BodyJointId.SPINE1, Vec3(swayX * 0.9f, 1.08f, 0f), pelvisRot),
            BodyJointId.SPINE2 to JointSnapshot(BodyJointId.SPINE2, Vec3(swayX * 0.8f, 1.22f, 0f), QuatData()),
            BodyJointId.SPINE3 to JointSnapshot(BodyJointId.SPINE3, Vec3(swayX * 0.7f, 1.36f, 0f), QuatData()),
            BodyJointId.NECK to JointSnapshot(BodyJointId.NECK, Vec3(swayX * 0.6f, 1.48f, 0f), QuatData()),
            BodyJointId.HEAD to JointSnapshot(BodyJointId.HEAD, Vec3(swayX * 0.5f, 1.63f, 0.02f), QuatData()),
            BodyJointId.LEFT_COLLAR to JointSnapshot(BodyJointId.LEFT_COLLAR, Vec3(-0.08f + swayX, 1.42f, 0f), QuatData()),
            BodyJointId.RIGHT_COLLAR to JointSnapshot(BodyJointId.RIGHT_COLLAR, Vec3(0.08f + swayX, 1.42f, 0f), QuatData()),
            BodyJointId.LEFT_SHOULDER to JointSnapshot(BodyJointId.LEFT_SHOULDER, Vec3(-0.20f + swayX, 1.40f, 0f), QuatData()),
            BodyJointId.RIGHT_SHOULDER to JointSnapshot(BodyJointId.RIGHT_SHOULDER, Vec3(0.20f + swayX, 1.40f, 0f), QuatData()),
            BodyJointId.LEFT_ELBOW to JointSnapshot(BodyJointId.LEFT_ELBOW, Vec3(-0.28f + swayX, 1.15f, 0.08f - stride * 0.5f), leftRot),
            BodyJointId.RIGHT_ELBOW to JointSnapshot(BodyJointId.RIGHT_ELBOW, Vec3(0.28f + swayX, 1.15f, 0.08f + stride * 0.5f), rightRot),
            BodyJointId.LEFT_WRIST to JointSnapshot(BodyJointId.LEFT_WRIST, Vec3(-0.24f + swayX, 1.04f, 0.28f - stride * 0.7f), leftRot),
            BodyJointId.RIGHT_WRIST to JointSnapshot(BodyJointId.RIGHT_WRIST, Vec3(0.24f + swayX, 1.04f, 0.28f + stride * 0.7f), rightRot),
            BodyJointId.LEFT_HAND to JointSnapshot(BodyJointId.LEFT_HAND, Vec3(-0.23f + swayX, 1.03f, 0.34f - stride * 0.7f), leftRot),
            BodyJointId.RIGHT_HAND to JointSnapshot(BodyJointId.RIGHT_HAND, Vec3(0.23f + swayX, 1.03f, 0.34f + stride * 0.7f), rightRot),
            BodyJointId.LEFT_HIP to JointSnapshot(BodyJointId.LEFT_HIP, Vec3(-0.10f + swayX, 0.92f, 0f), QuatData()),
            BodyJointId.RIGHT_HIP to JointSnapshot(BodyJointId.RIGHT_HIP, Vec3(0.10f + swayX, 0.92f, 0f), QuatData()),
            BodyJointId.LEFT_KNEE to JointSnapshot(BodyJointId.LEFT_KNEE, Vec3(-0.11f, 0.50f + liftL * 0.5f, stride * 0.6f), QuatData()),
            BodyJointId.RIGHT_KNEE to JointSnapshot(BodyJointId.RIGHT_KNEE, Vec3(0.11f, 0.50f + liftR * 0.5f, -stride * 0.6f), QuatData()),
            BodyJointId.LEFT_ANKLE to JointSnapshot(BodyJointId.LEFT_ANKLE, Vec3(-0.12f, 0.10f + liftL, stride), leftAnkleRot),
            BodyJointId.RIGHT_ANKLE to JointSnapshot(BodyJointId.RIGHT_ANKLE, Vec3(0.12f, 0.10f + liftR, -stride), rightAnkleRot),
            BodyJointId.LEFT_FOOT to JointSnapshot(BodyJointId.LEFT_FOOT, Vec3(-0.12f, 0.03f + liftL, stride + 0.12f), leftAnkleRot),
            BodyJointId.RIGHT_FOOT to JointSnapshot(BodyJointId.RIGHT_FOOT, Vec3(0.12f, 0.03f + liftR, -stride + 0.12f), rightAnkleRot),
        )

        val previewTrackers = listOf(
            MotionTrackerNodeSnapshot(101L, "WAIST", true, 92, "UNCHARGED", joints[BodyJointId.PELVIS]!!.position, pelvisRot),
            MotionTrackerNodeSnapshot(102L, "L_ANKLE", true, 88, "UNCHARGED", joints[BodyJointId.LEFT_ANKLE]!!.position, leftAnkleRot),
            MotionTrackerNodeSnapshot(103L, "R_ANKLE", true, 86, "UNCHARGED", joints[BodyJointId.RIGHT_ANKLE]!!.position, rightAnkleRot),
        )

        val drift = DriftDetector.assess(
            bodyStatus = if (injectMagneticDrift) "LIMITED" else "VALID",
            bodyMessage = if (injectMagneticDrift) "NO_ERROR" else "NO_ERROR",
            previousPelvis = previousPelvisRotation,
            currentPelvis = pelvisRot,
            hmdRotation = QuatData(),
            frameAgeMs = 12L,
            hasLiveData = true,
        )
        previousPelvisRotation = pelvisRot

        _state.update { current ->
            current.copy(
                controllers = current.controllers.copy(
                    supportState = "DRY_RUN_PREVIEW",
                    providerState = "PREVIEW_20HZ",
                    hmdActive = true,
                    hmdRotation = QuatData(),
                    eyeTrackingActive = true,
                    handTrackingActive = true,
                    activeTier = dev.spacepro.trackerharness.model.InputTier.SPACE_CONTROLLER,
                    left = ControllerSideSnapshot(
                        connected = true,
                        position = Vec3(-0.23f + swayX, 1.03f, 0.34f - stride * 0.7f),
                        rotation = leftRot,
                        eulerDeg = QuaternionMath.toEulerDegrees(leftRot),
                        triggerValue = trigL,
                        triggerPressed = trigL > 0.75f,
                        triggerTouched = trigL > 0.15f,
                        gripValue = gripL,
                        gripPressed = gripL > 0.70f,
                        thumbstickX = stickLX,
                        thumbstickY = stickLY,
                        thumbstickTouched = true,
                        primaryButtonPressed = trigL > 0.88f,
                        batteryPercent = 94,
                        sampleRateHz = 90,
                        lastUpdateEpochMs = nowMs,
                    ),
                    right = ControllerSideSnapshot(
                        connected = true,
                        position = Vec3(0.23f + swayX, 1.03f, 0.34f + stride * 0.7f),
                        rotation = rightRot,
                        eulerDeg = QuaternionMath.toEulerDegrees(rightRot),
                        triggerValue = trigR,
                        triggerPressed = trigR > 0.75f,
                        triggerTouched = trigR > 0.15f,
                        gripValue = gripR,
                        gripPressed = gripR > 0.70f,
                        thumbstickX = stickRX,
                        thumbstickY = stickRY,
                        thumbstickTouched = true,
                        primaryButtonPressed = trigR > 0.88f,
                        batteryPercent = 91,
                        sampleRateHz = 90,
                        lastUpdateEpochMs = nowMs,
                    ),
                ),
                body = current.body.copy(
                    bodySupportState = "DRY_RUN_PREVIEW",
                    bodyProviderState = "PREVIEW_20HZ",
                    bodyStatus = if (injectMagneticDrift) "LIMITED" else "VALID",
                    bodyMessage = "NO_ERROR",
                    motionSupportState = "DRY_RUN_PREVIEW",
                    motionProviderState = "PREVIEW_20HZ",
                    joints = joints,
                    trackers = previewTrackers,
                    drift = drift,
                    sampleRateHz = 200,
                    lastFrameEpochMs = nowMs,
                ),
            )
        }
    }

    private fun upsertTracker(
        existing: List<MotionTrackerNodeSnapshot>,
        id: Long,
        transform: (MotionTrackerNodeSnapshot) -> MotionTrackerNodeSnapshot,
    ): List<MotionTrackerNodeSnapshot> {
        val idx = existing.indexOfFirst { it.trackerId == id }
        return if (idx >= 0) {
            existing.toMutableList().apply { this[idx] = transform(this[idx]) }
        } else {
            val base = MotionTrackerNodeSnapshot(
                trackerId = id,
                slotLabel = HardwareTrackingStarter.slotLabelForIndex(existing.size),
            )
            existing + transform(base)
        }
    }

    private fun computeHz(previousMs: Long, nowMs: Long): Int {
        if (previousMs <= 0L) return 0
        val dt = (nowMs - previousMs).coerceAtLeast(1L)
        return (1000f / dt.toFloat()).roundToInt().coerceIn(1, 240)
    }

    private fun formatTime(epochMs: Long): String = synchronized(clockFormatter) {
        clockFormatter.format(Date(epochMs))
    }

    companion object {
        @Volatile
        private var instance: HarnessController? = null

        fun getInstance(context: Context): HarnessController =
            instance ?: synchronized(this) {
                instance ?: HarnessController(context.applicationContext).also { instance = it }
            }
    }
}

package dev.spacepro.trackerharness.spatial

import android.content.Context
import android.content.Intent
import android.hardware.input.InputManager
import android.view.InputDevice
import com.pico.spatial.core.math.Quat
import com.pico.spatial.core.math.Vector3
import com.pico.spatial.tracking.body.BodyJoint
import com.pico.spatial.tracking.body.BodyTrackingProvider
import com.pico.spatial.tracking.body.BodyTrackingStartInfo
import com.pico.spatial.tracking.body.BodyTrackingState
import com.pico.spatial.tracking.controller.ControllerAction
import com.pico.spatial.tracking.controller.ControllerActionData
import com.pico.spatial.tracking.controller.ControllerPose
import com.pico.spatial.tracking.controller.ControllerTrackingProvider
import com.pico.spatial.tracking.eye.EyeTrackingProvider
import com.pico.spatial.tracking.hand.HandTrackingProvider
import com.pico.spatial.tracking.hmd.HMDTrackingProvider
import com.pico.spatial.tracking.motion.MotionTrackerBatteryInfo
import com.pico.spatial.tracking.motion.MotionTrackerConnectionInfo
import com.pico.spatial.tracking.motion.MotionTrackerConnectionState
import com.pico.spatial.tracking.motion.MotionTrackerIdCollection
import com.pico.spatial.tracking.motion.MotionTrackerKeyEvent
import com.pico.spatial.tracking.motion.MotionTrackingProvider
import com.pico.spatial.tracking.motion.MotionTrackingStartInfo
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.JointSnapshot
import dev.spacepro.trackerharness.model.MotionTrackerNodeSnapshot
import dev.spacepro.trackerharness.model.QuatData
import dev.spacepro.trackerharness.model.QuaternionMath
import dev.spacepro.trackerharness.model.Vec3

/**
 * Safely reads controller battery level from PICO OS 6 framework interfaces when running on
 * physical Space Pro hardware, returning null cleanly on emulators or before pairing.
 */
object ControllerBatteryProbe {
    data class BatteryReading(
        val leftPercent: Int? = null,
        val rightPercent: Int? = null,
    )

    fun read(): BatteryReading {
        val left = probeViaPxrController(handIndex = 0)
        val right = probeViaPxrController(handIndex = 1)
        return BatteryReading(leftPercent = left, rightPercent = right)
    }

    private fun probeViaPxrController(handIndex: Int): Int? = runCatching {
        val clazz = Class.forName("com.pico.controller.PxrControllerInterface")
        val instance = clazz.getDeclaredConstructor().newInstance()
        val candidateMethods = listOf(
            "getControllerBatteryLevel",
            "getBatteryLevel",
            "getControllerPower",
        )
        for (name in candidateMethods) {
            val intMethod = runCatching { clazz.getMethod(name, Int::class.javaPrimitiveType) }.getOrNull()
            if (intMethod != null) {
                val raw = intMethod.invoke(instance, handIndex) as? Number
                val normalized = normalizeBattery(raw?.toInt())
                if (normalized != null) return@runCatching normalized
            }
        }
        null
    }.getOrNull()

    private fun normalizeBattery(raw: Int?): Int? {
        if (raw == null || raw < 0) return null
        return when {
            raw in 1..5 -> raw * 20
            raw in 0..100 -> raw
            else -> null
        }
    }
}

/**
 * Probes Android InputManager for connected Tier 4 physical Keyboard / Mouse / Gamepad devices.
 */
object ExternalHidProbe {
    data class HidStatus(
        val connected: Boolean,
        val label: String,
    )

    fun probe(context: Context): HidStatus = runCatching {
        val manager = context.getSystemService(Context.INPUT_SERVICE) as? InputManager
            ?: return HidStatus(false, "")
        val names = mutableListOf<String>()
        for (id in manager.inputDeviceIds) {
            val dev = manager.getInputDevice(id) ?: continue
            if (dev.isVirtual) continue
            val sources = dev.sources
            val isGamepad = (sources and InputDevice.SOURCE_GAMEPAD) == InputDevice.SOURCE_GAMEPAD ||
                (sources and InputDevice.SOURCE_JOYSTICK) == InputDevice.SOURCE_JOYSTICK
            val isMouse = (sources and InputDevice.SOURCE_MOUSE) == InputDevice.SOURCE_MOUSE
            val isFullKeyboard = (sources and InputDevice.SOURCE_KEYBOARD) == InputDevice.SOURCE_KEYBOARD &&
                dev.keyboardType == InputDevice.KEYBOARD_TYPE_ALPHABETIC
            if (isGamepad || isMouse || isFullKeyboard) {
                names += dev.name
            }
        }
        if (names.isEmpty()) HidStatus(false, "")
        else HidStatus(true, names.distinct().take(2).joinToString(" · "))
    }.getOrDefault(HidStatus(false, ""))
}

/**
 * Multi-tier launcher for PICO's 5-second Single-Glance Motion Tracker calibration flow:
 * 1. Invokes PICO Spatial SDK 6.3.4 [BodyTrackingProvider.start] with `needCalibration = true`.
 * 2. Attempts native `StartMotionTrackerCalibApp` bridge when exposed by the PICO runtime.
 * 3. Resolves PICO OS 6's system Motion Tracker calibration activity via PackageManager.
 */
object MotionTrackerCalibrationLauncher {
    data class LaunchOutcome(
        val sdkNeedCalibrationRequested: Boolean,
        val externalCalibAppLaunched: Boolean,
        val channelSummary: String,
    )

    private val candidateActions = listOf(
        "pxr.intent.action.MOTION_TRACKER_CALIB",
        "com.picovr.motiontracker.ACTION_CALIBRATE",
    )

    private val candidatePackages = listOf(
        "com.picovr.motiontracker",
        "com.bytedance.pico.motiontracker",
        "com.pico.motiontracker",
        "com.picovr.bodytracking",
    )

    fun triggerCalibration(context: Context): LaunchOutcome {
        val sdkTriggered = runCatching {
            val info = BodyTrackingStartInfo.Builder().apply {
                needCalibration = true
            }.build()
            BodyTrackingProvider.stop()
            BodyTrackingProvider.start(info)
            true
        }.getOrDefault(false)

        val nativeTriggered = invokeNativeStartMotionTrackerCalibApp()
        val intentTriggered = if (!nativeTriggered) launchSystemCalibIntent(context) else false

        val channels = buildList {
            if (sdkTriggered) add("BodyTrackingStartInfo(needCalibration=true)")
            if (nativeTriggered) add("StartMotionTrackerCalibApp")
            if (intentTriggered) add("SystemMotionTrackerIntent")
        }
        val summary = if (channels.isNotEmpty()) {
            channels.joinToString(" + ")
        } else {
            "Guided 5s Single-Glance Fallback (Pair Trackers in Full Space)"
        }
        return LaunchOutcome(
            sdkNeedCalibrationRequested = sdkTriggered,
            externalCalibAppLaunched = nativeTriggered || intentTriggered,
            channelSummary = summary,
        )
    }

    private fun invokeNativeStartMotionTrackerCalibApp(): Boolean = runCatching {
        val candidateClasses = listOf(
            "com.pxr.motiontracking.MotionTracking",
            "com.pico.xr.MotionTracking",
            "com.bytedance.pico.motiontracker.MotionTrackerCalib",
        )
        for (className in candidateClasses) {
            val clazz = runCatching { Class.forName(className) }.getOrNull() ?: continue
            val method = runCatching { clazz.getMethod("StartMotionTrackerCalibApp") }.getOrNull()
                ?: runCatching { clazz.getMethod("startMotionTrackerCalibApp") }.getOrNull()
                ?: continue
            method.invoke(null)
            return@runCatching true
        }
        false
    }.getOrDefault(false)

    private fun launchSystemCalibIntent(context: Context): Boolean {
        val pm = context.packageManager
        for (action in candidateActions) {
            val intent = Intent(action).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            val resolved = runCatching { pm.resolveActivity(intent, 0) }.getOrNull()
            if (resolved != null) {
                val started = runCatching {
                    context.startActivity(intent)
                    true
                }.getOrDefault(false)
                if (started) return true
            }
        }
        for (pkg in candidatePackages) {
            val launchIntent = runCatching { pm.getLaunchIntentForPackage(pkg) }.getOrNull() ?: continue
            launchIntent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            val started = runCatching {
                context.startActivity(launchIntent)
                true
            }.getOrDefault(false)
            if (started) return true
        }
        return false
    }
}

/**
 * Conversion helpers bridging PICO Spatial SDK 6.3.4 math & tracking records into pure UI models.
 */
object PicoSdkMappers {
    fun Vector3.toVec3(): Vec3 = Vec3(x = x, y = y, z = z)

    fun Quat.toQuatData(): QuatData = QuatData(x = x, y = y, z = z, w = w)

    fun BodyJoint.Index.toBodyJointId(): BodyJointId? = when (this) {
        BodyJoint.Index.PELVIS -> BodyJointId.PELVIS
        BodyJoint.Index.LEFT_HIP -> BodyJointId.LEFT_HIP
        BodyJoint.Index.RIGHT_HIP -> BodyJointId.RIGHT_HIP
        BodyJoint.Index.SPINE1 -> BodyJointId.SPINE1
        BodyJoint.Index.LEFT_KNEE -> BodyJointId.LEFT_KNEE
        BodyJoint.Index.RIGHT_KNEE -> BodyJointId.RIGHT_KNEE
        BodyJoint.Index.SPINE2 -> BodyJointId.SPINE2
        BodyJoint.Index.LEFT_ANKLE -> BodyJointId.LEFT_ANKLE
        BodyJoint.Index.RIGHT_ANKLE -> BodyJointId.RIGHT_ANKLE
        BodyJoint.Index.SPINE3 -> BodyJointId.SPINE3
        BodyJoint.Index.LEFT_FOOT -> BodyJointId.LEFT_FOOT
        BodyJoint.Index.RIGHT_FOOT -> BodyJointId.RIGHT_FOOT
        BodyJoint.Index.NECK -> BodyJointId.NECK
        BodyJoint.Index.LEFT_COLLAR -> BodyJointId.LEFT_COLLAR
        BodyJoint.Index.RIGHT_COLLAR -> BodyJointId.RIGHT_COLLAR
        BodyJoint.Index.HEAD -> BodyJointId.HEAD
        BodyJoint.Index.LEFT_SHOULDER -> BodyJointId.LEFT_SHOULDER
        BodyJoint.Index.RIGHT_SHOULDER -> BodyJointId.RIGHT_SHOULDER
        BodyJoint.Index.LEFT_ELBOW -> BodyJointId.LEFT_ELBOW
        BodyJoint.Index.RIGHT_ELBOW -> BodyJointId.RIGHT_ELBOW
        BodyJoint.Index.LEFT_WRIST -> BodyJointId.LEFT_WRIST
        BodyJoint.Index.RIGHT_WRIST -> BodyJointId.RIGHT_WRIST
        BodyJoint.Index.LEFT_HAND -> BodyJointId.LEFT_HAND
        BodyJoint.Index.RIGHT_HAND -> BodyJointId.RIGHT_HAND
        BodyJoint.Index.UNKNOWN -> null
    }

    fun BodyJoint.toSnapshot(): JointSnapshot? {
        val mapped = index.toBodyJointId() ?: return null
        val q = rotation.toQuatData()
        return JointSnapshot(
            id = mapped,
            position = position.toVec3(),
            rotation = q,
            eulerDeg = QuaternionMath.toEulerDegrees(q),
        )
    }

    fun extractBodyStateMessage(state: BodyTrackingState): String {
        val raw = state.toString()
        val match = Regex("message=([A-Z0-9_]+)").find(raw)
        return match?.groupValues?.getOrNull(1) ?: "NONE"
    }

    fun mapControllerPose(pose: ControllerPose): Pair<Vec3, QuatData> =
        pose.position.toVec3() to pose.rotation.toQuatData()
}

/**
 * Holds active PICO Spatial SDK 6.3.4 TrackingPack providers and listeners with safe teardown.
 */
class LiveTrackingHandles(
    val controllerProvider: ControllerTrackingProvider?,
    val hmdProvider: HMDTrackingProvider?,
    val eyeProvider: EyeTrackingProvider?,
    val handProvider: HandTrackingProvider?,
    val controllerActionListener: ControllerTrackingProvider.ControllerActionListener?,
    val bodyStateListener: BodyTrackingProvider.TrackingStateListener?,
    val motionBatteryListener: MotionTrackingProvider.TrackerBatteryInfoListener?,
    val motionConnectionListener: MotionTrackingProvider.TrackerConnectionInfoListener?,
    val motionKeyListener: MotionTrackingProvider.TrackerKeyEventListener?,
    val motionRequestListener: MotionTrackingProvider.TrackerRequestCompleteListener?,
) {
    fun release() {
        controllerActionListener?.let { listener ->
            runCatching { controllerProvider?.removeControllerActionListener(listener) }
        }
        runCatching { controllerProvider?.stop() }
        runCatching { hmdProvider?.stop() }
        runCatching { eyeProvider?.stop() }
        runCatching { handProvider?.stop() }
        bodyStateListener?.let { runCatching { BodyTrackingProvider.removeTrackingStateListener(it) } }
        runCatching { BodyTrackingProvider.stop() }
        motionBatteryListener?.let { runCatching { MotionTrackingProvider.removeBatteryInfoListener(it) } }
        motionConnectionListener?.let { runCatching { MotionTrackingProvider.removeConnectionInfoListener(it) } }
        motionKeyListener?.let { runCatching { MotionTrackingProvider.removeKeyEventListener(it) } }
        motionRequestListener?.let { runCatching { MotionTrackingProvider.removeRequestCompleteListener(it) } }
        runCatching { MotionTrackingProvider.stop() }
    }
}

/**
 * Starts all PICO Spatial SDK 6.3.4 hardware providers cleanly inside Full Space or Shared Space,
 * routing every pose, button, battery, and tracker event through caller callbacks.
 */
object HardwareTrackingStarter {
    fun startAll(
        onControllerAction: (ControllerActionData) -> Unit,
        onBodyStateChanged: (BodyTrackingState) -> Unit,
        onMotionBattery: (MotionTrackerBatteryInfo) -> Unit,
        onMotionConnection: (MotionTrackerConnectionInfo) -> Unit,
        onMotionKey: (MotionTrackerKeyEvent) -> Unit,
        onMotionIds: (MotionTrackerIdCollection) -> Unit,
    ): LiveTrackingHandles {
        val controllerProvider = runCatching { ControllerTrackingProvider().also { it.start() } }.getOrNull()
        val hmdProvider = runCatching { HMDTrackingProvider().also { it.start() } }.getOrNull()
        val eyeProvider = runCatching { EyeTrackingProvider().also { it.start() } }.getOrNull()
        val handProvider = runCatching { HandTrackingProvider().also { it.start() } }.getOrNull()

        val actionListener = ControllerTrackingProvider.ControllerActionListener { actionData ->
            onControllerAction(actionData)
        }
        runCatching { controllerProvider?.addControllerActionListener(actionListener) }

        val bodyStateListener = BodyTrackingProvider.TrackingStateListener { state ->
            onBodyStateChanged(state)
        }
        runCatching {
            BodyTrackingProvider.addTrackingStateListener(bodyStateListener)
            BodyTrackingProvider.start()
        }

        val batteryListener = MotionTrackingProvider.TrackerBatteryInfoListener { info ->
            onMotionBattery(info)
        }
        val connListener = MotionTrackingProvider.TrackerConnectionInfoListener { info ->
            onMotionConnection(info)
        }
        val keyListener = MotionTrackingProvider.TrackerKeyEventListener { ev ->
            onMotionKey(ev)
        }
        val reqListener = MotionTrackingProvider.TrackerRequestCompleteListener { ids ->
            onMotionIds(ids)
        }
        runCatching {
            MotionTrackingProvider.addBatteryInfoListener(batteryListener)
            MotionTrackingProvider.addConnectionInfoListener(connListener)
            MotionTrackingProvider.addKeyEventListener(keyListener)
            MotionTrackingProvider.addRequestCompleteListener(reqListener)
            val startInfo = MotionTrackingStartInfo.Builder().apply {
                requestDeviceCount = 3
            }.build()
            MotionTrackingProvider.start(startInfo)
        }

        return LiveTrackingHandles(
            controllerProvider = controllerProvider,
            hmdProvider = hmdProvider,
            eyeProvider = eyeProvider,
            handProvider = handProvider,
            controllerActionListener = actionListener,
            bodyStateListener = bodyStateListener,
            motionBatteryListener = batteryListener,
            motionConnectionListener = connListener,
            motionKeyListener = keyListener,
            motionRequestListener = reqListener,
        )
    }

    fun slotLabelForIndex(index: Int): String = when (index) {
        0 -> "WAIST"
        1 -> "L_ANKLE"
        2 -> "R_ANKLE"
        else -> "TRACKER_${index + 1}"
    }

    fun isConnectedState(state: MotionTrackerConnectionState): Boolean =
        state == MotionTrackerConnectionState.CONNECTED

    fun applyControllerAction(
        previous: dev.spacepro.trackerharness.model.ControllerSideSnapshot,
        action: ControllerAction,
        isLeft: Boolean,
        nowMs: Long,
    ): dev.spacepro.trackerharness.model.ControllerSideSnapshot =
        previous.copy(
            connected = true,
            triggerValue = action.triggerValue,
            triggerPressed = action.triggerPressed,
            triggerTouched = action.triggerTouched,
            gripValue = action.gripValue,
            gripPressed = action.gripPressed,
            thumbstickX = action.thumbstickValue.x,
            thumbstickY = action.thumbstickValue.y,
            thumbstickPressed = action.thumbstickPressed,
            thumbstickTouched = action.thumbstickTouched,
            primaryButtonPressed = if (isLeft) action.xButtonPressed else action.aButtonPressed,
            primaryButtonTouched = if (isLeft) action.xButtonTouched else action.aButtonTouched,
            secondaryButtonPressed = if (isLeft) action.yButtonPressed else action.bButtonPressed,
            secondaryButtonTouched = if (isLeft) action.yButtonTouched else action.bButtonTouched,
            lastUpdateEpochMs = nowMs,
        )
}

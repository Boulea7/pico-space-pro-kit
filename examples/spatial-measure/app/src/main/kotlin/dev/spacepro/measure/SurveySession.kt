package dev.spacepro.measure

import android.os.SystemClock
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import com.pico.spatial.core.lifecycle.Cancellable
import com.pico.spatial.core.math.Matrix4
import com.pico.spatial.core.math.Vector3
import com.pico.spatial.core.math.Vector4
import com.pico.spatial.sense.base.AnchorUpdate
import com.pico.spatial.sense.base.TrackingState
import com.pico.spatial.sense.plane.PlaneAnchor
import com.pico.spatial.sense.plane.PlaneTrackingManager
import com.pico.spatial.tracking.DataProvider
import com.pico.spatial.tracking.hmd.HMDTrackingData
import com.pico.spatial.tracking.hmd.HMDTrackingProvider
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

enum class SurveyStatus { STARTING, SCANNING, HEAD_UNAVAILABLE, OUTSIDE_SURFACE, AIMING, INTERRUPTED, DENIED, UNSUPPORTED }

private data class RoomPlane(val transform: Matrix4, val faces: List<PlanePatch>)
private data class TimedPose(val data: HMDTrackingData, val observedAt: Long)

internal class SurveySession {
    var reading by mutableStateOf(Reading())
        private set
    var aim by mutableStateOf<SurfaceHit?>(null)
        private set
    var status by mutableStateOf(SurveyStatus.STARTING)
        private set

    @Volatile private var pose: TimedPose? = null
    private var aimObservedAt = 0L
    private val room = mutableMapOf<String, RoomPlane>()
    private var faces: List<PlanePatch> = emptyList()

    fun clear() { reading = Reading() }

    fun beginRepeat() { reading = reading.beginRepeat() }

    fun undoStart() { reading = reading.undoStart() }

    fun freshAim(): SurfaceHit? =
        aim?.takeIf { status == SurveyStatus.AIMING && SystemClock.elapsedRealtime() - aimObservedAt in 0L..300L }

    fun place(): Boolean {
        val next = reading.place(freshAim())
        if (next == reading) return false
        reading = next
        return true
    }

    suspend fun run() {
        status = SurveyStatus.STARTING
        try {
            runProviders()
        } catch (e: CancellationException) {
            throw e
        } catch (_: SecurityException) {
            status = SurveyStatus.DENIED
        } catch (_: RuntimeException) {
            status = SurveyStatus.UNSUPPORTED
        } catch (_: LinkageError) {
            status = SurveyStatus.UNSUPPORTED
        } finally {
            pose = null
            resetRoom()
        }
    }

    private suspend fun runProviders() = coroutineScope {
        val head = HMDTrackingProvider()
        val listener = DataProvider.DataListener<HMDTrackingData> { data ->
            pose = TimedPose(data, SystemClock.elapsedRealtime())
        }
        var updates: Cancellable? = null
        var planeStarted = false
        var headStarted = false
        var headListening = false
        var snapshot: Job? = null
        var changedDuringSnapshot: MutableSet<String>? = null
        var wasRunning = false
        var acceptingEvents = true
        fun loadRoom() {
            val changed = mutableSetOf<String>()
            changedDuringSnapshot = changed
            snapshot = launch {
                try {
                    val anchors = withTimeoutOrNull(3500) { PlaneTrackingManager.loadAllAnchors() }
                    // A late snapshot must not resurrect an anchor removed while it was loading.
                    anchors?.forEach { if (it.anchorUUID.toString() !in changed) put(it) }
                } catch (e: CancellationException) {
                    throw e
                } catch (e: SecurityException) {
                    throw e
                } catch (_: RuntimeException) {
                    // Incremental anchor events still work when the optional initial snapshot fails.
                } finally {
                    if (changedDuringSnapshot === changed) changedDuringSnapshot = null
                }
            }
        }
        try {
            updates = PlaneTrackingManager.subscribeAnchorUpdate { event ->
                launch {
                    if (!acceptingEvents) return@launch
                    val id = event.anchor.anchorUUID.toString()
                    changedDuringSnapshot?.add(id)
                    when (event.event) {
                        AnchorUpdate.Event.REMOVED -> forget(id)
                        AnchorUpdate.Event.ADDED, AnchorUpdate.Event.UPDATED, AnchorUpdate.Event.LOADED -> put(event.anchor)
                        else -> Unit
                    }
                }
            }
            PlaneTrackingManager.start()
            planeStarted = true
            head.addListener(listener)
            headListening = true
            head.start()
            headStarted = true
            while (isActive) {
                val state = PlaneTrackingManager.state
                val running = state == TrackingState.RUNNING
                if (running && !wasRunning) {
                    acceptingEvents = true
                    loadRoom()
                } else if (!running && wasRunning) {
                    acceptingEvents = false
                    snapshot?.cancel()
                    changedDuringSnapshot = null
                    resetRoom()
                }
                wasRunning = running
                val headState = head.state
                if (headState != DataProvider.State.STARTED) {
                    when (head.supportState) {
                        DataProvider.SupportState.WITHOUT_PERMISSION -> throw SecurityException()
                        DataProvider.SupportState.DEVICE_NOT_SUPPORTED -> throw UnsupportedOperationException()
                        else -> Unit
                    }
                }
                updateAim(state, headState)
                delay(50)
            }
        } finally {
            updates?.let { runCatching { it.cancel() } }
            if (headListening) runCatching { head.removeListener(listener) }
            if (headStarted) runCatching { head.stop() }
            if (planeStarted) runCatching { PlaneTrackingManager.stop() }
        }
    }

    private fun resetRoom() {
        aim = null
        aimObservedAt = 0L
        room.clear()
        faces = emptyList()
        reading = Reading()
    }

    private fun put(anchor: PlaneAnchor) {
        val id = anchor.anchorUUID.toString()
        val matrix = anchor.transform.toMatrix4()
        val positions = anchor.vertices.map { matrix.applyPoint(V3(it.x, it.y, it.z)) }
        val indices = anchor.indices
        // Plane vertices are a triangle mesh; author order does not define an outline.
        val triangles = buildList {
            for (i in 0 until indices.size - 2 step 3) {
                val a = positions.getOrNull(indices[i]) ?: continue
                val b = positions.getOrNull(indices[i + 1]) ?: continue
                val c = positions.getOrNull(indices[i + 2]) ?: continue
                add(PlanePatch(id, listOf(a, b, c)))
            }
        }
        if (triangles.isEmpty()) { forget(id); return }
        val old = room.put(id, RoomPlane(matrix, triangles))
        if (old != null && old.transform != matrix) {
            reading = reading.reviseAnchor(id) { point ->
                old.transform.inverse().applyPoint(point)?.let(matrix::applyPoint)
            }
        }
        faces = room.values.flatMap { it.faces }
    }

    private fun forget(id: String) {
        room.remove(id)
        reading = reading.anchorRemoved(id)
        faces = room.values.flatMap { it.faces }
        if (aim?.id == id) aim = null
    }

    private fun updateAim(planes: TrackingState, head: DataProvider.State) {
        val now = SystemClock.elapsedRealtime()
        val current = pose
        aim = null
        status = when {
            planes == TrackingState.PAUSED || planes == TrackingState.STOPPED || planes == TrackingState.INVALID -> {
                // Coordinates across a tracking interruption cannot be compared safely.
                reading = Reading()
                SurveyStatus.INTERRUPTED
            }
            current == null || now - current.observedAt > 300 || head != DataProvider.State.STARTED -> {
                // A brief frame gap blocks marking. A lost pose invalidates the coordinate frame.
                if (head != DataProvider.State.STARTED || current == null || now - current.observedAt > 1500) {
                    reading = Reading()
                }
                SurveyStatus.HEAD_UNAVAILABLE
            }
            faces.isEmpty() || planes != TrackingState.RUNNING -> SurveyStatus.SCANNING
            else -> {
                val pose = current.data.hmdPose
                val origin = pose.position
                val forward = pose.rotation.rotateVector(Vector3(0f, 0f, -1f))
                val hit = nearestSurfaceHit(V3(origin.x, origin.y, origin.z), V3(forward.x, forward.y, forward.z), faces, 12f)
                aim = hit
                aimObservedAt = current.observedAt
                if (hit == null) SurveyStatus.OUTSIDE_SURFACE else SurveyStatus.AIMING
            }
        }
    }
}

private fun Matrix4.applyPoint(point: V3): V3? {
    val v = this * Vector4(point.x, point.y, point.z, 1f)
    if (!v.w.isFinite() || kotlin.math.abs(v.w) < 0.000001f) return null
    return V3(v.x / v.w, v.y / v.w, v.z / v.w).takeIf { it.isUsable() }
}

package dev.spacepro.measure

import android.app.Application
import android.content.Context
import android.os.Bundle
import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.AndroidJUnitRunner
import com.pico.spatial.core.math.Quat
import com.pico.spatial.core.math.Vector3
import com.pico.spatial.sense.base.TrackingState
import com.pico.spatial.tracking.DataProvider
import com.pico.spatial.tracking.hmd.HMDPose
import com.pico.spatial.tracking.hmd.HMDTrackingData
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import kotlin.math.roundToInt

/** Load the real APK code and resources without registering its spatial application or opening UI. */
class QuietTestRunner : AndroidJUnitRunner() {
    override fun newApplication(cl: ClassLoader, className: String, context: Context): Application =
        super.newApplication(cl, Application::class.java.name, context)
}

@RunWith(AndroidJUnit4::class)
class PointRulerDeviceTest {
    @Before
    fun verifyTargetWithoutSpatialApplication() {
        val target = InstrumentationRegistry.getInstrumentation().targetContext
        assertEquals("dev.spacepro.measure", target.packageName)
        assertEquals(Application::class.java, target.applicationContext.javaClass)
    }

    /** The runner uses only a synthetic metre-scale plane. It never starts tracking or an Activity. */
    @Test
    fun verifiesRuntimeBindingsAndMetresWithoutStartingTracking() {
        val target = InstrumentationRegistry.getInstrumentation().targetContext
        val loader = target.classLoader
        val manager = Class.forName("com.pico.spatial.sense.plane.PlaneTrackingManager", false, loader)
        val head = Class.forName("com.pico.spatial.tracking.hmd.HMDTrackingProvider", false, loader)
        assertTrue(manager.methods.map { it.name }.containsAll(listOf("loadAllAnchors", "subscribeAnchorUpdate", "start", "stop")))
        assertTrue(head.methods.map { it.name }.containsAll(listOf("addListener", "removeListener", "start", "stop")))

        val origin = V3(0f, 0f, 0f)
        val patch = PlanePatch("synthetic-plane", listOf(
            V3(-1f, -1f, -1f), V3(1f, -1f, -1f),
            V3(1f, 1f, -1f), V3(-1f, 1f, -1f),
        ))
        fun hit(x: Float, y: Float) = nearestSurfaceHit(origin, V3(x, y, -1f), listOf(patch))
        val first = hit(0f, 0f)
        val second = hit(.3f, .4f)
        assertNotNull(first)
        assertNotNull(second)
        assertEquals(1f, first!!.distanceM, .0001f)
        assertNull(hit(2f, 0f))
        val started = Reading().place(first)
        assertEquals(started, started.place(null))
        val pair = started.place(second)
        assertEquals(.5f, pair.meters!!, .0001f)
        assertEquals(Reading(), pair.anchorRemoved(patch.id))
        val moved = started.reviseAnchor(patch.id) { V3(it.x + .1f, it.y, it.z) }
        assertEquals(.1f, moved.first!!.point.x, .0001f)
        assertNull(moved.meters)
        report("sdk=plane_and_head_bindings mode=synthetic")
    }

    @Test
    fun measuresAndRepeatsFromTwoIndependentPairs() {
        val source = SyntheticSurvey()
        val session = source.session
        source.aimAt(0f, 0f)
        assertEquals(1f, session.reading.previewMeters(session.freshAim())!!, .0001f)
        assertTrue(session.place())
        source.aimAt(.3f, .4f)
        assertEquals(.50f, session.reading.previewMeters(session.freshAim())!!, .0001f)
        assertTrue(session.place())
        val first = session.reading.meters!!
        assertEquals(.50f, first, .0001f)

        session.beginRepeat()
        assertNull(session.reading.first)
        assertNull(session.reading.second)
        assertEquals(first, session.reading.referenceMeters!!, 0f)
        source.aimAt(-.75f, -.5f)
        assertTrue(session.place())
        assertNull(session.reading.differenceMeters)
        source.aimAt(-.27f, -.5f)
        assertTrue(session.place())
        val repeat = session.reading.meters!!
        val difference = session.reading.differenceMeters!!
        assertEquals(.48f, repeat, .0001f)
        assertEquals(.02f, difference, .0001f)
        session.clear()
        assertEquals(Reading(), session.reading)
        report("first_cm=${(first * 100).roundToInt()} repeat_cm=${(repeat * 100).roundToInt()} difference_cm=${(difference * 100).roundToInt()} mode=synthetic")
    }

    @Test
    fun undoesFirstMarkAndRejectsInvalidTracking() {
        val source = SyntheticSurvey()
        val session = source.session
        source.aimAt(0f, 0f)
        assertTrue(session.place())
        session.undoStart()
        assertEquals(Reading(), session.reading)

        source.aimAt(.1f, .2f)
        assertTrue(session.place())
        val partial = session.reading
        source.aimAt(2f, 0f)
        assertEquals(SurveyStatus.OUTSIDE_SURFACE, session.status)
        assertFalse(session.place())
        assertEquals(partial, session.reading)

        source.aimAt(.3f, .4f, ageMs = 600L)
        assertEquals(SurveyStatus.HEAD_UNAVAILABLE, session.status)
        assertNull(session.freshAim())
        assertFalse(session.place())
        assertEquals(partial, session.reading)

        source.aimAt(.3f, .4f, state = TrackingState.PAUSED)
        assertEquals(SurveyStatus.INTERRUPTED, session.status)
        assertFalse(session.place())
        assertEquals(Reading(), session.reading)
        report("undo=cleared miss=rejected stale=rejected interruption=cleared mode=synthetic")
    }

}

@RunWith(AndroidJUnit4::class)
class CloseMarksDeviceTest {
    @Test
    fun keepsTheStartUntilTheEndIsFarEnoughAway() {
        val target = InstrumentationRegistry.getInstrumentation().targetContext
        assertEquals(Application::class.java, target.applicationContext.javaClass)
        val source = SyntheticSurvey()
        val session = source.session
        source.aimAt(0f, 0f)
        assertTrue(session.place())
        val partial = session.reading
        for (offset in listOf(0f, .002f, .00999f)) {
            source.aimAt(offset, 0f)
            assertEquals(SurveyStatus.AIMING, session.status)
            assertFalse(session.place())
            assertEquals(partial, session.reading)
        }
        source.aimAt(.5f, 0f)
        assertTrue(session.place())
        val recovered = session.reading.meters!!
        assertEquals(.5f, recovered, .00001f)

        session.beginRepeat()
        source.aimAt(0f, 0f)
        assertTrue(session.place())
        source.aimAt(.002f, 0f)
        assertFalse(session.place())
        assertNull(session.reading.differenceMeters)
        assertEquals(recovered, session.reading.referenceMeters!!, 0f)
        source.aimAt(.01f, 0f)
        assertTrue(session.place())
        val boundary = session.reading.meters!!
        assertEquals(.01f, boundary, .00001f)
        assertEquals(.49f, session.reading.differenceMeters!!, .00001f)
        report("near_marks=retained recovered_cm=${(recovered * 100).roundToInt()} boundary_cm=${(boundary * 100).roundToInt()} mode=synthetic")
    }
}

private fun report(result: String) {
    InstrumentationRegistry.getInstrumentation().sendStatus(2, Bundle().apply { putString("point_ruler", result) })
}

/** Feed a plane and timestamped SDK pose into the production solver without starting providers. */
private class SyntheticSurvey {
    val session = SurveySession()
    private val type = SurveySession::class.java
    private val poseField = type.getDeclaredField("pose").apply { isAccessible = true }
    private val timedPose = poseField.type.getDeclaredConstructor(HMDTrackingData::class.java, Long::class.javaPrimitiveType)
        .apply { isAccessible = true }
    private val updateAim = type.getDeclaredMethod("updateAim", TrackingState::class.java, DataProvider.State::class.java)
        .apply { isAccessible = true }

    init {
        val plane = PlanePatch("test-wall", listOf(
            V3(-1f, -1f, -1f), V3(1f, -1f, -1f), V3(1f, 1f, -1f), V3(-1f, 1f, -1f),
        ))
        type.getDeclaredField("faces").apply { isAccessible = true }.set(session, listOf(plane))
    }

    fun aimAt(x: Float, y: Float, ageMs: Long = 0L, state: TrackingState = TrackingState.RUNNING) {
        val pose = HMDPose(Vector3(x, y, 0f), Quat.identity())
        val observedAt = SystemClock.elapsedRealtime() - ageMs
        val data = HMDTrackingData(pose, 0L)
        poseField.set(session, timedPose.newInstance(data, observedAt))
        updateAim.invoke(session, state, DataProvider.State.STARTED)
    }
}

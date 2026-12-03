package dev.spacepro.measure

import android.app.Application
import android.content.Context
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.AndroidJUnitRunner
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Load the real APK code and resources without registering its spatial application or opening UI. */
class QuietTestRunner : AndroidJUnitRunner() {
    override fun newApplication(cl: ClassLoader, className: String, context: Context): Application =
        super.newApplication(cl, Application::class.java.name, context)
}

@RunWith(AndroidJUnit4::class)
class PointRulerDeviceTest {
    /** The runner uses only a synthetic metre-scale plane. It never starts tracking or an Activity. */
    @Test
    fun verifiesRuntimeBindingsAndMetresWithoutStartingTracking() {
        val target = InstrumentationRegistry.getInstrumentation().targetContext
        assertEquals(Application::class.java, target.applicationContext.javaClass)
        val loader = target.classLoader
        val manager = Class.forName("com.pico.spatial.sense.plane.PlaneTrackingManager", false, loader)
        val head = Class.forName("com.pico.spatial.tracking.hmd.HMDTrackingProvider", false, loader)
        assertTrue(manager.methods.any { it.name == "loadAllAnchors" })
        assertTrue(head.methods.any { it.name == "start" })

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
    }
}

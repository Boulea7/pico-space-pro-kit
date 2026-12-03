package dev.spacepro.measure

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class TimedMarkTest {
    private val start = SurfaceHit("paper", V3(0f, 0f, -1f), 1f)
    private val end = SurfaceHit("wall", V3(0.3f, 0.4f, -1f), 1.2f)

    @Test
    fun pendingEndCannotBecomeAStartAfterItsAnchorDisappears() {
        val reading = Reading().place(start)
        val timer = TimedMark(reading.first?.id)
        val removed = reading.anchorRemoved("paper")
        assertFalse(timer.matches(removed))
        assertFalse(timer.matches(removed.place(end)))
    }

    @Test
    fun refinementKeepsTheIntentButAnotherMarkCompletesIt() {
        val reading = Reading().place(start)
        val timer = TimedMark(reading.first?.id)
        val refined = reading.reviseAnchor("paper") { V3(0.01f, 0f, -1f) }
        assertTrue(timer.matches(refined))
        assertFalse(timer.matches(refined.place(end)))
        assertFalse(TimedMark(null).matches(reading))
        assertTrue(TimedMark(null).matches(Reading()))
    }
}

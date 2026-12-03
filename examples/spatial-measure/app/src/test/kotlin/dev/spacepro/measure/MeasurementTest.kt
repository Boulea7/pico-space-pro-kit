package dev.spacepro.measure

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class MeasurementTest {
    private val start = SurfaceHit("floor", V3(0f, 0f, -1f), 1f)
    private val end = SurfaceHit("wall", V3(0.3f, 0.4f, -1f), 1.2f)

    @Test
    fun missesDoNotAdvanceEitherEndpoint() {
        assertEquals(Reading(), Reading().place(null))
        val partial = Reading().place(start)
        assertEquals(partial, partial.place(null))
        assertEquals(partial, partial.place(end.copy(distanceM = Float.NaN)))
        assertEquals(partial, partial.place(end.copy(point = V3(Float.POSITIVE_INFINITY, 0f, 0f))))
        assertEquals(partial, partial.place(end.copy(id = "")))
    }

    @Test
    fun distanceUsesWorldEndpointsAndFreezesAfterTheSecondMark() {
        val complete = Reading().place(start).place(end)
        assertEquals(0.5f, complete.meters!!, 0.00001f)
        assertEquals(complete, complete.place(start))
        assertEquals(complete, complete.reviseAnchor(start.id) { V3(2f, 2f, 2f) })
    }

    @Test
    fun aRefinedAnchorMovesOnlyAnUnfinishedMarkOnThatAnchor() {
        val partial = Reading().place(start)
        val shift = V3(0.1f, 0f, -1f)
        assertEquals(partial, partial.reviseAnchor("other") { shift })
        assertEquals(shift, partial.reviseAnchor(start.id) { shift }.first!!.point)
        assertNull(partial.reviseAnchor(start.id) { null }.first)
        assertNull(partial.reviseAnchor(start.id) { V3(Float.NaN, 0f, 0f) }.first)
    }

    @Test
    fun removingEitherSupportingSurfaceInvalidatesACompleteMeasurement() {
        val complete = Reading().place(start).place(end)
        assertEquals(complete, complete.anchorRemoved("unrelated"))
        assertEquals(Reading(), complete.anchorRemoved(start.id))
        assertEquals(Reading(), complete.anchorRemoved(end.id))
        assertEquals(Reading(), Reading().place(start).anchorRemoved(start.id))
    }
}

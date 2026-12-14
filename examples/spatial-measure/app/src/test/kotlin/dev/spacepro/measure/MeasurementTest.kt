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
    fun nearEndMarksKeepTheStartUntilTheDisplayedResolutionIsReached() {
        val partial = Reading(referenceMeters = .5f).place(start)
        for (span in listOf(0f, .002f, .00999f)) {
            val close = start.copy(id = "different-plane", point = V3(span, 0f, -1f))
            assertEquals(span, partial.previewMeters(close)!!, .000001f)
            assertEquals(partial, partial.place(close))
            assertNull(partial.place(close).differenceMeters)
        }
        val boundary = partial.place(start.copy(point = V3(.01f, 0f, -1f)))
        assertEquals(.01f, boundary.meters!!, .000001f)
        assertEquals(.49f, boundary.differenceMeters!!, .000001f)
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

    @Test
    fun previewUsesHeadToPlaneBeforeMarkingAndStartToCursorAfterMarking() {
        assertEquals(1.2f, Reading().previewMeters(end)!!, 0f)
        assertEquals(.5f, Reading().place(start).previewMeters(end)!!, .000001f)
        assertNull(Reading().place(start).previewMeters(null))
        assertNull(Reading().previewMeters(end.copy(distanceM = -1f)))
        assertNull(Reading().place(start).place(end).previewMeters(start))
    }

    @Test
    fun repeatRequiresTwoIndependentMarksAndKeepsTheFirstReference() {
        val first = Reading().place(start).place(end)
        val repeat = first.beginRepeat()
        assertNull(repeat.first)
        assertNull(repeat.second)
        assertNull(repeat.meters)
        assertEquals(.5f, repeat.referenceMeters!!, .000001f)

        val a = SurfaceHit("new-plane", V3(4f, 2f, -3f), 2f)
        val b = a.copy(point = V3(4f, 2f, -3.48f))
        val revised = repeat.place(a).place(b)
        assertEquals(.48f, revised.meters!!, .000001f)
        assertEquals(.02f, revised.differenceMeters!!, .000001f)
        assertEquals(.5f, revised.beginRepeat().referenceMeters!!, .000001f)
    }

    @Test
    fun undoAndRemovedPlaneNeverReuseOldEndpoints() {
        val partial = Reading().place(start)
        assertEquals(partial, partial.beginRepeat())
        assertEquals(Reading(), partial.undoStart())
        val finished = partial.place(end)
        assertEquals(finished, finished.undoStart())
        val checking = finished.beginRepeat().place(start)
        assertEquals(finished.beginRepeat(), checking.anchorRemoved(start.id))
        assertEquals(finished.beginRepeat(), checking.undoStart())
        assertNull(checking.undoStart().place(end).differenceMeters)
    }

    @Test
    fun repeatedMeasurementAlsoReportsALargerSpanAndAnExactMatch() {
        val reference = Reading().place(start).place(end).beginRepeat()
        assertEquals(0f, reference.place(end).place(start).differenceMeters!!, 0f)
        val farther = end.copy(point = V3(0f, 0f, -1.55f))
        assertEquals(.05f, reference.place(start).place(farther).differenceMeters!!, .000001f)
        val overflow = end.copy(point = V3(Float.MAX_VALUE, Float.MAX_VALUE, Float.MAX_VALUE))
        assertEquals(Reading().place(start), Reading().place(start).place(overflow))
    }
}

package dev.spacepro.measure

import kotlin.math.cos
import kotlin.math.sin
import kotlin.math.sqrt
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class GeometryTest {
    private val zero = V3(0f, 0f, 0f)
    private val forward = V3(0f, 0f, 1f)

    private fun square(z: Float, id: String = "surface"): PlanePatch = PlanePatch(
        id,
        listOf(V3(0f, 0f, z), V3(2f, 0f, z), V3(2f, 2f, z), V3(0f, 2f, z)),
    )

    @Test fun scaledDirectionHasTheSameMetricRange() {
        val plane = square(2.5f)
        val origin = V3(.5f, 1f, 0f)
        val hit = nearestSurfaceHit(origin, V3(0f, 0f, 7f), listOf(plane))!!
        assertEquals("surface", hit.id)
        assertEquals(V3(.5f, 1f, 2.5f), hit.point)
        assertEquals(2.5f, hit.distanceM, 0f)
        assertEquals(hit, nearestSurfaceHit(origin, V3(0f, 0f, Float.MIN_VALUE), listOf(plane)))
    }

    @Test fun nearestSurfaceWinsInEitherPlaneOrderAndRespectsMetricLimit() {
        val wall = square(1.5f, "wall")
        val near = square(1f, "table")
        for (planes in listOf(listOf(wall, near), listOf(near, wall))) {
            val hit = nearestSurfaceHit(zero, V3(.5f, .5f, 1f), planes)!!
            assertEquals("table", hit.id)
            assertEquals(sqrt(1.5f), hit.distanceM, 1e-6f)
            assertEquals(V3(.5f, .5f, 1f), hit.point)
            assertNull(nearestSurfaceHit(zero, V3(.5f, .5f, 1f), planes, 1.2f))
        }
        assertEquals("table", nearestSurfaceHit(zero, forward, listOf(near), 1f)?.id)
        assertNull(nearestSurfaceHit(zero, forward, listOf(near), Math.nextDown(1f)))
    }

    @Test fun coincidentPlanesUseTheFirstStableId() {
        assertEquals("first", nearestSurfaceHit(zero, forward, listOf(square(1f, "first"), square(1f, "second")))?.id)
    }

    @Test fun frontAndBackAndReversedAnchorWindingProduceTheSamePoint() {
        val wall = PlanePatch("tilted", listOf(
            V3(0f, 0f, 2f), V3(1f, 0f, 3f), V3(1f, 1f, 3f), V3(0f, 1f, 2f),
        ))
        val expected = V3(.5f, .25f, 2.5f)
        for (face in listOf(wall, wall.copy(vertices = wall.vertices.reversed()))) {
            assertEquals(expected, nearestSurfaceHit(V3(.5f, .25f, 0f), forward, listOf(face))?.point)
            assertEquals(expected, nearestSurfaceHit(V3(.5f, .25f, 4f), V3(0f, 0f, -1f), listOf(face))?.point)
        }
    }

    @Test fun allThreeDominantNormalDirectionsWork() {
        val planes = listOf(
            square(3f),
            PlanePatch("side wall", listOf(V3(3f, 0f, 0f), V3(3f, 0f, 2f), V3(3f, 2f, 2f), V3(3f, 2f, 0f))),
            PlanePatch("ceiling", listOf(V3(0f, 3f, 0f), V3(2f, 3f, 0f), V3(2f, 3f, 2f), V3(0f, 3f, 2f))),
        )
        assertEquals(V3(1f, 1f, 3f), nearestSurfaceHit(V3(1f, 1f, 1f), forward, planes)?.point)
        assertEquals(V3(3f, 1f, 1f), nearestSurfaceHit(V3(1f, 1f, 1f), V3(5f, 0f, 0f), planes)?.point)
        assertEquals(V3(1f, 3f, 1f), nearestSurfaceHit(V3(1f, 1f, 1f), V3(0f, 20f, 0f), planes)?.point)
    }

    @Test fun concaveNotchExcludesTheMissingAreaButIncludesItsEdges() {
        val floor = PlanePatch("L", listOf(
            V3(0f, 0f, 1f), V3(2f, 0f, 1f), V3(2f, 1f, 1f), V3(1f, 1f, 1f),
            V3(1f, 2f, 1f), V3(0f, 2f, 1f),
        ))
        for (plane in listOf(floor, floor.copy(vertices = floor.vertices.reversed()))) {
            fun hit(x: Float, y: Float) = nearestSurfaceHit(V3(x, y, 0f), forward, listOf(plane))
            assertNull(hit(1.5f, 1.5f))
            assertNull(hit(Math.nextUp(1f), 1.5f))
            assertEquals(V3(.5f, 1.5f, 1f), hit(.5f, 1.5f)?.point)
            assertEquals(V3(1f, 1.5f, 1f), hit(1f, 1.5f)?.point)
            assertEquals(V3(1f, 1f, 1f), hit(1f, 1f)?.point)
        }
    }

    @Test fun rayJustOutsideAnEdgeCannotSelectIt() {
        val plane = listOf(square(1f))
        assertNull(nearestSurfaceHit(V3(Math.nextUp(2f), 1f, 0f), forward, plane))
        assertEquals(V3(2f, 1f, 1f), nearestSurfaceHit(V3(2f, 1f, 0f), forward, plane)?.point)
        assertEquals(V3(2f, 2f, 1f), nearestSurfaceHit(V3(2f, 2f, 0f), forward, plane)?.point)
    }

    @Test fun parallelCoincidentAndBehindRaysMiss() {
        val plane = listOf(square(2f))
        assertNull(nearestSurfaceHit(zero, V3(1f, 0f, 0f), plane))
        assertNull(nearestSurfaceHit(V3(1f, .5f, 2f), forward, plane))
        assertNull(nearestSurfaceHit(V3(1f, .5f, 2f), V3(1f, 0f, 0f), plane))
        assertNull(nearestSurfaceHit(zero, V3(0f, 0f, -1f), plane))
    }

    @Test fun invalidRayInputCannotBeReportedAsAMeasurement() {
        val plane = listOf(square(2f))
        assertNull(nearestSurfaceHit(zero, zero, plane))
        assertNull(nearestSurfaceHit(V3(Float.NaN, 0f, 0f), forward, plane))
        assertNull(nearestSurfaceHit(zero, V3(0f, 0f, Float.POSITIVE_INFINITY), plane))
        for (limit in listOf(0f, -2f, Float.NaN, Float.NEGATIVE_INFINITY)) {
            assertNull(nearestSurfaceHit(zero, forward, plane, limit))
        }
    }

    @Test fun collinearOpeningAndRepeatedClosingVerticesAreValid() {
        val vertices = listOf(V3(0f, 0f, 3f), V3(1f, 0f, 3f), V3(2f, 0f, 3f),
            V3(2f, 0f, 3f), V3(2f, 2f, 3f), V3(0f, 2f, 3f), V3(0f, 0f, 3f))
        assertEquals(3f, nearestSurfaceHit(V3(1f, 1f, 0f), forward, listOf(PlanePatch("wall", vertices)))!!.distanceM, 0f)
    }

    @Test fun malformedAnchorsAreIgnoredIndividually() {
        val square = square(1f)
        val patches = listOf(
            PlanePatch("empty", emptyList()),
            PlanePatch("one vertex", listOf(zero, zero, zero)),
            PlanePatch("line", listOf(V3(0f, 0f, 1f), V3(1f, 0f, 1f), V3(2f, 0f, 1f))),
            PlanePatch("open", square.vertices.take(2)),
            PlanePatch("", square.vertices),
            PlanePatch("corrupt", square.vertices + V3(Float.NaN, 0f, 1f)),
            PlanePatch("twisted", square.vertices.take(3) + V3(0f, 2f, 1.4f)),
            PlanePatch("crossed", listOf(V3(0f, 0f, 1f), V3(3f, 2f, 1f), V3(0f, 2f, 1f), V3(2f, 0f, 1f))),
        )
        for (patch in patches) {
            assertNull(patch.id, nearestSurfaceHit(V3(.5f, .25f, 0f), forward, listOf(patch)))
        }
        assertEquals("surface", nearestSurfaceHit(V3(.5f, .25f, 0f), forward, patches + square)?.id)
    }

    @Test fun translatedAndRotatedRoomKeepsDistances() {
        val origin = V3(100.5f, -210.25f, 83.125f)
        for (angle in listOf(.2, 1.2, 2.1, 3.7, 5.4)) {
            val c = cos(angle)
            val s = sin(angle)
            fun world(x: Double, y: Double, z: Double) =
                V3((origin.x + c * x + s * z).toFloat(), (origin.y + y).toFloat(), (origin.z - s * x + c * z).toFloat())
            val patch = PlanePatch("room", listOf(world(-1.0, -1.0, 2.0), world(1.0, -1.0, 2.0),
                world(1.0, 1.0, 2.0), world(-1.0, 1.0, 2.0)))
            val hit = nearestSurfaceHit(origin, V3(s.toFloat(), 0f, c.toFloat()), listOf(patch))!!
            assertEquals(2f, hit.distanceM, .00003f)
            assertEquals(0f, distanceMeters(world(0.0, 0.0, 2.0), hit.point), .00003f)
        }
    }

    @Test fun obliquePlaneMatchesItsLocalOutlineAcrossARayGrid() {
        val n = 1.0 / sqrt(3.0)
        val u = 1.0 / sqrt(2.0)
        val v = 1.0 / sqrt(6.0)
        fun world(x: Double, y: Double, z: Double) = V3(
            (12.0 + x * u + y * v + z * n).toFloat(),
            (-7.0 - x * u + y * v + z * n).toFloat(),
            (8.0 - 2 * y * v + z * n).toFloat(),
        )
        val direction = V3(n.toFloat(), n.toFloat(), n.toFloat())
        val plane = PlanePatch("oblique table", listOf(
            world(0.0, 0.0, 0.0), world(2.0, 0.0, 0.0), world(2.0, 1.0, 0.0),
            world(1.0, 1.0, 0.0), world(1.0, 2.0, 0.0), world(0.0, 2.0, 0.0),
        ))
        val measured = listOf(plane)
        for (col in -8..24) for (row in -8..24) {
            val x = (col + .25) / 8.0
            val y = (row + .25) / 8.0
            val origin = world(x, y, -1.75)
            val hit = nearestSurfaceHit(origin, direction, measured)
            if (x in 0.0..2.0 && y in 0.0..2.0 && (x < 1.0 || y < 1.0)) {
                assertEquals(1.75f, hit!!.distanceM, .00001f)
                assertEquals(0f, distanceMeters(world(x, y, 0.0), hit.point), .00001f)
            } else {
                assertNull(hit)
            }
        }
    }

    @Test fun endpointDistancesUseAllDimensionsAndPreserveSubmeterPrecision() {
        assertEquals(5f, distanceMeters(V3(3f, 4f, 2f), V3(0f, 0f, 2f)), 0f)
        assertEquals(.13f, distanceMeters(zero, V3(.03f, .04f, .12f)), 1e-6f)
        assertEquals(0f, distanceMeters(zero, zero), 0f)
        assertTrue(distanceMeters(zero, V3(Float.POSITIVE_INFINITY, 0f, 0f)).isNaN())
    }
}

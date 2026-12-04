package dev.spacepro.measure

import kotlin.math.abs

// Both unit settings display lengths to the nearest centimetre.
internal const val MIN_MARK_SEPARATION_METERS = 0.01f

/** Markers belong to one tracking space. A repeat carries only the first measured length. */
data class Reading(val first: SurfaceHit? = null, val second: SurfaceHit? = null, val referenceMeters: Float? = null) {
    val meters: Float?
        get() = if (first != null && second != null) distanceMeters(first.point, second.point).takeIf { it.isFinite() } else null

    val differenceMeters: Float?
        get() = referenceMeters?.let { reference -> meters?.let { abs(it - reference) } }

    /** Before the first mark the preview runs from the headset; afterwards it runs from that mark. */
    fun previewMeters(hit: SurfaceHit?): Float? {
        if (second != null || hit == null || !hit.isUsable()) return null
        val start = first ?: return hit.distanceM
        return distanceMeters(start.point, hit.point).takeIf { it.isFinite() }
    }

    fun place(hit: SurfaceHit?): Reading {
        if (hit == null) return this
        val span = previewMeters(hit) ?: return this
        if (first != null && span < MIN_MARK_SEPARATION_METERS) return this
        return if (first == null) copy(first = hit) else copy(second = hit)
    }

    fun beginRepeat(): Reading {
        val completed = meters ?: return this
        return Reading(referenceMeters = referenceMeters ?: completed)
    }

    fun undoStart(): Reading = if (first != null && second == null) copy(first = null) else this

    fun reviseAnchor(id: String, project: (V3) -> V3?): Reading {
        // The final number describes the instant the second endpoint was marked.
        if (second != null || first?.id != id) return this
        val updated = project(first.point)?.takeIf { it.isUsable() } ?: return copy(first = null)
        return copy(first = first.copy(point = updated))
    }

    fun anchorRemoved(id: String): Reading =
        if (first?.id == id || second?.id == id) copy(first = null, second = null) else this
}

private fun SurfaceHit.isUsable() = id.isNotBlank() && point.isUsable() && distanceM.isFinite() && distanceM > 0f

internal fun V3.isUsable(): Boolean = x.isFinite() && y.isFinite() && z.isFinite()

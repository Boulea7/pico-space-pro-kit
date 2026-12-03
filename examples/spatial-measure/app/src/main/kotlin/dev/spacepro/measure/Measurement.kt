package dev.spacepro.measure

/** A completed reading is frozen in world metres until it is cleared or its coordinate frame is lost. */
data class Reading(val first: SurfaceHit? = null, val second: SurfaceHit? = null) {
    val meters: Float?
        get() = if (first != null && second != null) distanceMeters(first.point, second.point) else null

    fun place(hit: SurfaceHit?): Reading {
        if (hit == null || second != null || !hit.point.isUsable() ||
            !hit.distanceM.isFinite() || hit.distanceM <= 0f || hit.id.isBlank()) return this
        return if (first == null) Reading(first = hit) else copy(second = hit)
    }

    fun reviseAnchor(id: String, project: (V3) -> V3?): Reading {
        // The final number describes the instant the second endpoint was marked.
        if (second != null || first?.id != id) return this
        val updated = project(first.point)?.takeIf { it.isUsable() } ?: return Reading()
        return copy(first = first.copy(point = updated))
    }

    fun anchorRemoved(id: String): Reading =
        if (first?.id == id || second?.id == id) Reading() else this
}

internal fun V3.isUsable(): Boolean = x.isFinite() && y.isFinite() && z.isFinite()

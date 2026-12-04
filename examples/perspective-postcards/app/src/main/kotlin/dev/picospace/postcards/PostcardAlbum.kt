package dev.picospace.postcards

import android.content.SharedPreferences
import org.json.JSONObject
import java.time.LocalDate
import kotlin.math.abs

/** One committed composition per scene, shared by the app's windows across loopback origins. */
internal class PostcardAlbum(private val preferences: SharedPreferences) {
    fun read(level: Int): String? {
        if (level !in 0..2) return null
        return runCatching { preferences.getString("scene.$level", null) }.getOrNull()
    }

    @Synchronized
    fun put(level: Int, encoded: String, onlyIfMissing: Boolean, observed: String): String? {
        if (level !in 0..2 || !valid(encoded)) return null
        if (onlyIfMissing) {
            val current = read(level)
            // The Web game rejected the value it saw. A concurrent capture must win over migration.
            if (current.orEmpty() != observed) return current
        }
        return if (preferences.edit().putString("scene.$level", encoded).commit()) encoded else null
    }

    fun register(listener: SharedPreferences.OnSharedPreferenceChangeListener) =
        preferences.registerOnSharedPreferenceChangeListener(listener)

    fun unregister(listener: SharedPreferences.OnSharedPreferenceChangeListener) =
        preferences.unregisterOnSharedPreferenceChangeListener(listener)

    private fun valid(encoded: String): Boolean {
        if (encoded.length !in 1..256) return false
        return runCatching {
            val record = JSONObject(encoded)
            val date = record.get("date") as? String ?: return false
            if (date.length != 10 || LocalDate.parse(date).toString() != date) return false
            val eye = record.getJSONArray("eye")
            val bounds = doubleArrayOf(1.55, 1.13, 1.25)
            eye.length() in 2..3 && (0 until eye.length()).all { index ->
                val value = eye.get(index) as? Number
                value != null && value.toDouble().isFinite() && abs(value.toDouble()) <= bounds[index]
            }
        }.getOrDefault(false)
    }
}

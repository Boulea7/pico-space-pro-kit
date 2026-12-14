package dev.picospace.postcards

import android.graphics.BitmapFactory
import android.util.Base64

/** Bounds-checks the single virtual-card format accepted by the Android save dialog. */
internal object PostcardPng {
    fun decode(encoded: String): ByteArray? {
        if (encoded.length !in 16..7_000_000) return null
        val bytes = try {
            Base64.decode(encoded, Base64.DEFAULT)
        } catch (_: IllegalArgumentException) {
            return null
        }
        val options = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        BitmapFactory.decodeByteArray(bytes, 0, bytes.size, options)
        return bytes.takeIf { options.outWidth == 1600 && options.outHeight == 1000 && options.outMimeType == "image/png" }
    }
}

package dev.spacepro.orbitcourier

import android.app.Application
import java.io.FileNotFoundException

class CourierApplication : Application() {
    // Keep the origin available when the player opens the system's spatial browser.
    internal val server: LocalGameServer by lazy {
        val prefs = getSharedPreferences("game-origin", MODE_PRIVATE)
        newServer(prefs.getInt("port", 18689)).also { prefs.edit().putInt("port", it.port).apply() }
    }

    internal fun newServer(port: Int) = LocalGameServer(port) { name ->
        try { assets.open("orbit/$name") } catch (_: FileNotFoundException) { null }
    }
}

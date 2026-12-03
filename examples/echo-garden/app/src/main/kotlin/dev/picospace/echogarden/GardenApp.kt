package dev.picospace.echogarden

import android.app.Application

/** Keeps the packaged garden available on loopback while the player visits the XR browser. */
class GardenApp : Application() {
    lateinit var localServer: LocalGameHttpServer
        private set

    override fun onCreate() {
        super.onCreate()
        localServer = LocalGameHttpServer(
            assetProvider = AssetStreamProvider { relativePath ->
                try {
                    assets.open(relativePath)
                } catch (_: Throwable) {
                    null
                }
            },
        )
        localServer.start()
    }

    override fun onTerminate() {
        localServer.stop()
        super.onTerminate()
    }
}

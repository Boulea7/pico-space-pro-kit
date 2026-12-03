package dev.picospace.postcards

import android.app.Application
import java.io.FileNotFoundException

/** Keeps serving the packaged scene when the immersive browser takes the foreground. */
class PostcardApp : Application() {
    lateinit var localServer: LocalGameHttpServer
        private set

    override fun onCreate() {
        super.onCreate()
        localServer = LocalGameHttpServer(AssetStreamProvider { path ->
            try { assets.open(path) } catch (_: FileNotFoundException) { null }
        })
        localServer.start()
    }

    override fun onTerminate() {
        localServer.stop()
        super.onTerminate()
    }
}

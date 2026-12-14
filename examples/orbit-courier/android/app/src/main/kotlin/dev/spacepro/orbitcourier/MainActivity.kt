package dev.spacepro.orbitcourier

import android.annotation.SuppressLint
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast
import java.io.ByteArrayInputStream

class MainActivity : Activity() {
    private lateinit var game: WebView
    private val host: LocalGameServer get() = (application as CourierApplication).server

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val base = Uri.parse(host.origin)
        game = WebView(this).apply {
            setBackgroundColor(Color.rgb(17, 32, 49))
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = false
            settings.allowContentAccess = false
            settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest) =
                    !belongsToGame(request.url, base)

                override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? {
                    if (belongsToGame(request.url, base)) return null
                    return WebResourceResponse("text/plain", "UTF-8", 403, "Forbidden", emptyMap(), ByteArrayInputStream(ByteArray(0)))
                }
            }
            addJavascriptInterface(SpatialBrowser(), "OrbitHost")
        }
        setContentView(game)
        if (android.os.Build.VERSION.SDK_INT >= 33) {
            onBackInvokedDispatcher.registerOnBackInvokedCallback(
                android.window.OnBackInvokedDispatcher.PRIORITY_DEFAULT, ::pauseOrExit)
        }
        game.loadUrl("${host.origin}/")
    }

    private fun belongsToGame(uri: Uri, base: Uri) = uri.scheme == base.scheme &&
        uri.host == base.host && uri.port == base.port && uri.userInfo == null

    private inner class SpatialBrowser {
        @JavascriptInterface
        fun openSpatial() = runOnUiThread {
            if (isFinishing || isDestroyed) return@runOnUiThread
            game.evaluateJavascript("window.OrbitGame?.state()") { setup ->
                if (isFinishing || isDestroyed) return@evaluateJavascript
                val uri = spatialLaunchUri(Uri.parse("${host.origin}/"), setup)
                for (browser in listOf("com.picoxr.browser", "com.pico.browser")) {
                    try {
                        startActivity(Intent(Intent.ACTION_VIEW, uri).setPackage(browser))
                        return@evaluateJavascript
                    } catch (_: ActivityNotFoundException) { /* another PICO browser name may be available */ }
                }
                Toast.makeText(this@MainActivity, R.string.no_browser, Toast.LENGTH_SHORT).show()
            }
        }
    }

    @Deprecated("Compat callback with the platform Activity")
    override fun onBackPressed() = pauseOrExit()

    private fun pauseOrExit() {
        game.evaluateJavascript("(function(){if(['flight','replay'].includes(window.OrbitGame?.state()?.phase)){window.OrbitGame.suspend();return true}return false})()") {
            if (it != "true" && !isFinishing) finish()
        }
    }

    override fun onResume() {
        super.onResume()
        game.onResume()
    }

    override fun onPause() {
        game.evaluateJavascript("window.OrbitGame?.suspend()", null)
        game.onPause()
        super.onPause()
    }

    override fun onDestroy() {
        game.removeJavascriptInterface("OrbitHost")
        (game.parent as? android.view.ViewGroup)?.removeView(game)
        game.destroy()
        super.onDestroy()
    }
}

private val challengeFormat = Regex("""OC1\.([1-3])\.-?(?:0|[1-9]\d{0,2})\.[1-9]\d{1,2}\.[1-9]\d{0,3}\.[0-9A-Z]{2}""")

/** The current controls and an active invitation travel together. Each player keeps their own logbook. */
internal fun spatialLaunchUri(base: Uri, setup: String?): Uri {
    val uri = base.buildUpon().appendQueryParameter("xr", "1")
    val state = try {
        org.json.JSONObject(setup ?: "")
    } catch (_: org.json.JSONException) {
        return uri.build()
    }
    val route = (state.opt("route") as? Int)?.takeIf { it in 0..2 } ?: return uri.build()
    uri.appendQueryParameter("route", route.toString())
    val angle = (state.opt("angle") as? Int)?.takeIf { it in -180..180 }
    val speed = (state.opt("speed") as? Int)?.takeIf { it in 55..240 }
    if (angle != null && speed != null) {
        uri.appendQueryParameter("angle", angle.toString()).appendQueryParameter("speed", speed.toString())
    }
    val challenge = state.opt("challengeCode") as? String
    if (challenge != null && challenge.length <= 64 &&
        challengeFormat.matchEntire(challenge)?.groupValues?.get(1) == (route + 1).toString()) {
        // The Web game verifies the check digits and reconstructs the flight before accepting this fragment.
        uri.encodedFragment("challenge=$challenge")
    }
    return uri.build()
}

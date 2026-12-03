package dev.picospace.echogarden

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.view.WindowInsets
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast

class MainActivity : Activity() {
    private lateinit var player: WebView
    private val origin: String get() = (application as GardenApp).localServer.baseUrl

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.insetsController?.hide(WindowInsets.Type.systemBars())
        player = WebView(this).apply {
            setBackgroundColor(Color.rgb(29, 45, 52))
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = false
            settings.allowContentAccess = false
            addJavascriptInterface(BrowserBridge(), "EchoGardenHost")
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    return request.url.scheme != "http" || request.url.encodedAuthority != Uri.parse(origin).encodedAuthority
                }
            }
            loadUrl("$origin/")
        }
        setContentView(player)
    }

    inner class BrowserBridge {
        private val preferences get() = getSharedPreferences("garden-score", MODE_PRIVATE)
        private val motifPattern = Regex("EG1-[1-6]{1,8}(-[0-9A-W]{1,7})?")

        @JavascriptInterface
        fun readStage(): Int = preferences.getInt("stage", 0)

        @JavascriptInterface
        fun saveStage(round: Int) {
            if (round in 0..9) preferences.edit().putInt("stage", round).apply()
        }

        @JavascriptInterface
        fun readMotif(): String = preferences.getString("motif", "") ?: ""

        @JavascriptInterface
        fun saveMotif(code: String) {
            if (code.isEmpty() || motifPattern.matches(code)) preferences.edit().putString("motif", code).apply()
        }

        @JavascriptInterface
        fun openXR(muted: Boolean, explore: Boolean, stage: Int, quiet: Boolean, motif: String) {
            val target = Uri.parse("$origin/").buildUpon()
                .appendQueryParameter("spatial", "1")
                .appendQueryParameter("muted", if (muted) "1" else "0")
                .appendQueryParameter("quiet", if (quiet) "1" else "0")
                .appendQueryParameter("stage", stage.coerceIn(0, 8).toString())
                .appendQueryParameter("play", if (explore) "free" else "score")
                .apply { if (explore && motifPattern.matches(motif)) appendQueryParameter("motif", motif) }
                .build()
            runOnUiThread {
                val intent = Intent(Intent.ACTION_VIEW, target)
                val preferred = listOf("com.picoxr.browser", "com.pico.browser", "com.pvr.picobrowser").firstOrNull {
                    Intent(Intent.ACTION_VIEW, target).setPackage(it).resolveActivity(packageManager) != null
                }
                if (preferred != null) intent.setPackage(preferred)
                try { startActivity(intent) } catch (_: ActivityNotFoundException) {
                    Toast.makeText(this@MainActivity, "请打开支持 WebXR 的浏览器。窗口模式可以继续演奏。", Toast.LENGTH_LONG).show()
                }
            }
        }
    }
    override fun onPause() {
        super.onPause()
        player.evaluateJavascript("window.dispatchEvent(new Event('garden-background'))", null)
        player.onPause()
    }
    override fun onResume() {
        super.onResume()
        player.onResume()
        player.evaluateJavascript("window.dispatchEvent(new Event('garden-foreground'))", null)
    }
    override fun onDestroy() {
        player.removeJavascriptInterface("EchoGardenHost")
        player.destroy()
        super.onDestroy()
    }
}

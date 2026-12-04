package dev.picospace.postcards

import android.graphics.Bitmap
import android.net.Uri
import android.view.View
import android.webkit.ConsoleMessage
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebView
import android.webkit.WebViewClient

/** Navigation and diagnostics for an offscreen test window. Only known fixture values reach the report. */
internal class PostcardProbe(val id: String, val web: WebView, origins: Set<String>) {
    @Volatile var starts = 0
    @Volatile var finishes = 0
    @Volatile var path = "blank"
    @Volatile var resourceError = "none"
    @Volatile var consoleError = "none"

    private fun safePath(url: String?): String {
        val uri = runCatching { Uri.parse(url.orEmpty()) }.getOrNull() ?: return "unknown"
        val path = uri.path ?: return "blank"
        return when (path) {
            "/", "/index.html" -> when (uri.getQueryParameter("level")) {
                "0" -> "/?level=0"
                "1" -> "/?level=1"
                "2" -> "/?level=2"
                else -> "/"
            }
            "/qa-reset", "/game.mjs", "/collection.mjs", "/model.mjs", "/scenery.mjs", "/style.css", "/xr.mjs" -> path
            else -> "other"
        }
    }

    init {
        web.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            allowFileAccess = false
            allowContentAccess = false
            mediaPlaybackRequiresUserGesture = true
        }
        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val u = request.url
                return u.scheme != "http" || "http://${u.encodedAuthority}" !in origins
            }
            override fun onPageStarted(view: WebView, url: String?, favicon: Bitmap?) {
                starts++
                path = safePath(url)
            }
            override fun onPageFinished(view: WebView, url: String?) {
                finishes++
                path = safePath(url)
            }
            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                resourceError = "net${error.errorCode}@${safePath(request.url.toString())}"
            }
            override fun onReceivedHttpError(view: WebView, request: WebResourceRequest, response: WebResourceResponse) {
                resourceError = "http${response.statusCode}@${safePath(request.url.toString())}"
            }
        }
        web.webChromeClient = object : WebChromeClient() {
            override fun onConsoleMessage(message: ConsoleMessage): Boolean {
                if (message.messageLevel() == ConsoleMessage.MessageLevel.ERROR) {
                    val msg = message.message()
                    val family = listOf("SyntaxError", "ReferenceError", "TypeError", "SecurityError", "InvalidStateError",
                        "Java exception", "Failed to load module", "Failed to load resource", "Uncaught").firstOrNull { msg.contains(it, true) } ?: "other"
                    val detail = listOf("Unexpected token", "is not a function", "is not defined", "Cannot read properties",
                        "net::ERR_CLEARTEXT_NOT_PERMITTED", "net::ERR_CONNECTION_REFUSED", "Failed to fetch", "method invocation")
                        .firstOrNull { msg.contains(it, true) } ?: ""
                    consoleError = "$family $detail@${safePath(message.sourceId())}:${message.lineNumber()}"
                }
                return true
            }
        }
        val width = View.MeasureSpec.makeMeasureSpec(960, View.MeasureSpec.EXACTLY)
        val height = View.MeasureSpec.makeMeasureSpec(640, View.MeasureSpec.EXACTLY)
        web.measure(width, height)
        web.layout(0, 0, 960, 640)
        web.onResume()
    }

    fun destroy() {
        web.removeJavascriptInterface("PostcardHost")
        web.stopLoading()
        web.destroy()
    }
}

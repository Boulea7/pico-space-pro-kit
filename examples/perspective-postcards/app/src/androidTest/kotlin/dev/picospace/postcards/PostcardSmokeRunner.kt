package dev.picospace.postcards

import android.app.Activity
import android.app.Instrumentation
import android.os.Bundle
import android.os.SystemClock
import android.view.View
import android.webkit.JavascriptInterface
import android.webkit.WebView
import java.io.File
import java.io.FileNotFoundException
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/** Exercises the packaged game on a separate loopback origin without showing an activity. */
class PostcardSmokeRunner : Instrumentation() {
    override fun onCreate(arguments: Bundle?) {
        super.onCreate(arguments)
        start()
    }

    override fun onStart() {
        val report = Bundle()
        var result = Activity.RESULT_CANCELED
        var web: WebView? = null
        val host = LocalGameHttpServer(AssetStreamProvider { name ->
            try { targetContext.assets.open(name) } catch (_: FileNotFoundException) { null }
        }, preferredPort = 0)
        try {
            host.start()
            val exported = CountDownLatch(1)
            var png: ByteArray? = null
            val sink = object {
                @JavascriptInterface fun savePostcard(encoded: String, level: Int) {
                    if (level == 0) png = PostcardPng.decode(encoded)
                    exported.countDown()
                }
            }
            runOnMainSync {
                web = WebView(targetContext).apply {
                    settings.javaScriptEnabled = true
                    settings.domStorageEnabled = true
                    settings.allowFileAccess = false
                    settings.allowContentAccess = false
                    addJavascriptInterface(sink, "PostcardHost")
                    val w = View.MeasureSpec.makeMeasureSpec(960, View.MeasureSpec.EXACTLY)
                    val h = View.MeasureSpec.makeMeasureSpec(640, View.MeasureSpec.EXACTLY)
                    measure(w, h)
                    layout(0, 0, 960, 640)
                    loadUrl("${host.baseUrl}/")
                }
            }
            val page = requireNotNull(web)
            waitUntil(page, "document.querySelector('#location')?.textContent === '鲸落湾'")
            check(eval(page, "window.isSecureContext && document.querySelector('#album').textContent === '已收集 0 / 3'") == "true")
            check(eval(page, "document.querySelector('#shutter').click(); document.querySelector('#export').hidden") == "true")
            // These are ordinary keyboard events sent to the same focusable frame as a desktop player.
            val align = """(() => {
                const frame = document.querySelector('#frame');
                frame.focus();
                function step(key, count) {
                    for (let i = 0; i < count; i++) frame.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
                }
                step('ArrowLeft', 1);
                document.querySelector('#undo').click();
                if (!document.querySelector('#state').textContent.includes('已撤销')) return false;
                step('ArrowRight', 16); step('ArrowUp', 6);
                document.querySelector('#shutter').click();
                return document.querySelector('#album').textContent === '已收集 1 / 3';
            })()"""
            check(eval(page, align) == "true") { "Keyboard and shutter did not capture" }
            check(eval(page, "document.querySelector('#side').click(); document.querySelector('#side').textContent === '回到正面'") == "true")
            eval(page, "document.querySelector('#export').click()")
            check(exported.await(7, TimeUnit.SECONDS)) { "Virtual PNG did not reach Android" }
            val bytes = checkNotNull(png) { "Native PNG decoder rejected virtual postcard" }
            val temporary = File.createTempFile("postcard-smoke-", ".png", targetContext.cacheDir)
            try {
                temporary.outputStream().use { it.write(bytes) }
                check(temporary.readBytes().contentEquals(bytes)) { "Private PNG write failed" }
            } finally {
                temporary.delete()
            }
            // Force a fresh document and verify that normal startup restores this origin's album.
            eval(page, "document.querySelector('#location').textContent=''; location.reload()")
            waitUntil(page, "document.querySelector('#location')?.textContent === '鲸落湾' && document.querySelector('#album')?.textContent === '已收集 1 / 3'")
            val albumOpened = eval(page, "document.querySelector('#open-album').click(); document.querySelector('#album-dialog').open && document.querySelectorAll('#album-grid button').length === 1")
            check(albumOpened == "true") { "Could not review the saved postcard" }
            eval(page, "document.querySelector('#album-grid button').click()")
            check(eval(page, "!document.querySelector('#export').hidden") == "true")
            eval(page, "localStorage.removeItem('perspective-postcards.album.v1'); localStorage.removeItem('perspective-postcards.progress.v1')")
            report.putString("stream", "POSTCARD_WEBVIEW_OK isolatedOrigin=true missRejected=true normalKeys=true undo=true saved=1 album=true side=true virtualPNG=1600x1000 bytes=${bytes.size} privateFile=true reloadRestored=true")
            result = Activity.RESULT_OK
        } catch (e: Exception) {
            report.putString("stream", "FAIL ${e.javaClass.simpleName} ${e.message}")
        } finally {
            runOnMainSync {
                web?.removeJavascriptInterface("PostcardHost")
                web?.destroy()
            }
            host.stop()
        }
        finish(result, report)
    }

    private fun waitUntil(page: WebView, expression: String) {
        val deadline = SystemClock.elapsedRealtime() + 16_000
        while (SystemClock.elapsedRealtime() < deadline) {
            if (eval(page, expression) == "true") return
            SystemClock.sleep(100)
        }
        error("Packaged game did not reach expected screen")
    }

    private fun eval(page: WebView, expression: String): String {
        val latch = CountDownLatch(1)
        var result = "null"
        runOnMainSync { page.evaluateJavascript(expression) { result = it; latch.countDown() } }
        check(latch.await(4, TimeUnit.SECONDS)) { "WebView evaluation timed out" }
        return result
    }
}

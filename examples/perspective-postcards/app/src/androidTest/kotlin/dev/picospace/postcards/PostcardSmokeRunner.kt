package dev.picospace.postcards

import android.app.Activity
import android.app.Instrumentation
import android.content.Context
import android.content.SharedPreferences
import android.os.Bundle
import android.os.SystemClock
import android.view.View
import android.webkit.JavascriptInterface
import android.webkit.WebView
import org.json.JSONObject
import java.io.File
import java.io.FileNotFoundException
import java.util.UUID
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.math.abs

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
        var secondWeb: WebView? = null
        val assets = AssetStreamProvider { name ->
            try { targetContext.assets.open(name) } catch (_: FileNotFoundException) { null }
        }
        val host = LocalGameHttpServer(assets, preferredPort = 0)
        val otherOrigin = LocalGameHttpServer(assets, preferredPort = 0)
        val prefsName = "qa-postcards-" + UUID.randomUUID()
        val album = PostcardAlbum(targetContext.getSharedPreferences(prefsName, Context.MODE_PRIVATE))
        val changed = SharedPreferences.OnSharedPreferenceChangeListener { _, _ ->
            val notify = "window.dispatchEvent(new Event('postcard:album-changed'))"
            web?.evaluateJavascript(notify, null)
            secondWeb?.evaluateJavascript(notify, null)
        }
        try {
            host.start()
            otherOrigin.start()
            val exported = CountDownLatch(1)
            var png: ByteArray? = null
            val sink = object {
                @JavascriptInterface fun readAlbumCard(level: Int): String? = album.read(level)
                @JavascriptInterface
                fun putAlbumCard(level: Int, encoded: String, onlyIfMissing: Boolean, observed: String): String? =
                    album.put(level, encoded, onlyIfMissing, observed)
                @JavascriptInterface fun savePostcard(encoded: String, level: Int) {
                    if (level == 0) png = PostcardPng.decode(encoded)
                    exported.countDown()
                }
            }
            runOnMainSync {
                web = createPage(host.baseUrl + "/?level=0", sink)
                secondWeb = createPage(host.baseUrl + "/?level=1", sink)
                album.register(changed)
            }
            val second = requireNotNull(secondWeb)
            waitUntil(second, "document.querySelector('#location')?.textContent === '橘帆港'")
            val page = requireNotNull(web)
            waitUntil(page, "document.querySelector('#location')?.textContent === '鲸落湾'")
            check(eval(page, "location.origin") == eval(second, "location.origin")) { "Initial windows have different origins" }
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
            eval(page, "document.querySelector('#open-album').click()")
            waitUntil(page, "document.querySelector('#album-dialog').open && document.querySelectorAll('#album-grid button').length === 1")
            val secondCapture = """(() => {
                const frame = document.querySelector('#frame');
                for (const [key, count] of [['ArrowLeft', 16], ['ArrowDown', 10]]) {
                    for (let i = 0; i < count; i++) frame.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
                }
                document.querySelector('#shutter').click();
                return document.querySelector('#album').textContent === '已收集 2 / 3';
            })()"""
            check(eval(second, secondCapture) == "true") { "Second native window lost another scene" }
            val bothCards = "[...document.querySelectorAll('#album-grid strong')].map(x=>x.textContent).join('/') === '鲸落湾/橘帆港'"
            waitUntil(page, "document.querySelector('#album-dialog').open && ($bothCards)")
            val first = checkNotNull(album.read(0))
            val latest = checkNotNull(album.read(1))
            val firstEye = JSONObject(first).getJSONArray("eye")
            val secondEye = JSONObject(latest).getJSONArray("eye")
            check(abs(firstEye.getDouble(0) - .82) < .001 && abs(firstEye.getDouble(1) - .36) < .001)
            check(abs(secondEye.getDouble(0) + .83) < .001 && abs(secondEye.getDouble(1) + .37) < .001)
            check(first != latest && album.put(1, first, true, "") == latest) { "A stale legacy import won" }
            check(album.put(3, first, false, "") == null && album.put(0, "{}", false, "") == null)
            eval(page, "document.querySelector('#location').textContent=''; location.reload()")
            waitUntil(page, "document.querySelector('#location')?.textContent === '鲸落湾' && document.querySelector('#album')?.textContent === '已收集 2 / 3'")
            check(eval(page, "document.querySelector('#open-album').click(); $bothCards") == "true")
            runOnMainSync { second.loadUrl(otherOrigin.baseUrl + "/?level=1") }
            waitUntil(second, "location.origin === '${otherOrigin.baseUrl}' && document.querySelector('#album')?.textContent === '已收集 2 / 3'")
            check(eval(second, "document.querySelector('#open-album').click(); $bothCards") == "true")
            report.putString("stream", "POSTCARD_WEBVIEW_OK isolatedNativeAlbum=true sameOriginTwoWebViews=true distinctProjection=true liveOpenAlbum=true changedPortRestored=true missRejected=true normalKeys=true undo=true saved=2 album=true side=true virtualPNG=1600x1000 bytes=${bytes.size} privateFile=true reloadRestored=true staleMigrationRejected=true")
            result = Activity.RESULT_OK
        } catch (e: Exception) {
            report.putString("stream", "FAIL ${e.javaClass.simpleName} ${e.message}")
        } finally {
            runOnMainSync {
                album.unregister(changed)
                web?.removeJavascriptInterface("PostcardHost")
                web?.destroy()
                secondWeb?.removeJavascriptInterface("PostcardHost")
                secondWeb?.destroy()
            }
            host.stop()
            otherOrigin.stop()
            targetContext.deleteSharedPreferences(prefsName)
        }
        finish(result, report)
    }

    private fun createPage(url: String, sink: Any): WebView = WebView(targetContext).apply {
        settings.javaScriptEnabled = true
        settings.domStorageEnabled = true
        settings.allowFileAccess = false
        settings.allowContentAccess = false
        addJavascriptInterface(sink, "PostcardHost")
        val w = View.MeasureSpec.makeMeasureSpec(960, View.MeasureSpec.EXACTLY)
        val h = View.MeasureSpec.makeMeasureSpec(640, View.MeasureSpec.EXACTLY)
        measure(w, h)
        layout(0, 0, 960, 640)
        loadUrl(url)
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

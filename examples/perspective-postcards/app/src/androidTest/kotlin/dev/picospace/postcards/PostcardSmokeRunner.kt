package dev.picospace.postcards

import android.app.Activity
import android.app.Application
import android.app.Instrumentation
import android.content.Context
import android.content.SharedPreferences
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.webkit.JavascriptInterface
import android.webkit.WebView
import org.json.JSONObject
import java.io.File
import java.io.FileNotFoundException
import java.net.HttpURLConnection
import java.net.URL
import java.util.UUID
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import kotlin.math.abs

/** Two offscreen, isolated windows load the installed app's actual serving origin. No activity starts. */
class PostcardSmokeRunner : Instrumentation() {
    private val applicationReady = CountDownLatch(1)
    private var stage = "bootstrap"
    private var focused: PostcardProbe? = null
    private var shots = 0
    private var live = false
    private var reloaded = false
    private var switchedPort = false
    private val bothCards = "[...document.querySelectorAll('#album-grid strong')].map(x=>x.textContent).join('/') === '鲸落湾/橘帆港'"
    private val albumCount = "document.querySelector('#album')?.textContent"

    override fun callApplicationOnCreate(app: Application) {
        super.callApplicationOnCreate(app)
        if (app is PostcardApp) applicationReady.countDown()
    }

    override fun onCreate(arguments: Bundle?) {
        super.onCreate(arguments)
        start()
    }

    override fun onStart() {
        val report = Bundle()
        var result = Activity.RESULT_CANCELED
        val pages = mutableListOf<PostcardProbe>()
        val prefsName = "qa-postcards-" + UUID.randomUUID()
        var album: PostcardAlbum? = null
        var alternate: LocalGameHttpServer? = null
        val changed = SharedPreferences.OnSharedPreferenceChangeListener { _, _ ->
            pages.forEach { it.web.evaluateJavascript("window.dispatchEvent(new Event('postcard:album-changed'))", null) }
        }
        try {
            step("application")
            // onStart runs on the instrumenter's thread and may begin before Application.onCreate.
            waitForIdleSync()
            val app = checkNotNull(targetContext.applicationContext as? PostcardApp)
            if (applicationReady.count != 0L) {
                // Warm instrumented processes can already have a fully created Application.
                var alreadyReady = false
                onUi { alreadyReady = runCatching { app.localServer.boundPort > 0 }.getOrDefault(false) }
                check(alreadyReady || applicationReady.await(6, TimeUnit.SECONDS)) { "application callback" }
            }
            val origin = app.localServer.baseUrl
            step("product-health")
            check(app.localServer.boundPort > 0 && healthy(origin)) { "product health" }
            val secondServer = LocalGameHttpServer(AssetStreamProvider { name ->
                try { app.assets.open(name) } catch (_: FileNotFoundException) { null }
            }, preferredPort = 0)
            alternate = secondServer
            secondServer.start()
            val later = secondServer.baseUrl
            check(later != origin && healthy(later)) { "alternate health" }
            val collection = PostcardAlbum(app.getSharedPreferences(prefsName, Context.MODE_PRIVATE))
            album = collection
            val exported = CountDownLatch(1)
            var png: ByteArray? = null
            val sink = object {
                @JavascriptInterface fun readAlbumCard(level: Int): String? = collection.read(level)
                @JavascriptInterface
                fun putAlbumCard(level: Int, encoded: String, onlyIfMissing: Boolean, observed: String): String? =
                    collection.put(level, encoded, onlyIfMissing, observed)
                @JavascriptInterface fun savePostcard(encoded: String, level: Int) {
                    if (level == 0) png = PostcardPng.decode(encoded)
                    exported.countDown()
                }
            }
            step("isolated-webview")
            onUi { WebView.setDataDirectorySuffix("postcard-album-smoke-v3") }
            val origins = setOf(origin, later)
            fun make(id: String): PostcardProbe {
                lateinit var probe: PostcardProbe
                onUi {
                    probe = PostcardProbe(id, WebView(app), origins)
                    probe.web.addJavascriptInterface(sink, "PostcardHost")
                    pages.add(probe)
                }
                return probe
            }
            val a = make("A")
            step("qa-reset", a)
            onUi {
                a.web.loadDataWithBaseURL("$origin/qa-reset", "<!doctype html><i id=qa-reset></i>", "text/html", "UTF-8", null)
            }
            await(a, "document.readyState === 'complete' && !!document.querySelector('#qa-reset')")
            requireJs(a, """(() => {
                for (const store of [localStorage, sessionStorage]) {
                    for (const key of Object.keys(store)) if (key.startsWith('perspective-postcards.')) store.removeItem(key);
                }
                return true;
            })()""")
            // Load the cold pages in sequence. Both must be fully initialized before either shutter fires.
            navigate(a, origin, 0, "first-ready")
            val b = make("B")
            navigate(b, origin, 1, "second-ready")
            step("starting-views", a)
            requireJs(a, "window.isSecureContext && $albumCount === '已收集 0 / 3'")
            requireJs(b, "window.isSecureContext && $albumCount === '已收集 0 / 3'")
            onUi { collection.register(changed) }
            step("miss-undo", a)
            requireJs(a, "document.querySelector('#shutter').click(); document.querySelector('#export').hidden")
            press(a, "ArrowLeft", 1)
            requireJs(a, "document.querySelector('#undo').click(); document.querySelector('#state').textContent.includes('已撤销')")
            step("capture-whale", a)
            press(a, "ArrowRight", 16)
            press(a, "ArrowUp", 6)
            requireJs(a, "document.querySelector('#shutter').click(); $albumCount === '已收集 1 / 3'")
            val first = checkNotNull(collection.read(0))
            checkEye(first, .82, .36)
            shots = 1
            requireJs(a, "document.querySelector('#open-album').click(); document.querySelector('#album-dialog').open && document.querySelectorAll('#album-grid button').length === 1")
            step("capture-sail", b)
            press(b, "ArrowLeft", 16)
            press(b, "ArrowDown", 10)
            requireJs(b, "document.querySelector('#shutter').click(); $albumCount === '已收集 2 / 3'")
            val second = checkNotNull(collection.read(1))
            checkEye(second, -.83, -.37)
            check(collection.read(0) == first && first != second)
            shots = 2
            step("live-album", a)
            await(a, "document.querySelector('#album-dialog')?.open && ($bothCards)")
            live = true
            navigate(a, origin, 0, "reload-first", reload = true)
            requireJs(a, "$albumCount === '已收集 2 / 3'")
            requireJs(a, "document.querySelector('#open-album').click(); $bothCards")
            reloaded = true
            navigate(b, later, 1, "change-port")
            requireJs(b, "$albumCount === '已收集 2 / 3'")
            requireJs(b, "document.querySelector('#open-album').click(); $bothCards")
            switchedPort = true
            step("import-guards", a)
            check(collection.put(1, first, true, "") == second)
            check(collection.put(3, first, false, "") == null && collection.put(0, "{}", false, "") == null)
            step("export-png", a)
            requireJs(a, "document.querySelector('#album-grid button').click(); !document.querySelector('#export').hidden")
            requireJs(a, "document.querySelector('#side').click(); document.querySelector('#side').textContent === '回到正面'")
            eval(a, "document.querySelector('#export').click()")
            check(exported.await(8, TimeUnit.SECONDS)) { "export handoff" }
            val bytes = checkNotNull(png)
            val temp = File.createTempFile("postcard-smoke-", ".png", app.cacheDir)
            try { temp.writeBytes(bytes); check(temp.readBytes().contentEquals(bytes)) } finally { temp.delete() }
            report.putString("stream", "POSTCARD_WEBVIEW_OK applicationReady=true productOrigin=true newDocumentVerified=true isolatedNativeAlbum=true sameOriginTwoWebViews=true distinctProjection=true liveOpenAlbum=true changedPortRestored=true missRejected=true normalKeys=true undo=true saved=2 album=true side=true virtualPNG=1600x1000 bytes=${bytes.size} privateFile=true reloadRestored=true staleMigrationRejected=true")
            result = Activity.RESULT_OK
        } catch (problem: Throwable) {
            val fault = generateSequence(problem) { it.cause }.last()
            val page = focused
            val snapshot = page?.let { runCatching { snapshot(it) }.getOrDefault("js=unavailable") } ?: "no-page"
            val reason = when {
                fault.message in setOf("UI assertion", "time limit", "product health", "alternate health", "main callback", "application callback", "export handoff") -> fault.message.orEmpty()
                fault.message?.contains("already been initialized", true) == true -> "WebView already initialized"
                else -> fault.javaClass.simpleName
            }
            val fail = "POSTCARD_WEBVIEW_FAIL stage=$stage win=${page?.id ?: "-"} shots=$shots live=$live reload=$reloaded port=$switchedPort $snapshot error=$reason"
            report.putString("stream", "$fail lastConsoleError=WebView ${page?.consoleError ?: "none"}")
        } finally {
            val cleanup = runCatching {
                onUi {
                    album?.unregister(changed)
                    pages.forEach { it.destroy() }
                    pages.clear()
                }
            }
            alternate?.stop()
            val cleared = runCatching { targetContext.deleteSharedPreferences(prefsName) }
            if (result == Activity.RESULT_OK && (cleanup.isFailure || cleared.isFailure)) {
                result = Activity.RESULT_CANCELED
                report.putString("stream", "POSTCARD_WEBVIEW_FAIL stage=cleanup shots=$shots live=$live reload=$reloaded port=$switchedPort")
            }
        }
        finish(result, report)
    }

    private fun onUi(action: () -> Unit) {
        val done = CountDownLatch(1)
        var problem: Throwable? = null
        Handler(Looper.getMainLooper()).post {
            try { action() } catch (t: Throwable) { problem = t } finally { done.countDown() }
        }
        check(done.await(7, TimeUnit.SECONDS)) { "main callback" }
        problem?.let { throw it }
    }

    private fun healthy(origin: String): Boolean {
        val request = URL("$origin/__health").openConnection() as HttpURLConnection
        request.connectTimeout = 3000
        request.readTimeout = 3000
        return try {
            request.responseCode == 200 && request.inputStream.bufferedReader().use { JSONObject(it.readText()).optString("app") == "dev.picospace.postcards" }
        } finally { request.disconnect() }
    }

    private fun step(name: String, page: PostcardProbe? = null) {
        stage = name
        focused = page
    }

    private fun checkEye(encoded: String, x: Double, y: Double) {
        val eye = JSONObject(encoded).getJSONArray("eye")
        check(abs(eye.getDouble(0) - x) < .001 && abs(eye.getDouble(1) - y) < .001)
    }

    private fun press(page: PostcardProbe, key: String, count: Int) {
        requireJs(page, """(() => {
            const frame = document.querySelector('#frame');
            frame.focus();
            for (let i = 0; i < $count; i++) frame.dispatchEvent(new KeyboardEvent('keydown', {key:'$key',bubbles:true}));
            return true;
        })()""")
    }

    private fun navigate(p: PostcardProbe, origin: String, level: Int, name: String, reload: Boolean = false) {
        step(name, p)
        val before = p.starts
        val url = "$origin/?level=$level"
        // An old document can still answer evaluateJavascript immediately after WebView.loadUrl/reload.
        if (before > 0) requireJs(p, "window.__postcardOldDocument = true")
        onUi { if (reload) p.web.reload() else p.web.loadUrl(url) }
        val nameExpected = listOf("鲸落湾", "橘帆港", "苔原谷")[level]
        await(p, """!window.__postcardOldDocument && location.href === '$url' &&
            document.readyState === 'complete' && document.querySelector('#levels')?.options.length === 3 &&
            document.querySelector('#location')?.textContent === '$nameExpected'""", afterStart = before)
    }

    private fun await(page: PostcardProbe, expression: String, afterStart: Int = -1) {
        focused = page
        val deadline = SystemClock.elapsedRealtime() + 24_000
        do {
            if (page.starts > afterStart && eval(page, expression, 1500) == "true") return
            SystemClock.sleep(120)
        } while (SystemClock.elapsedRealtime() < deadline)
        error("time limit")
    }

    private fun requireJs(page: PostcardProbe, expression: String) {
        focused = page
        check(eval(page, expression) == "true") { "UI assertion" }
    }

    private fun eval(page: PostcardProbe, expression: String, timeoutMs: Long = 3500): String {
        val latch = CountDownLatch(1)
        var value = "no-callback"
        onUi { page.web.evaluateJavascript(expression) { value = it ?: "null"; latch.countDown() } }
        return if (latch.await(timeoutMs, TimeUnit.MILLISECONDS)) value else "no-callback"
    }

    private fun snapshot(p: PostcardProbe): String {
        val raw = eval(p, """(() => {
            const el = s => document.querySelector(s), count = el('#album')?.textContent.match(/[0-3]/);
            const place=['鲸落湾','橘帆港','苔原谷'].indexOf(el('#location')?.textContent);
            return {ready:document.readyState, vis:document.visibilityState, scene:place, album:count?count[0]:'-',
              levels:el('#levels')?.options.length??0, dialog:el('#album-dialog')?.open?1:0, prior:window.__postcardOldDocument?1:0,
              native:typeof window.PostcardHost?.readAlbumCard==='function'?1:0};
        })()""", 1600)
        val j = runCatching { JSONObject(raw) }.getOrNull()
        var view = "?"
        onUi { view = "${p.web.visibility}/${p.web.windowVisibility}/${if(p.web.isAttachedToWindow) 1 else 0}" }
        return "path=${p.path} nav=${p.starts}/${p.finishes} ready=${j?.optString("ready") ?: "-"} vis=${j?.optString("vis") ?: "-"}/$view scene=${j?.optInt("scene") ?: -1} levels=${j?.optInt("levels") ?: 0} album=${j?.optString("album") ?: "-"} dlg=${j?.optInt("dialog") ?: 0} old=${j?.optInt("prior") ?: 0} bridge=${j?.optInt("native") ?: 0} net=${p.resourceError}"
    }
}

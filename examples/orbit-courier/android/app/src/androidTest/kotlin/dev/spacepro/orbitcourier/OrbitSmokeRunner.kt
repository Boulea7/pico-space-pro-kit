package dev.spacepro.orbitcourier

import android.app.Activity
import android.app.Instrumentation
import android.os.Bundle
import android.os.SystemClock
import android.view.View
import android.webkit.WebView
import org.json.JSONObject
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/** Loads the actual packaged entry on the headset's WebView, without opening any activity. */
class OrbitSmokeRunner : Instrumentation() {
    override fun onCreate(arguments: Bundle?) {
        super.onCreate(arguments)
        start()
    }

    override fun onStart() {
        val report = Bundle()
        var page: WebView? = null
        var code = Activity.RESULT_CANCELED
        val app = targetContext.applicationContext as CourierApplication
        // Isolate fixture state from a player's saved route and attempts.
        app.newServer(0).use { host ->
            try {
                runOnMainSync {
                    page = WebView(targetContext).apply {
                        settings.javaScriptEnabled = true
                        settings.domStorageEnabled = true
                        settings.allowFileAccess = false
                        settings.allowContentAccess = false
                        val width = View.MeasureSpec.makeMeasureSpec(1000, View.MeasureSpec.EXACTLY)
                        val height = View.MeasureSpec.makeMeasureSpec(700, View.MeasureSpec.EXACTLY)
                        measure(width, height)
                        layout(0, 0, 1000, 700)
                        loadUrl("${host.origin}/")
                    }
                }
                val game = requireNotNull(page)
                val deadline = SystemClock.elapsedRealtime() + 15000
                var initialized = false
                while (SystemClock.elapsedRealtime() < deadline && !initialized) {
                    initialized = evaluate(game, "Boolean(window.OrbitGame && document.querySelector('#board') && document.querySelector('#primary'))") == "true"
                    if (!initialized) SystemClock.sleep(120)
                }
                check(initialized) { "Packaged web game did not initialize" }
                val ready = JSONObject(evaluate(game, "window.OrbitGame.state()"))
                check(ready.getString("phase") == "ready")
                check(evaluate(game, "window.isSecureContext") == "true")
                val phase = evaluate(game, "document.querySelector('#primary').click(); window.OrbitGame.state().phase")
                check(phase == "\"flight\"") { "Normal launch button returned $phase" }
                val paused = evaluate(game, "window.OrbitGame.suspend(); window.OrbitGame.state().phase")
                check(paused == "\"paused\"") { "Pause returned $paused" }
                val spatialBase = android.net.Uri.parse("${host.origin}/")
                val ordinary = spatialLaunchUri(spatialBase, """{"route":2,"angle":-15,"speed":112}""")
                check(ordinary.fragment == null)
                val target = spatialLaunchUri(spatialBase, """{"route":2,"angle":-15,"speed":112,"challengeCode":"OC1.3.-6.110.743.J4","ignored":"private history"}""")
                check(target.queryParameterNames == setOf("route", "angle", "speed", "xr"))
                check(target.encodedFragment == "challenge=OC1.3.-6.110.743.J4")
                check(spatialLaunchUri(spatialBase, """{"route":1,"challengeCode":"OC1.3.-6.110.743.J4"}""").fragment == null)
                check(spatialLaunchUri(spatialBase, """{"route":2,"angle":0,"speed":999}""").getQueryParameter("angle") == null)
                runOnMainSync { game.loadUrl(target.toString()) }
                val handoffDeadline = SystemClock.elapsedRealtime() + 10000
                var resumedAim = false
                while (!resumedAim && SystemClock.elapsedRealtime() < handoffDeadline) {
                    resumedAim = evaluate(game,
                        "Boolean(location.search.includes('xr=1') && window.OrbitGame?.state()?.route===2 && window.OrbitGame.state().angle===-15 && window.OrbitGame.state().speed===112 && window.OrbitGame.state().challengeTick===743 && window.OrbitGame.state().bestTick===0)") == "true"
                    if (!resumedAim) SystemClock.sleep(100)
                }
                check(resumedAim) { "Selected route, current aim and friend target did not survive the browser handoff" }
                val spatial = frameworkBrowserAvailable()
                report.putString("stream", "BUNDLED_WEBVIEW_OK secureOrigin=true normalButton=flight nativePause=paused handoffRoute=2 handoffAngle=-15 handoffSpeed=112 friendTarget=743 localBest=0 spatialBrowserInstalled=$spatial")
                code = Activity.RESULT_OK
            } catch (e: Exception) {
                report.putString("stream", "FAIL ${e.javaClass.simpleName} ${e.message}")
            } finally {
                runOnMainSync { page?.destroy() }
            }
        }
        finish(code, report)
    }

    private fun evaluate(view: WebView, expression: String): String {
        val latch = CountDownLatch(1)
        var result = "null"
        runOnMainSync { view.evaluateJavascript(expression) { result = it; latch.countDown() } }
        check(latch.await(3, TimeUnit.SECONDS)) { "No JavaScript result" }
        return result
    }

    private fun frameworkBrowserAvailable(): Boolean =
        listOf("com.picoxr.browser", "com.pico.browser").any { name ->
            val intent = android.content.Intent(android.content.Intent.ACTION_VIEW, android.net.Uri.parse("http://127.0.0.1/")).setPackage(name)
            targetContext.packageManager.resolveActivity(intent, 0) != null
        }
}

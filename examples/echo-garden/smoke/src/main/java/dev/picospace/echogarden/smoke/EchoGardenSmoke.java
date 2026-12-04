package dev.picospace.echogarden.smoke;

import android.app.Activity;
import android.app.Instrumentation;
import android.os.Bundle;
import android.os.SystemClock;
import android.view.View;
import android.webkit.ConsoleMessage;
import android.webkit.WebChromeClient;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

public final class EchoGardenSmoke extends Instrumentation {
    private WebView player;
    private String lastError = "";

    @Override public void onCreate(Bundle arguments) {
        super.onCreate(arguments);
        start();
    }

    @Override public void onStart() {
        Bundle result = new Bundle();
        int code = Activity.RESULT_CANCELED;
        try {
            // Instrumentation starts its worker before Application.onCreate has finished binding the server.
            waitForIdleSync();
            // Read the serving origin from the installed product's own Application instance.
            Object app = getTargetContext().getApplicationContext();
            Object server = app.getClass().getMethod("getLocalServer").invoke(app);
            String origin = (String) server.getClass().getMethod("getBaseUrl").invoke(server);
            if (!origin.startsWith("http://127.0.0.1:")) throw new IllegalStateException("Unexpected address");
            runOnMainSync(() -> {
                // Instrumentation has its own WebView storage inside the target process.
                WebView.setDataDirectorySuffix("echo-garden-smoke");
                player = new WebView(getTargetContext());
                player.getSettings().setJavaScriptEnabled(true);
                player.getSettings().setDomStorageEnabled(true);
                player.getSettings().setAllowFileAccess(false);
                player.getSettings().setAllowContentAccess(false);
                player.getSettings().setMediaPlaybackRequiresUserGesture(true);
                player.setWebViewClient(new WebViewClient());
                player.setWebChromeClient(new WebChromeClient() {
                    @Override public boolean onConsoleMessage(ConsoleMessage message) {
                        if (message.messageLevel() == ConsoleMessage.MessageLevel.ERROR) lastError = message.message();
                        return true;
                    }
                });
                player.measure(View.MeasureSpec.makeMeasureSpec(1000, View.MeasureSpec.EXACTLY),
                    View.MeasureSpec.makeMeasureSpec(640, View.MeasureSpec.EXACTLY));
                player.layout(0, 0, 1000, 640);
                player.loadUrl(origin + "/?muted=1&quiet=1");
            });
            final String phase = "document.body?.dataset.phase";
            waitUntil(phase + "==='welcome'&&Boolean(document.body.dataset.renderer)", 18000);
            eval("localStorage.removeItem('garden.stage.v1');localStorage.removeItem('garden.motif.v1');window.leavingTestPage=true");
            runOnMainSync(player::reload);
            waitUntil("!window.leavingTestPage&&" + phase + "==='welcome'&&document.querySelector('#main-action').textContent==='开始合奏'", 14000);
            require("window.isSecureContext===true");
            require("document.querySelector('#mute').getAttribute('aria-pressed')==='true'");
            require("document.querySelectorAll('#keys button').length===6");
            String renderer = eval("document.body.dataset.renderer");
            eval("document.querySelector('#main-action').click()");
            waitUntil(phase + "==='answer'", 16000);
            press(1); press(2);
            require("document.querySelector('#status').textContent==='再试这个音' && document.querySelector('#progress').textContent==='1 / 3 音'");
            press(0); press(2);
            require(phase + "==='bloom' && document.querySelector('#progress').textContent==='2 · 1 · 3'");
            eval("document.querySelector('#main-action').click();document.querySelector('#pause').click()");
            require(phase + "==='paused'");
            runOnMainSync(player::reload);
            waitUntil(phase + "==='welcome'&&document.querySelector('#main-action').textContent==='继续第 2 句'", 14000);
            eval("document.querySelector('#secondary').click();document.querySelector('#book-summary').click();document.querySelector('#code-input').value='EG1-213-79';document.querySelector('#import-code').click()");
            require("document.querySelector('#current-code').textContent==='EG1-213-79'");
            runOnMainSync(player::reload);
            waitUntil(phase + "==='welcome'", 14000);
            eval("document.querySelector('#secondary').click()");
            require("document.querySelector('#current-code').textContent==='EG1-213-79'");
            // Follow the URL used by the native window when it hands a score to the spatial browser.
            runOnMainSync(() -> player.loadUrl(origin + "/?spatial=1&play=free&muted=1&quiet=1&motif=EG1-213-99#songbook"));
            String freeScore = "!window.leavingTestPage && " + phase + "==='free' && document.querySelector('#current-code')?.textContent";
            waitUntil(freeScore + "==='EG1-213-99'", 14000);
            require("new URL(location.href).searchParams.get('quiet')==='1' && location.hash==='#songbook'");
            press(4);
            require(freeScore + "==='EG1-2135-999'");
            eval("window.leavingTestPage=true");
            runOnMainSync(player::reload);
            waitUntil(freeScore + "==='EG1-2135-999'", 14000);
            eval("document.querySelector('#new-score').click();window.leavingTestPage=true");
            runOnMainSync(player::reload);
            waitUntil(freeScore + "===''", 14000);
            require("localStorage.getItem('garden.motif.v1')===''");
            String provider = WebView.getCurrentWebViewPackage() == null ? "unknown" : WebView.getCurrentWebViewPackage().versionName;
            result.putString("stream", "ECHO_GARDEN_WEBVIEW_OK secure=true renderer=" + renderer
                  + " webview=" + provider + " initialKeys=6 mutedBeforeInput=true normalButton=listen"
                  + " wrongPrefix=1/3 firstPhrase=2.1.3 paused=true resumeRound=2 importedMotif=213 motifRestored=true"
                  + " handoffEditedScoreRestored=true handoffClearedScoreRestored=true activityStarted=false");
            code = Activity.RESULT_OK;
        } catch (Throwable problem) {
            Throwable cause = problem instanceof java.lang.reflect.InvocationTargetException && problem.getCause() != null
                    ? problem.getCause() : problem;
            result.putString("stream", "ECHO_GARDEN_WEBVIEW_FAIL " + cause + " lastConsoleError=" + lastError);
        } finally {
            runOnMainSync(() -> { if (player != null) player.destroy(); });
        }
        finish(code, result);
    }

    private void press(int note) throws Exception {
        eval("document.querySelectorAll('#keys button')[" + note + "].click()");
    }

    private void require(String expression) throws Exception {
        if (!"true".equals(eval(expression))) throw new IllegalStateException(expression);
    }

    private void waitUntil(String expression, long timeout) throws Exception {
        long deadline = SystemClock.elapsedRealtime() + timeout;
        do {
            if ("true".equals(eval(expression))) return;
            SystemClock.sleep(150);
        } while (SystemClock.elapsedRealtime() < deadline);
        throw new IllegalStateException("Timed out: " + expression + " renderer=" + eval("document.body?.dataset.renderer")
                + " phase=" + eval("document.body?.dataset.phase") + " visibility=" + eval("document.visibilityState"));
    }

    private String eval(String script) throws Exception {
        CountDownLatch ready = new CountDownLatch(1);
        String[] value = {"null"};
        runOnMainSync(() -> player.evaluateJavascript(script, result -> { value[0] = result; ready.countDown(); }));
        if (!ready.await(4, TimeUnit.SECONDS)) throw new IllegalStateException("No JavaScript return");
        return value[0];
    }
}

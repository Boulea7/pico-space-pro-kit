package dev.picospace.postcards

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.content.SharedPreferences
import android.graphics.Color
import android.net.Uri
import android.os.Bundle
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Toast

class MainActivity : Activity() {
    private lateinit var player: WebView
    private val origin get() = (application as PostcardApp).localServer.baseUrl
    private val album get() = (application as PostcardApp).album
    private val albumChanged = SharedPreferences.OnSharedPreferenceChangeListener { _, _ -> refreshAlbum() }
    private var pendingImage: ByteArray? = null
    private val imageRequest = 41

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        player = WebView(this).apply {
            setBackgroundColor(Color.rgb(248, 249, 245))
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.allowFileAccess = false
            settings.allowContentAccess = false
            addJavascriptInterface(PostcardBridge(), "PostcardHost")
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    return request.url.scheme != "http" || request.url.encodedAuthority != Uri.parse(origin).encodedAuthority
                }
            }
            loadUrl("$origin/")
        }
        setContentView(player)
        album.register(albumChanged)
    }

    private fun refreshAlbum() {
        if (::player.isInitialized && !isDestroyed) {
            player.evaluateJavascript("window.dispatchEvent(new Event('postcard:album-changed'))", null)
        }
    }

    inner class PostcardBridge {
        @JavascriptInterface fun readAlbumCard(level: Int): String? = album.read(level)

        @JavascriptInterface
        fun putAlbumCard(level: Int, encoded: String, onlyIfMissing: Boolean, observed: String): String? =
            album.put(level, encoded, onlyIfMissing, observed)

        @JavascriptInterface fun openInBrowser(level: Int) {
            runOnUiThread {
                val view = Intent(Intent.ACTION_VIEW, Uri.parse("$origin/?level=${level.coerceIn(0, 2)}"))
                val name = listOf("com.picoxr.browser", "com.pvr.picobrowser", "com.pico.browser").firstOrNull {
                    Intent(view).setPackage(it).resolveActivity(packageManager) != null
                }
                if (name != null) view.setPackage(name)
                try { startActivity(view) } catch (_: ActivityNotFoundException) {
                    Toast.makeText(this@MainActivity, "未找到可用浏览器，窗口内可继续取景。", Toast.LENGTH_LONG).show()
                }
            }
        }
        @JavascriptInterface fun savePostcard(encoded: String, level: Int) {
            if (level !in 0..2) return
            val bytes = PostcardPng.decode(encoded) ?: return
            runOnUiThread {
                if (pendingImage != null) return@runOnUiThread
                pendingImage = bytes
                val names = listOf("鲸落湾", "橘帆港", "苔原谷")
                val intent = Intent(Intent.ACTION_CREATE_DOCUMENT).apply {
                    type = "image/png"
                    addCategory(Intent.CATEGORY_OPENABLE)
                    putExtra(Intent.EXTRA_TITLE, "借景邮票-${names[level]}.png")
                }
                try { startActivityForResult(intent, imageRequest) } catch (_: ActivityNotFoundException) {
                    pendingImage = null
                    Toast.makeText(this@MainActivity, "当前系统没有可用的文件保存器。", Toast.LENGTH_LONG).show()
                }
            }
        }
    }

    @Deprecated("Activity API")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != imageRequest) return
        val bytes = pendingImage
        pendingImage = null
        val uri = data?.data
        if (resultCode != RESULT_OK || uri == null || bytes == null) return
        val saved = runCatching {
            requireNotNull(contentResolver.openOutputStream(uri)).use { it.write(bytes) }
        }.isSuccess
        Toast.makeText(this, if (saved) "明信片已保存。" else "保存失败，可重新导出。", Toast.LENGTH_SHORT).show()
    }

    override fun onPause() { super.onPause(); player.onPause() }
    override fun onResume() {
        super.onResume()
        player.onResume()
        refreshAlbum()
    }
    override fun onDestroy() {
        album.unregister(albumChanged)
        pendingImage = null
        player.removeJavascriptInterface("PostcardHost")
        player.destroy()
        super.onDestroy()
    }
}

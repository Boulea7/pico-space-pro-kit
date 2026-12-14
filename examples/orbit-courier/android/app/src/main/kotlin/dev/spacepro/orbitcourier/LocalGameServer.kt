package dev.spacepro.orbitcourier

import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.net.SocketException
import java.net.URLDecoder
import java.util.concurrent.ArrayBlockingQueue
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.ThreadPoolExecutor
import java.util.concurrent.TimeUnit

/** Serves only the game's bundled files. An explicit loopback origin also works in PICO Browser. */
internal class LocalGameServer(preferredPort: Int, private val openAsset: (String) -> InputStream?) : AutoCloseable {
    private val socket = InetAddress.getByName("127.0.0.1").let { loopback ->
        try {
            ServerSocket(preferredPort, 12, loopback)
        } catch (_: java.net.BindException) {
            ServerSocket(0, 12, loopback)
        }
    }
    val port: Int = socket.localPort
    val origin = "http://127.0.0.1:$port"
    private val workers = ThreadPoolExecutor(2, 4, 15, TimeUnit.SECONDS, ArrayBlockingQueue<Runnable>(12),
        { job -> Thread(job, "orbit-assets").apply { isDaemon = true } })

    init {
        Thread(::acceptRequests, "orbit-loopback").apply { isDaemon = true; start() }
    }

    private fun acceptRequests() {
        while (!socket.isClosed) {
            val client = try { socket.accept() } catch (_: SocketException) { return }
            try {
                workers.execute { client.use { try { respond(it) } catch (_: IOException) { /* the browser navigated away */ } } }
            } catch (_: RejectedExecutionException) {
                client.close()
            }
        }
    }

    private fun respond(client: Socket) {
        client.soTimeout = 2500
        val input = client.getInputStream().buffered()
        // Bound the entire header, including the first line, before decoding any of it.
        val header = StringBuilder()
        while (header.length < 8192) {
            val byte = input.read()
            if (byte == -1) return
            header.append(byte.toChar())
            if (byte == 10 && header.endsWith("\r\n\r\n")) break
        }
        if (!header.endsWith("\r\n\r\n")) return
        val lines = header.toString().split("\r\n")
        val request = lines.first().split(' ')
        val method = request.first()
        val headOnly = method == "HEAD"
        val host = lines.drop(1).firstOrNull { it.startsWith("Host:", ignoreCase = true) }
            ?.substringAfter(':')?.trim()
        val target = request.getOrNull(1)?.let(::assetPath)
        val stream = if ((method == "GET" || headOnly) && host == "127.0.0.1:$port" && target != null) openAsset(target) else null
        val status = when {
            method != "GET" && !headOnly -> "405 Method Not Allowed"
            host != "127.0.0.1:$port" || target == null -> "400 Bad Request"
            stream == null -> "404 Not Found"
            else -> "200 OK"
        }
        stream.use {
            val out = client.getOutputStream().buffered()
            val response = buildString {
                append("HTTP/1.1 ").append(status).append("\r\n")
                append("Connection: close\r\nX-Content-Type-Options: nosniff\r\n")
                append("Cache-Control: no-cache\r\n")
                // No third-party frames or scripts can call the Android bridge.
                append("Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; frame-src 'none'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'\r\n")
                append("Content-Type: ").append(mimeType(target.orEmpty())).append("\r\n\r\n")
            }
            out.write(response.toByteArray(Charsets.US_ASCII))
            if (!headOnly && it != null) it.copyTo(out)
            out.flush()
        }
    }

    override fun close() {
        socket.close()
        workers.shutdownNow()
    }

    companion object {
        internal fun assetPath(target: String): String? {
            if (!target.startsWith('/') || target.startsWith("//")) return null
            val decoded = try {
                URLDecoder.decode(target.substringBefore('?').drop(1).replace("+", "%2B"), "UTF-8")
            } catch (_: IllegalArgumentException) { return null }
            if (decoded.isEmpty()) return "index.html"
            if (decoded.any { it < ' ' || it == '\\' }) return null
            if (decoded.split('/').any { it.isEmpty() || it == "." || it == ".." }) return null
            return decoded
        }

        private fun mimeType(path: String) = when (path.substringAfterLast('.').lowercase()) {
            "html" -> "text/html; charset=utf-8"
            "js", "mjs" -> "application/javascript; charset=utf-8"
            "css" -> "text/css; charset=utf-8"
            "svg" -> "image/svg+xml"
            "json", "gltf" -> "application/json"
            "glb" -> "model/gltf-binary"
            "png", "webp", "avif" -> "image/" + path.substringAfterLast('.').lowercase()
            "jpg", "jpeg" -> "image/jpeg"
            "mp3" -> "audio/mpeg"
            "ogg" -> "audio/ogg"
            "wav" -> "audio/wav"
            "woff2" -> "font/woff2"
            "wasm" -> "application/wasm"
            else -> "application/octet-stream"
        }
    }
}

package dev.spacepro.orbitcourier

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.HttpURLConnection
import java.net.URL

class LocalGameServerTest {
    @Test fun onlyPathsInsideTheBundledGameAreAccepted() {
        assertEquals("index.html", LocalGameServer.assetPath("/?route=2&xr=1"))
        assertEquals("assets/world+1.png", LocalGameServer.assetPath("/assets/world+1.png"))
        assertNull(LocalGameServer.assetPath("/%2e%2e/private"))
        assertNull(LocalGameServer.assetPath("//other/path"))
        assertNull(LocalGameServer.assetPath("file:///tmp/x"))
        assertNull(LocalGameServer.assetPath("/assets%5cx"))
    }

    @Test fun gameAndMissingAssetsRemainDistinctWhenTwoProcessesPreferOnePort() {
        LocalGameServer(0) { path -> "an orbit".byteInputStream().takeIf { path == "index.html" } }.use { primary ->
            LocalGameServer(primary.port) { null }.use { other ->
                assertTrue(primary.port != other.port)
                val page = URL(primary.origin + "/?route=2").openConnection() as HttpURLConnection
                assertEquals(200, page.responseCode)
                assertEquals("an orbit", page.inputStream.bufferedReader().use { it.readText() })
                assertTrue(page.getHeaderField("Content-Security-Policy").contains("frame-src 'none'"))
                val missing = URL(primary.origin + "/unknown").openConnection() as HttpURLConnection
                assertEquals(404, missing.responseCode)
                val head = URL(primary.origin + "/").openConnection() as HttpURLConnection
                head.requestMethod = "HEAD"
                assertEquals(200, head.responseCode)
                assertEquals(-1, head.inputStream.use { it.read() })
            }
        }
    }
}

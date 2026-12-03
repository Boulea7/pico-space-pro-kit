package dev.spacepro.tracing

import android.app.Application
import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.Color
import android.graphics.ImageDecoder
import android.net.Uri
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.runner.AndroidJUnitRunner
import dev.spacepro.measure.SurfaceHit
import dev.spacepro.measure.V3
import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** Replace the application so this test never registers a spatial window or starts tracking. */
class QuietTestRunner : AndroidJUnitRunner() {
    override fun newApplication(cl: ClassLoader, className: String, context: Context): Application =
        super.newApplication(cl, Application::class.java.name, context)
}

@RunWith(AndroidJUnit4::class)
class TracingDeviceTest {
    @Test
    fun checksReferenceAndTenCentimetresWithoutOpeningAWindow() {
        val context = InstrumentationRegistry.getInstrumentation().targetContext
        assertEquals(Application::class.java, context.applicationContext.javaClass)
        val sample = bundledReference(context).bitmap
        val pixels = IntArray(sample.width * sample.height)
        sample.getPixels(pixels, 0, sample.width, 0, 0, sample.width, sample.height)
        assertTrue(pixels.any { Color.alpha(it) > 200 })
        assertTrue(pixels.any { Color.alpha(it) == 0 })

        val input = Bitmap.createBitmap(3072, 128, Bitmap.Config.ARGB_8888)
        input.setPixel(0, 0, Color.GREEN)
        val png = ByteArrayOutputStream().use { stream ->
            assertTrue(input.compress(Bitmap.CompressFormat.PNG, 100, stream))
            stream.toByteArray()
        }
        val decoded = decodeReferenceBitmap(ImageDecoder.createSource(ByteBuffer.wrap(png)))
        assertEquals(2048, decoded.width)
        assertEquals(85, decoded.height)
        assertFalse(decoded.isMutable)
        val open = Intent(Intent.ACTION_VIEW).setPackage(context.packageName)
            .setDataAndType(Uri.parse("content://example.invalid/fixture.png"), "image/png")
        assertNotNull(open.resolveActivity(context.packageManager))
        val shared = Intent(Intent.ACTION_SEND).setType("image/jpeg").setPackage(context.packageName)
        assertNotNull(shared.resolveActivity(context.packageManager))

        fun hit(x: Float, y: Float) = SurfaceHit("fixture", V3(x, y, -1f), 1f)
        val registration = PaperRegistration().add(hit(0f, .1f)).add(hit(.1f, .1f)).add(hit(0f, 0f))
        val frame = requireNotNull(registration.frame)
        assertEquals(.1f, frame.width, .00001f)
        assertEquals(.1f, frame.height, .00001f)
        assertEquals(1f, frame.normal.z, .00001f)
    }
}

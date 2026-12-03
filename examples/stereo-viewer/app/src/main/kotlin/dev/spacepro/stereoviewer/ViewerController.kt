package dev.spacepro.stereoviewer

import android.content.Context
import android.graphics.Bitmap
import android.net.Uri
import android.os.Handler
import android.os.HandlerThread
import android.os.Looper
import android.os.SystemClock
import android.provider.OpenableColumns
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.util.concurrent.CancellationException
import kotlin.math.abs
import kotlin.math.max

enum class DepthMode { QUICK, MODEL, MAP }

/** Owns one decoder and one inference session on a serial worker. The UI accepts at most one frame at a time. */
class ViewerController(private val context: Context) {
    var frame by mutableStateOf<Bitmap?>(null); private set
    var title by mutableStateOf(""); private set
    var loading by mutableStateOf(false); private set
    var error by mutableStateOf<String?>(null); private set
    var isVideo by mutableStateOf(false); private set
    var playing by mutableStateOf(false); private set
    var positionMs by mutableStateOf(0L); private set
    var durationMs by mutableStateOf(0L); private set
    var fps by mutableStateOf(0f); private set
    var strength by mutableStateOf(.45f); private set
    var swapped by mutableStateOf(false); private set
    var depthMode by mutableStateOf(DepthMode.QUICK); private set
    val modelAvailable = context.assets.list("")?.contains("midas_small_256_fp16.tflite") == true
    var hasMap by mutableStateOf(false); private set
    var previewPair by mutableStateOf(false); private set
    private var host: ViewerActivity? = null
    private var visible = false
    private var ready = false
    private var selectedUri: Uri? = null
    private var anchorMs = 0L
    private var anchorTime = 0L
    private var lastDelivery = 0L
    private val main = Handler(Looper.getMainLooper())
    private val worker = Handler(HandlerThread("stereo-frames").apply { start() }.looper)
    @Volatile private var sourceVersion = 0
    @Volatile private var frameVersion = 0
    private val nextFrame = Runnable { render() }
    // Only the worker touches the decoder, grayscale map or inference runtime.
    private var media: MediaInput? = null
    private var externalMap: Bitmap? = null
    private var model: MonocularDepth? = null
    private var depthAtMs = Long.MIN_VALUE
    private var lastDepth: FloatArray? = null

    fun attach(activity: ViewerActivity) { host = activity }

    fun resume(activity: ViewerActivity) {
        if (host !== activity) return
        visible = true
        anchorTime = SystemClock.elapsedRealtime()
        if (selectedUri == null) useSample(false) else render()
    }

    fun pause(activity: ViewerActivity) {
        if (host !== activity) return
        anchorMs = mediaTime()
        visible = false
        invalidateFrames()
    }

    fun detach(activity: ViewerActivity) {
        if (host !== activity) return
        host = null
        if (!activity.isFinishing) return
        sourceVersion++
        invalidateFrames()
        ready = false
        selectedUri = null
        playing = false
        frame = null
        worker.post {
            media?.close()
            media = null
            externalMap?.recycle()
            externalMap = null
            model?.close()
            model = null
            lastDepth = null
        }
    }

    private fun text(zh: String, en: String) =
        if (context.resources.configuration.locales[0].language == "zh") zh else en

    fun chooseMedia() = picker { it.pickMedia() }
    fun chooseMap() = picker { if (!isVideo && ready) it.pickDepth() }
    private fun picker(action: (ViewerActivity) -> Unit) {
        val activity = host ?: return
        try { action(activity) } catch (_: android.content.ActivityNotFoundException) {
            error = text("系统文件选择器暂不可用。", "The system file picker is unavailable.")
        }
    }

    fun useSample(video: Boolean) {
        val asset = if (video) "sample_motion" else "sample_photo"
        val name = if (video) text("光影习作", "Light study") else text("沙丘", "Mesquite dunes")
        open(Uri.parse("android.resource://${context.packageName}/raw/$asset"), video, name)
    }

    fun open(uri: Uri, videoHint: Boolean? = null, displayName: String? = null) {
        val version = ++sourceVersion
        invalidateFrames()
        selectedUri = uri
        ready = false
        loading = true
        error = null
        frame = null
        playing = false
        isVideo = false
        positionMs = 0L
        durationMs = 0L
        hasMap = false
        depthMode = if (depthMode == DepthMode.MAP) DepthMode.QUICK else depthMode
        title = displayName.orEmpty()
        worker.post {
            media?.close()
            media = null
            externalMap?.recycle()
            externalMap = null
            lastDepth = null
            depthAtMs = Long.MIN_VALUE
            if (version != sourceVersion) return@post
            try {
                val source = openMedia(context, uri, videoHint)
                media = source
                val fileTitle = displayName ?: fileName(uri) ?: text("所选文件", "Selected file")
                main.post {
                    if (version == sourceVersion) {
                        ready = true
                        loading = false
                        title = fileTitle
                        isVideo = source.video
                        durationMs = source.durationMs
                        playing = isVideo
                        positionMs = 0L
                        anchorMs = 0L
                        anchorTime = SystemClock.elapsedRealtime()
                        render()
                    }
                }
            } catch (_: Exception) {
                main.post {
                    if (version == sourceVersion) {
                        loading = false
                        error = text("无法打开此文件。请选择可读取的照片或系统支持的视频。", "Choose a readable image or a video supported by the device.")
                    }
                }
            }
        }
    }

    private fun fileName(uri: Uri): String? = try {
        context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use {
            if (it.moveToFirst()) it.getString(0) else null
        }
    } catch (_: Exception) { null }

    fun openMap(uri: Uri) {
        if (!ready || isVideo) return
        val version = sourceVersion
        worker.post {
            if (version != sourceVersion) return@post
            try {
                val current = media ?: return@post
                openMedia(context, uri, false).use { source ->
                    val relativeAspect = (source.width.toDouble() / source.height) / (current.width.toDouble() / current.height)
                    require(abs(1.0 - relativeAspect) <= .02)
                    val map = source.frame(0L, PHOTO_EDGE)
                    externalMap?.recycle()
                    externalMap = map
                }
                main.post {
                    if (version == sourceVersion) {
                        error = null
                        hasMap = true
                        selectDepthMode(DepthMode.MAP)
                    }
                }
            } catch (_: Exception) {
                main.post {
                    if (version == sourceVersion) error = text("请选与照片宽高比相同的灰度图，近处为白色。", "Choose a matching-aspect grayscale depth image, with near objects in white.")
                }
            }
        }
    }

    fun clearMap() {
        hasMap = false
        worker.post { externalMap?.recycle(); externalMap = null }
        if (depthMode == DepthMode.MAP) selectDepthMode(DepthMode.QUICK)
    }

    fun selectDepthMode(value: DepthMode) {
        if ((value == DepthMode.MODEL && !modelAvailable) || (value == DepthMode.MAP && !hasMap)) return
        error = null
        depthMode = value
        updateFrame()
    }
    fun setDepthStrength(value: Float) { strength = value.coerceIn(0f, 1f); updateFrame() }
    fun swapEyes() { swapped = !swapped; updateFrame() }
    fun togglePreviewPair() { previewPair = !previewPair }

    fun togglePlay() {
        if (!ready || !isVideo) return
        anchorMs = if (!playing && positionMs >= durationMs) 0L else positionMs
        anchorTime = SystemClock.elapsedRealtime()
        playing = !playing
        updateFrame()
    }

    fun seek(positionMs: Long) {
        if (!ready || !isVideo) return
        anchorMs = positionMs.coerceIn(0L, durationMs)
        anchorTime = SystemClock.elapsedRealtime()
        worker.post { lastDepth = null }
        updateFrame()
    }

    private fun mediaTime(): Long {
        if (!isVideo) return 0
        val elapsed = if (visible && playing) SystemClock.elapsedRealtime() - anchorTime else 0L
        return (anchorMs + elapsed).coerceIn(0, durationMs)
    }

    private fun invalidateFrames() {
        frameVersion++
        main.removeCallbacks(nextFrame)
        lastDelivery = 0
        fps = 0f
    }

    private fun updateFrame() { invalidateFrames(); render() }

    private fun render() {
        if (!ready || !visible) return
        val version = ++frameVersion
        val time = mediaTime()
        val mode = depthMode
        val scale = strength
        val swap = swapped
        val started = SystemClock.elapsedRealtime()
        worker.post {
            if (version != frameVersion) return@post
            val source = media ?: return@post
            try {
                val input = source.frame(time, if (source.video) VIDEO_EDGE else PHOTO_EDGE)
                val result = try {
                    val w = input.width
                    val h = input.height
                    val pixels = IntArray(w * h)
                    input.getPixels(pixels, 0, w, 0, 0, w, h)
                    val depth = if (scale <= 0f) null else when (mode) {
                        DepthMode.QUICK -> null
                        DepthMode.MAP -> grayscale(externalMap ?: error("No depth image"), w, h)
                        DepthMode.MODEL -> inferredDepth(input, time)
                    }
                    if (version != frameVersion) throw CancellationException()
                    val pair = StereoConverter.convert(pixels, w, h, scale, swap, depth)
                    Bitmap.createBitmap(pair, 2 * w, h, Bitmap.Config.ARGB_8888)
                } finally {
                    input.recycle()
                }
                main.post {
                    // The SDK may still use the previously presented bitmap. Only recycle unpublished frames.
                    if (version != frameVersion || !visible) result.recycle()
                    else {
                        frame = result
                        positionMs = time
                        val now = SystemClock.elapsedRealtime()
                        if (lastDelivery > 0 && playing) {
                            val rate = 1000f / max(1L, now - lastDelivery)
                            fps = if (fps == 0f) rate else .75f * fps + .25f * rate
                        }
                        lastDelivery = now
                        if (playing && time < durationMs) main.postDelayed(nextFrame, (42 - (now - started)).coerceAtLeast(1))
                        else if (time >= durationMs) playing = false
                    }
                }
            } catch (_: CancellationException) {
                // Source, settings or lifecycle changed while decoding.
            } catch (_: Exception) {
                main.post {
                    if (version == frameVersion) {
                        playing = false
                        error = when (mode) {
                            DepthMode.MODEL -> text("设备未完成模型推理。可以切换至快速模式。", "Model inference failed on this device. Try Fast mode.")
                            else -> text("无法读取这一帧。请重新选择文件。", "This frame could not be decoded. Reopen the file.")
                        }
                    }
                }
            }
        }
    }

    private fun inferredDepth(input: Bitmap, time: Long): FloatArray {
        val cached = lastDepth
        // Reuse a nearby video depth estimate; every output still samples the current color frame.
        if (cached != null && cached.size == input.width * input.height && time >= depthAtMs && time - depthAtMs < 120) return cached
        val runner = model ?: MonocularDepth(context).also { model = it }
        return runner.estimate(input).also { lastDepth = it; depthAtMs = time }
    }

    private fun grayscale(image: Bitmap, width: Int, height: Int): FloatArray {
        val resized = Bitmap.createScaledBitmap(image, width, height, true)
        val pixels = IntArray(width * height)
        resized.getPixels(pixels, 0, width, 0, 0, width, height)
        if (resized !== image) resized.recycle()
        return FloatArray(pixels.size) { i ->
            val color = pixels[i]
            ((color shr 16 and 255) * .299f + (color shr 8 and 255) * .587f + (color and 255) * .114f) / 255f
        }
    }

    private companion object {
        const val PHOTO_EDGE = 1024
        const val VIDEO_EDGE = 640
    }
}

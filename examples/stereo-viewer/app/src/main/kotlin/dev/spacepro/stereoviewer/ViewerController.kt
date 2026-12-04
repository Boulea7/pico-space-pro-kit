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

internal typealias MovieAudioFactory = (Context, (Long) -> Unit, (Long) -> Unit) -> MovieAudio

private val defaultMovieAudio: MovieAudioFactory = { app, interrupted, ended ->
    createMovieAudio(app, onInterrupted = interrupted, onEnded = ended)
}

/** Owns one decoder and one inference session on a serial worker. The UI accepts at most one frame at a time. */
class ViewerController internal constructor(
    private val context: Context,
    private val resumeStore: ResumeStore,
    private val audioFactory: MovieAudioFactory,
) {
    constructor(context: Context) : this(context, ResumeStore(context), defaultMovieAudio)
    internal constructor(context: Context, audioFactory: MovieAudioFactory) : this(context, ResumeStore(context), audioFactory)
    internal constructor(context: Context, resumeStore: ResumeStore) : this(context, resumeStore, defaultMovieAudio)

    var frame by mutableStateOf<Bitmap?>(null); private set
    var title by mutableStateOf(""); private set
    var loading by mutableStateOf(false); private set
    var preparingModel by mutableStateOf(false); private set
    var error by mutableStateOf<String?>(null); private set
    var isVideo by mutableStateOf(false); private set
    var playing by mutableStateOf(false); private set
    var hasAudio by mutableStateOf(false); private set
    var muted by mutableStateOf(false); private set
    var audioNotice by mutableStateOf<String?>(null); private set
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
    private var waitingForFirstFrame = false
    private var selectedUri by mutableStateOf<Uri?>(null)
    private var pendingUri: Uri? = null
    internal var recent by mutableStateOf(resumeStore.read()); private set
    internal val showResumeAction: Boolean get() = recent?.uri?.let { it != selectedUri?.toString() } == true
    private var remembersCurrent = false
    private var retainedMap: Uri? = null
    private var waitingForSavedMap = false
    private var lastCheckpoint = 0L
    private var historyGeneration = 0
    private val playbackSize = PlaybackSize()
    private var anchorMs = 0L
    private var anchorTime = 0L
    private var lastPresentedMs = 0L
    private var lastDelivery = 0L
    // Main-loop ownership matches MediaPlayer's focus, completion and seek callbacks.
    private var audio: MovieAudio? = null
    private var audioGeneration = 0
    private var audioReady = false
    private var audioActive = false
    private var failedAudio = false
    private var endedAudio = false
    private var interruptedAudio = false
    private val main = Handler(Looper.getMainLooper())
    private val saveSettledControls = Runnable { checkpoint() }
    private val worker = Handler(HandlerThread("stereo-frames").apply { start() }.looper)
    @Volatile private var sourceVersion = 0
    @Volatile private var frameVersion = 0
    @Volatile private var mapVersion = 0
    private val nextFrame = Runnable { render() }
    // Only the worker touches the decoder, grayscale map or inference runtime.
    private var media: MediaInput? = null
    private var streaming: StreamingVideo? = null
    private var useRandomAccess = false
    private var externalMap: Bitmap? = null
    private var frameDepth: FrameDepth? = null
    private var firstFrame: InitialFrame? = null

    private data class InitialFrame(val time: Long, val edge: Int, val bitmap: Bitmap)
    private data class Opened(val media: MediaInput, val first: InitialFrame, val map: Bitmap?, val title: String) {
        fun discard() {
            first.bitmap.recycle()
            map?.recycle()
            media.close()
        }
    }

    fun attach(activity: ViewerActivity) { host = activity }

    internal fun hasSelection() = selectedUri != null || pendingUri != null

    fun resume(activity: ViewerActivity) {
        if (host !== activity) return
        enterPlayback()
    }

    internal fun enterPlayback() {
        visible = true
        anchorTime = SystemClock.elapsedRealtime()
        if (hasAudio && playing) waitingForFirstFrame = true
        if (pendingUri != null) return
        if (ready) prepareCurrentModel()
        openCurrentAudio()
        if (selectedUri == null) useSample(false) else render()
    }

    fun pause(activity: ViewerActivity) {
        if (host !== activity) return
        leavePlayback()
    }

    internal fun leavePlayback() {
        anchorMs = mediaTime()
        checkpoint(anchorMs)
        visible = false
        closeAudio()
        preparingModel = false
        invalidateFrames()
        worker.post {
            closeStreaming()
            frameDepth?.reset()
        }
    }

    fun detach(activity: ViewerActivity) {
        if (host !== activity) return
        host = null
        if (!activity.isFinishing) return
        releasePlayback()
    }

    internal fun releasePlayback() {
        checkpoint()
        sourceVersion++
        mapVersion++
        closeAudio()
        invalidateFrames()
        ready = false
        visible = false
        waitingForFirstFrame = false
        selectedUri = null
        pendingUri = null
        remembersCurrent = false
        retainedMap = null
        waitingForSavedMap = false
        loading = false
        preparingModel = false
        playing = false
        frame = null
        worker.post {
            closeStreaming()
            firstFrame?.bitmap?.recycle()
            firstFrame = null
            media?.close()
            media = null
            externalMap?.recycle()
            externalMap = null
            try {
                frameDepth?.close()
            } catch (_: IllegalStateException) {
                android.util.Log.w("ParallaxStudio", "Depth worker could not finish closing.")
            }
            frameDepth = null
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

    fun useSoundSample() = open(Uri.parse("android.resource://${context.packageName}/raw/sample_sync"),
        true, text("声画同步", "Sound & motion"))

    fun open(uri: Uri, videoHint: Boolean? = null, displayName: String? = null) =
        requestOpen(uri, videoHint, displayName, persistable = false, saved = null)

    internal fun openExternal(uri: Uri, persistableOffered: Boolean) {
        if (uri.scheme != "content" || uri.authority.isNullOrBlank()) return
        val saved = recent?.takeIf { it.uri == uri.toString() && (persistableOffered || resumeStore.hasReadGrant(uri)) }
        requestOpen(uri, null, null, persistableOffered, saved)
    }

    internal fun resumeRecent() {
        val saved = recent ?: return
        val uri = Uri.parse(saved.uri)
        if (!resumeStore.hasReadGrant(uri)) {
            error = text("上次文件的访问权限已失效。请用「打开文件」重新选择。", "Access to the last file expired. Select it again with Open file.")
            return
        }
        requestOpen(uri, null, null, persistable = false, saved = saved)
    }

    internal fun forgetRecent() {
        if (!resumeStore.clear()) {
            error = text("清除续看记录尚未完成。请重试。", "Resume history could not be fully cleared. Try again.")
            return
        }
        main.removeCallbacks(saveSettledControls)
        historyGeneration++
        if (pendingUri != null && pendingUri.toString() == recent?.uri) {
            sourceVersion++
            pendingUri = null
            loading = false
            anchorTime = SystemClock.elapsedRealtime()
            openCurrentAudio()
            render()
        }
        remembersCurrent = false
        retainedMap = null
        waitingForSavedMap = false
        recent = null
    }

    private fun requestOpen(uri: Uri, hint: Boolean?, name: String?, persistable: Boolean, saved: ResumeEntry?) {
        val version = ++sourceVersion
        val history = historyGeneration
        anchorMs = mediaTime()
        checkpoint(anchorMs)
        closeAudio()
        invalidateFrames()
        pendingUri = uri
        loading = true
        preparingModel = false
        error = null
        worker.post {
            if (version != sourceVersion) return@post
            try {
                val opened = decodeCandidate(uri, hint, name, saved)
                main.post {
                    if (version != sourceVersion) worker.post { opened.discard() }
                    else acceptCandidate(uri, opened, persistable, saved, history == historyGeneration)
                }
            } catch (_: Exception) {
                main.post { if (version == sourceVersion) openFailed(saved != null) }
            }
        }
    }

    private fun decodeCandidate(uri: Uri, hint: Boolean?, name: String?, saved: ResumeEntry?): Opened {
        val source = openMedia(context, uri, hint)
        var first: Bitmap? = null
        var map: Bitmap? = null
        try {
            val at = (saved?.positionMs ?: 0L).coerceIn(0L, source.durationMs)
            val edge = if (!source.video) PHOTO_EDGE else if (saved != null) VIDEO_EDGE else PlaybackSize().edge
            // Metadata can be readable even when the video track is corrupt. Keep the previous decoder until one real frame works.
            first = source.frame(at, edge)
            val mapUri = saved?.mapUri?.let(Uri::parse)
            if (mapUri != null && !source.video && resumeStore.hasReadGrant(mapUri)) {
                map = try { readMap(mapUri, source) } catch (_: Exception) { null }
            }
            val title = name ?: fileName(uri)?.takeIf { it.isNotBlank() } ?: saved?.title ?: text("所选文件", "Selected file")
            return Opened(source, InitialFrame(at, edge, first), map, title)
        } catch (failure: Throwable) {
            first?.recycle()
            map?.recycle()
            source.close()
            throw failure
        }
    }

    private fun acceptCandidate(uri: Uri, opened: Opened, persistable: Boolean, saved: ResumeEntry?, mayRemember: Boolean) {
        // Insert the decoder change before any render for this selection. Stale requests never close the working source.
        worker.post {
            closeStreaming()
            useRandomAccess = false
            firstFrame?.bitmap?.recycle()
            firstFrame = opened.first
            media?.close()
            media = opened.media
            externalMap?.recycle()
            externalMap = opened.map
            frameDepth?.reset()
        }
        selectedUri = uri
        pendingUri = null
        ready = true
        loading = false
        frame = null
        playbackSize.reset()
        isVideo = opened.media.video
        durationMs = opened.media.durationMs
        hasAudio = opened.media.hasAudio
        failedAudio = false
        endedAudio = false
        interruptedAudio = false
        audioNotice = null
        title = opened.title
        anchorMs = opened.first.time
        lastPresentedMs = anchorMs
        positionMs = anchorMs
        anchorTime = SystemClock.elapsedRealtime()
        hasMap = opened.map != null
        retainedMap = saved?.mapUri?.let(Uri::parse)
        waitingForSavedMap = saved?.depthMode == DepthMode.MAP && !hasMap && retainedMap != null
        if (saved != null) {
            strength = saved.strength
            swapped = saved.swapped
            previewPair = saved.previewPair
            muted = saved.muted
        }
        depthMode = when (val preferred = saved?.depthMode ?: depthMode) {
            DepthMode.MAP -> if (hasMap) preferred else DepthMode.QUICK
            DepthMode.MODEL -> if (modelAvailable) preferred else DepthMode.QUICK
            DepthMode.QUICK -> preferred
        }
        remembersCurrent = mayRemember && uri.scheme == "content" && resumeStore.retainRead(uri, persistable)
        playing = isVideo && saved == null
        waitingForFirstFrame = true
        if (retainedMap != null && !hasMap) {
            error = text("上次的深度图暂时无法读取。可以重新选择。", "The last depth map is unavailable. You can choose it again.")
        }
        checkpoint(anchorMs)
        prepareCurrentModel()
        openCurrentAudio()
        render()
    }

    private fun openFailed(reopening: Boolean) {
        pendingUri = null
        loading = false
        waitingForFirstFrame = playing
        anchorTime = SystemClock.elapsedRealtime()
        error = if (reopening) text("上次文件暂时无法读取。请接回存储设备后重试，或重新选择文件。",
            "The last file is unavailable. Reconnect its storage and try again, or choose the file again.")
        else text("无法打开此文件。请选择可读取的照片或系统支持的视频。", "Choose a readable image or a video supported by the device.")
        openCurrentAudio()
        render(exact = true)
    }

    private fun checkpoint(at: Long = mediaTime(), force: Boolean = true) {
        if (force) main.removeCallbacks(saveSettledControls)
        val uri = selectedUri ?: return
        if (!ready || !remembersCurrent || pendingUri != null) return
        val now = SystemClock.elapsedRealtime()
        if (!force && now - lastCheckpoint < 5_000L) return
        val mode = when {
            waitingForSavedMap -> DepthMode.MAP
            depthMode == DepthMode.MAP && retainedMap == null -> DepthMode.QUICK
            else -> depthMode
        }
        val entry = ResumeEntry(uri.toString(), title, isVideo, durationMs, at.coerceIn(0L, durationMs),
            strength, swapped, previewPair, muted, mode, retainedMap?.toString())
        if (recent != entry) {
            val committed = resumeStore.write(entry)
            if (committed == null) {
                resumeStore.releaseIfUnused(uri)
                retainedMap?.let(resumeStore::releaseIfUnused)
                remembersCurrent = resumeStore.hasReadGrant(uri)
            } else {
                recent = committed
                if (committed.mapUri == null) {
                    retainedMap = null
                    waitingForSavedMap = false
                }
            }
        }
        lastCheckpoint = now
    }

    private fun fileName(uri: Uri): String? = try {
        context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use {
            if (it.moveToFirst()) it.getString(0) else null
        }
    } catch (_: Exception) { null }

    private fun readMap(uri: Uri, current: MediaInput): Bitmap = openMedia(context, uri, false).use { source ->
        val aspectRatio = (source.width.toDouble() / source.height) / (current.width.toDouble() / current.height)
        require(abs(1.0 - aspectRatio) <= .02)
        source.frame(0L, PHOTO_EDGE)
    }

    fun openMap(uri: Uri, persistableOffered: Boolean = false) {
        if (!ready || pendingUri != null || isVideo) return
        val version = sourceVersion
        val mapRequest = ++mapVersion
        worker.post {
            if (version != sourceVersion || mapRequest != mapVersion) return@post
            val current = media ?: return@post
            try {
                val next = readMap(uri, current)
                main.post {
                    if (version != sourceVersion || mapRequest != mapVersion) next.recycle()
                    else {
                        worker.post { externalMap?.recycle(); externalMap = next }
                        hasMap = true
                        waitingForSavedMap = false
                        val canKeepMap = remembersCurrent && selectedUri?.let(resumeStore::hasReadGrant) == true
                        retainedMap = uri.takeIf { canKeepMap && resumeStore.retainRead(it, persistableOffered) }
                        error = null
                        selectDepthMode(DepthMode.MAP)
                        checkpoint()
                    }
                }
            } catch (_: Exception) {
                main.post {
                    if (version == sourceVersion && mapRequest == mapVersion) {
                        error = text("请选与照片宽高比相同的灰度图，近处为白色。", "Choose a matching-aspect grayscale depth image, with near objects in white.")
                    }
                }
            }
        }
    }

    fun clearMap() {
        mapVersion++
        hasMap = false
        retainedMap = null
        waitingForSavedMap = false
        worker.post { externalMap?.recycle(); externalMap = null }
        if (depthMode == DepthMode.MAP) selectDepthMode(DepthMode.QUICK)
        checkpoint()
    }

    fun selectDepthMode(value: DepthMode) {
        if ((value == DepthMode.MODEL && !modelAvailable) || (value == DepthMode.MAP && !hasMap)) return
        waitingForSavedMap = false
        if (value == depthMode) {
            checkpoint()
            updateFrame()
            return
        }
        val time = mediaTime()
        if (value != DepthMode.MODEL) worker.post { frameDepth?.reset() }
        error = null
        depthMode = value
        anchorMs = time
        anchorTime = SystemClock.elapsedRealtime()
        checkpoint(time)
        prepareCurrentModel()
        updateFrame()
    }
    fun setDepthStrength(value: Float) {
        if (!value.isFinite()) return
        val previous = strength
        val time = mediaTime()
        strength = value.coerceIn(0f, 1f)
        if (depthMode == DepthMode.MODEL && (previous == 0f || strength == 0f)) {
            anchorMs = time
            anchorTime = SystemClock.elapsedRealtime()
            prepareCurrentModel()
        }
        main.removeCallbacks(saveSettledControls)
        if (remembersCurrent) main.postDelayed(saveSettledControls, 200L)
        updateFrame()
    }
    fun swapEyes() { swapped = !swapped; checkpoint(); updateFrame() }
    fun togglePreviewPair() { previewPair = !previewPair; checkpoint() }

    fun togglePlay() {
        if (!ready || !isVideo) return
        val from = if (playing && audioActive) mediaTime() else positionMs
        anchorMs = if (!playing && from >= durationMs) 0L else from
        pauseAudio()
        if (anchorMs == 0L) endedAudio = false
        anchorTime = SystemClock.elapsedRealtime()
        playing = !playing
        checkpoint(anchorMs)
        interruptedAudio = false
        if (!failedAudio) audioNotice = null
        waitingForFirstFrame = playing
        prepareCurrentModel()
        updateFrame()
    }

    fun seek(positionMs: Long) {
        if (!ready || !isVideo) return
        pauseAudio()
        endedAudio = false
        anchorMs = positionMs.coerceIn(0L, durationMs)
        this.positionMs = anchorMs
        checkpoint(anchorMs)
        audio?.seekTo(anchorMs)
        anchorTime = SystemClock.elapsedRealtime()
        waitingForFirstFrame = true
        prepareCurrentModel()
        worker.post {
            frameDepth?.reset()
            closeStreaming()
        }
        updateFrame(exact = true)
    }

    private fun mediaTime(): Long {
        if (!isVideo) return 0
        if (pendingUri != null || !visible || !playing || preparingModel || waitingForFirstFrame) return anchorMs
        if (hasAudio && !failedAudio && !endedAudio) return (audioPositionMs() ?: anchorMs).coerceIn(0L, durationMs)
        return (anchorMs + SystemClock.elapsedRealtime() - anchorTime).coerceIn(0, durationMs)
    }

    private fun prepareCurrentModel() {
        preparingModel = ready && depthMode == DepthMode.MODEL && strength > 0f
        if (preparingModel) pauseAudio()
    }

    internal fun audioPositionMs(): Long? = if (audioActive) audio?.positionMs() else null

    fun toggleMute() {
        if (!hasAudio) return
        val continueSilent = !muted && interruptedAudio && !playing
        muted = !muted
        if (!failedAudio) audioNotice = null
        audio?.setMuted(muted)
        checkpoint()
        if (continueSilent && visible) togglePlay()
    }

    private fun openCurrentAudio() {
        if (!visible || !ready || pendingUri != null || !hasAudio || failedAudio || audio != null) return
        val uri = selectedUri ?: return
        val generation = ++audioGeneration
        val transport = audioFactory(context, { time ->
            if (generation == audioGeneration) audioInterrupted(time)
        }, { time ->
            if (generation == audioGeneration) audioEnded(time)
        })
        audio = transport
        transport.setMuted(muted)
        transport.prepare(uri) { available ->
            if (generation != audioGeneration) return@prepare
            audioReady = available
            if (!available) {
                failedAudio = true
                audioNotice = text("无法播放此音轨，画面将继续。", "This audio track could not be played.")
                closeAudio()
            }
            if (frame != null && visible && playing && !preparingModel && !waitingForFirstFrame) {
                anchorTime = SystemClock.elapsedRealtime()
                if (startAudioIfReady()) {
                    main.removeCallbacks(nextFrame)
                    main.post(nextFrame)
                }
            }
        }
    }

    private fun startAudioIfReady(): Boolean {
        if (!hasAudio || failedAudio || endedAudio || audioActive) return true
        if (!audioReady || !visible || !playing || preparingModel || waitingForFirstFrame) return false
        if (audio?.play(anchorMs) != true) {
            if (muted) {
                // A damaged audio decoder cannot keep time. The user can still watch the silent video.
                failedAudio = true
                audioNotice = text("无法播放此音轨，画面将继续。", "This audio track could not be played.")
                closeAudio()
                anchorTime = SystemClock.elapsedRealtime()
                return playing
            }
            if (playing) audioInterrupted(anchorMs)
            return false
        }
        audioActive = true
        return true
    }

    private fun pauseAudio() {
        audioActive = false
        audio?.pause()
    }

    private fun closeAudio() {
        audioGeneration++
        audioActive = false
        audioReady = false
        val previous = audio
        audio = null
        previous?.close()
    }

    private fun audioInterrupted(time: Long) {
        pauseAudio()
        anchorMs = time.coerceIn(0L, durationMs)
        playing = false
        interruptedAudio = true
        checkpoint(anchorMs)
        waitingForFirstFrame = false
        preparingModel = false
        audioNotice = text("声音已被中断。可重新播放，或静音继续。", "Audio was interrupted. Play again or continue muted.")
        updateFrame(exact = true)
    }

    private fun audioEnded(time: Long) {
        audioActive = false
        endedAudio = true
        anchorMs = maxOf(positionMs, time).coerceIn(0L, durationMs)
        anchorTime = SystemClock.elapsedRealtime()
        if (durationMs - anchorMs <= 120L) anchorMs = durationMs
        if (visible && playing) updateFrame()
    }

    private fun invalidateFrames() {
        frameVersion++
        main.removeCallbacks(nextFrame)
        lastDelivery = 0
        fps = 0f
    }

    private fun updateFrame(exact: Boolean = false) { invalidateFrames(); render(exact) }

    private fun render(exact: Boolean = false) {
        if (!ready || !visible || pendingUri != null) return
        val version = ++frameVersion
        val uri = selectedUri ?: return
        val continuous = isVideo && playing && !exact
        val videoEdge = if (continuous) playbackSize.edge else VIDEO_EDGE
        val time = mediaTime()
        val mode = depthMode
        val scale = strength
        val swap = swapped
        val started = SystemClock.elapsedRealtime()
        worker.post {
            if (version != frameVersion) return@post
            val source = media ?: return@post
            try {
                val input = readFrame(source, uri, time, continuous, videoEdge)
                val result = try {
                    val w = input.width
                    val h = input.height
                    val pixels = IntArray(w * h)
                    input.getPixels(pixels, 0, w, 0, 0, w, h)
                    val depth = if (scale <= 0f) null else when (mode) {
                        DepthMode.QUICK -> null
                        DepthMode.MAP -> grayscale(externalMap ?: error("No depth image"), w, h)
                        DepthMode.MODEL -> {
                            val depthWorker = frameDepth ?: FrameDepth(context).also { frameDepth = it }
                            depthWorker.forFrame(input, time, source.video)
                        }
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
                        lastPresentedMs = time
                        val now = SystemClock.elapsedRealtime()
                        val starting = preparingModel || waitingForFirstFrame
                        if (starting) {
                            preparingModel = false
                            waitingForFirstFrame = false
                            anchorMs = time
                            anchorTime = now
                        }
                        if (continuous && !starting) {
                            playbackSize.record(now - started)
                            if (videoEdge != playbackSize.edge && mode == DepthMode.MODEL && scale > 0f) {
                                anchorMs = time
                                anchorTime = now
                                prepareCurrentModel()
                            }
                        }
                        if (lastDelivery > 0 && playing) {
                            val rate = 1000f / max(1L, now - lastDelivery)
                            fps = if (fps == 0f) rate else .75f * fps + .25f * rate
                        }
                        lastDelivery = now
                        checkpoint(time, force = isVideo && time >= durationMs)
                        val delay = if (starting) 42L else (42 - (now - started)).coerceAtLeast(1)
                        if (playing && time < durationMs) {
                            if (preparingModel || startAudioIfReady()) main.postDelayed(nextFrame, delay)
                        } else if (time >= durationMs) {
                            playing = false
                            anchorMs = durationMs
                            anchorTime = now
                            pauseAudio()
                        }
                    }
                }
            } catch (_: CancellationException) {
                // Source, settings or lifecycle changed while decoding.
            } catch (_: Exception) {
                main.post {
                    if (version == frameVersion) {
                        playing = false
                        pauseAudio()
                        preparingModel = false
                        waitingForFirstFrame = false
                        anchorMs = lastPresentedMs.coerceIn(0L, durationMs)
                        positionMs = anchorMs
                        anchorTime = SystemClock.elapsedRealtime()
                        checkpoint(anchorMs)
                        error = when (mode) {
                            DepthMode.MODEL -> text("设备未完成模型推理。可以切换至快速模式。", "Model inference failed on this device. Try Fast mode.")
                            else -> text("无法读取这一帧。请重新选择文件。", "This frame could not be decoded. Reopen the file.")
                        }
                    }
                }
            }
        }
    }

    private fun readFrame(source: MediaInput, uri: Uri, time: Long, continuous: Boolean, videoEdge: Int): Bitmap {
        val edge = if (source.video) videoEdge else PHOTO_EDGE
        firstFrame?.let { first ->
            firstFrame = null
            if (first.time == time && first.edge == edge) return first.bitmap
            first.bitmap.recycle()
        }
        if (!source.video) return source.frame(time, PHOTO_EDGE)
        if (continuous && !useRandomAccess) {
            try {
                val decoder = streaming ?: openStreamingVideo(context, uri).also { streaming = it }
                return decoder.frame(time, videoEdge)
            } catch (_: Exception) {
                // Documents and codecs that cannot expose readable YUV frames can still use the platform retriever.
                closeStreaming()
                useRandomAccess = true
            }
        }
        return source.frame(time, videoEdge)
    }

    private fun closeStreaming() {
        val previous = streaming
        streaming = null
        previous?.close()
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

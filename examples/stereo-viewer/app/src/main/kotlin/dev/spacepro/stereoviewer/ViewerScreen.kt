package dev.spacepro.stereoviewer

import androidx.compose.foundation.Image
import androidx.compose.ui.layout.ContentScale
import androidx.compose.foundation.border
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsHoveredAsState
import androidx.compose.foundation.interaction.collectIsFocusedAsState
import androidx.compose.ui.res.painterResource
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.ButtonDefaults
import com.pico.spatial.ui.design.Slider
import com.pico.spatial.ui.design.SliderDefaults
import com.pico.spatial.ui.design.Text
import java.util.Locale
import kotlin.math.abs
import kotlin.math.roundToInt

private val Ink = Color(0xFF223541)
private val Secondary = Color(0xFF495D68)
private val Control = Color(0xCFFFFFFF)
private val Selected = Color(0xFF31586A)
private val WindowLight = Brush.verticalGradient(listOf(Color(0xF7FEFEFE), Color(0xDDF7FAFC)))
private val Matte = Brush.verticalGradient(listOf(Color(0xDDE7EFF1), Color(0xDDF0EFEC)))

private fun Boolean.label(zh: String, en: String) = if (this) zh else en

@Composable
fun ViewerScreen(state: ViewerController) {
    val zh = LocalConfiguration.current.locales[0].language == "zh"
    var settings by remember { mutableStateOf(false) }
    var comparisonStrength by remember { mutableStateOf(.45f) }
    val viewScroll = rememberScrollState()
    val controlsScroll = rememberScrollState()
    val offered = if (!settings && state.showResumeAction) state.recent else null
    LaunchedEffect(state.error) {
        if (state.error != null) {
            viewScroll.scrollTo(0)
            controlsScroll.scrollTo(0)
        }
    }
    BoxWithConstraints(Modifier.fillMaxSize().background(WindowLight).padding(22.dp)) {
        val split = maxWidth >= 900.dp && settings
        val shortSettings = settings && !split && maxHeight < 470.dp
        val compactPreviewHeight = when {
            !settings || split -> null
            shortSettings -> (maxHeight * .24f).coerceIn(64.dp, 116.dp)
            else -> (maxHeight * .27f).coerceIn(135.dp, 208.dp)
        }
        Column(verticalArrangement = Arrangement.spacedBy(if (shortSettings) 10.dp else 16.dp)) {
            if (shortSettings) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(zh.label("画面调整", "Picture settings"), modifier = Modifier.weight(1f),
                        color = Ink, fontSize = 22.sp, fontWeight = FontWeight.SemiBold)
                    Action(zh.label("完成", "Done"), { settings = false })
                }
            } else BoxWithConstraints(Modifier.fillMaxWidth()) {
                val title: @Composable () -> Unit = {
                    Text(zh.label("视差放映室", "Parallax Studio"), color = Ink,
                        fontSize = 29.sp, fontWeight = FontWeight.SemiBold)
                }
                val actions: @Composable () -> Unit = {
                    WrapActions {
                        Action(zh.label("打开文件", "Open file"), state::chooseMedia, primary = offered == null)
                        Action(if (settings) zh.label("完成", "Done") else zh.label("调整", "Adjust"),
                            { settings = !settings })
                    }
                }
                if (maxWidth >= 590.dp) {
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically) { title(); actions() }
                } else {
                    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) { title(); actions() }
                }
            }
            // Keep an eye preview visible while adjusting depth in a narrow spatial window.
            compactPreviewHeight?.let { Projection(state, zh, Modifier.height(it)) }
            Row(Modifier.fillMaxWidth().weight(1f), horizontalArrangement = Arrangement.spacedBy(22.dp)) {
                if (!settings || split) {
                    BoxWithConstraints(Modifier.weight(1f)) {
                        val mediaSpace = if (state.isVideo) 400.dp else 230.dp
                        val recentSpace = if (offered != null) 260.dp else 0.dp
                        val errorSpace = if (state.error != null) 180.dp else 0.dp
                        val short = maxHeight < mediaSpace + recentSpace + errorSpace
                        val compactMovie = state.isVideo && short && maxWidth < 480.dp &&
                            LocalConfiguration.current.fontScale > 1.1f && offered == null && state.error == null
                        var startedFromCompactControls by remember(compactMovie, state.title, state.durationMs) {
                            mutableStateOf(false)
                        }
                        // A second press at the same place should pause the movie that just started.
                        val transportFirst = compactMovie && (!state.playing || startedFromCompactControls)
                        LaunchedEffect(transportFirst, state.title) {
                            if (transportFirst) viewScroll.scrollTo(0)
                        }
                        val scrollingPreviewHeight = if (transportFirst) (maxHeight * .42f).coerceIn(88.dp, 144.dp)
                            else (maxHeight * .5f).coerceAtLeast(170.dp)
                        val body = if (short) Modifier.fillMaxWidth().verticalScroll(viewScroll) else Modifier.fillMaxSize()
                        Column(body, verticalArrangement = Arrangement.spacedBy(16.dp)) {
                            MediaFailure(state, zh, showReopen = offered == null)
                            offered?.let { ResumeItem(it, zh, state::resumeRecent, state::forgetRecent) }
                            val preview = if (short) Modifier.height(scrollingPreviewHeight) else Modifier.weight(1f)
                            Projection(state, zh, preview)
                            if (!transportFirst) ViewerCaption(state, zh)
                            if (state.isVideo) {
                                Playback(state, zh, captionAfterTransport = transportFirst) {
                                    if (transportFirst && !state.playing) startedFromCompactControls = true
                                    state.togglePlay()
                                }
                            }
                        }
                    }
                }
                if (settings) {
                    val panel = if (split) Modifier.width(316.dp) else Modifier.fillMaxWidth()
                    Column(panel.verticalScroll(controlsScroll), verticalArrangement = Arrangement.spacedBy(24.dp)) {
                        if (!split) MediaFailure(state, zh, showReopen = true)
                        Adjustments(state, zh) {
                            if (state.strength == 0f) state.setDepthStrength(comparisonStrength)
                            else {
                                comparisonStrength = state.strength
                                state.setDepthStrength(0f)
                            }
                        }
                        if (!state.showResumeAction && state.recent != null) {
                            ClearResumeAction(zh, state::forgetRecent)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ResumeItem(entry: ResumeEntry, zh: Boolean, onResume: () -> Unit, onForget: () -> Unit) {
    val details: @Composable (Modifier) -> Unit = { modifier ->
        Column(modifier, verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(entry.title.ifBlank { zh.label("上次打开的文件", "Last opened file") },
                color = Ink, fontSize = 20.sp, fontWeight = FontWeight.SemiBold,
                maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (entry.video) {
                val elapsed = if (entry.durationMs > 0L) {
                    clock(entry.positionMs.coerceAtMost(entry.durationMs)) + " / " + clock(entry.durationMs)
                } else clock(entry.positionMs)
                Text(zh.label("上次看到 $elapsed", "Saved position $elapsed"),
                    color = Secondary, fontSize = 16.sp, fontWeight = FontWeight.Medium)
            }
        }
    }
    val actions: @Composable () -> Unit = {
        WrapActions {
            Action(if (entry.video) zh.label("继续观看", "Continue watching") else zh.label("打开上次照片", "Open last photo"),
                onResume, primary = true)
            ClearResumeAction(zh, onForget)
        }
    }
    BoxWithConstraints(Modifier.fillMaxWidth()) {
        if (maxWidth >= 660.dp * LocalConfiguration.current.fontScale.coerceAtLeast(1f)) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                details(Modifier.weight(1f))
                actions()
            }
        } else {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                details(Modifier.fillMaxWidth())
                actions()
            }
        }
    }
}

@Composable
private fun ClearResumeAction(zh: Boolean, onForget: () -> Unit) {
    Action(zh.label("清除续看记录", "Clear resume history"), onForget, quiet = true)
}

@Composable
private fun Projection(state: ViewerController, zh: Boolean, modifier: Modifier) {
    val frame = state.frame
    if (frame == null && state.error != null && !state.loading && !state.preparingModel) return
    Box(Modifier.fillMaxWidth().then(modifier).clip(RoundedCornerShape(23.dp)).background(Matte),
        contentAlignment = Alignment.Center) {
        Image(painterResource(R.drawable.projection_matte), contentDescription = null,
            contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        if (frame != null) {
            val label = if (state.previewPair) zh.label("左右眼对照", "Left and right views") else zh.label("立体画面", "Stereo image")
            StereoSurface(frame, Modifier.fillMaxSize().semantics { contentDescription = label }, previewPair = state.previewPair)
        } else {
            val prompt = when {
                state.preparingModel -> zh.label("正在准备立体画面…", "Preparing the stereo image…")
                state.loading -> zh.label("正在读取画面…", "Opening media…")
                else -> zh.label("选择照片或视频", "Choose a photo or video")
            }
            Text(prompt,
                color = Secondary, fontSize = 19.sp)
        }
    }
}

@Composable
private fun ViewerCaption(state: ViewerController, zh: Boolean) {
    if (state.error != null && state.frame == null) return
    Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
        Text(state.title.ifBlank { zh.label("预览", "Preview") }, color = Ink, fontSize = 20.sp, fontWeight = FontWeight.SemiBold,
            maxLines = 2, overflow = TextOverflow.Ellipsis)
        val method = when {
            state.loading -> zh.label("正在打开文件…", "Opening file…")
            state.preparingModel -> zh.label("正在准备模型…", "Preparing the depth model…")
            state.strength == 0f -> zh.label("原图", "Original")
            else -> modeLabel(state.depthMode, zh)
        }
        val info = mutableListOf(method)
        if (state.isVideo && state.fps.isFinite() && state.fps > 0f && state.playing) {
            info += if (zh) String.format(Locale.ROOT, "转换 %.1f 帧/秒", state.fps)
                else String.format(Locale.ROOT, "%.1f converted fps", state.fps)
        }
        if (state.isVideo && !state.hasAudio) info += zh.label("无音轨", "No audio track")
        if (state.previewPair) info += zh.label("双眼对照", "Side by side")
        Text(info.joinToString("  ·  "), color = Secondary, fontSize = 16.sp, fontWeight = FontWeight.Medium)
    }
}

@Composable
private fun MediaFailure(state: ViewerController, zh: Boolean, showReopen: Boolean) {
    val message = state.error ?: return
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Failure(message)
        if (showReopen && state.recent != null) {
            Action(zh.label("重新打开上次文件", "Reopen last file"), state::resumeRecent)
        }
    }
}

@Composable
private fun Failure(message: String) {
    Text(message, color = Color(0xFF863F39), fontSize = 17.sp, fontWeight = FontWeight.Medium,
        modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
}

private fun clock(ms: Long): String {
    val seconds = ms.coerceAtLeast(0L) / 1000
    if (seconds >= 3600) return String.format(Locale.ROOT, "%d:%02d:%02d", seconds / 3600, seconds / 60 % 60, seconds % 60)
    return String.format(Locale.ROOT, "%d:%02d", seconds / 60, seconds % 60)
}

@Composable
private fun Playback(state: ViewerController, zh: Boolean, captionAfterTransport: Boolean, onTogglePlay: () -> Unit) {
    val length = state.durationMs
    var drag by remember(state.title, length) { mutableStateOf<Float?>(null) }
    val current = if (length > 0) (state.positionMs.toDouble() / length).toFloat().coerceIn(0f, 1f) else 0f
    val position = drag?.let { (it.toDouble() * length).toLong() } ?: state.positionMs
    val transport: @Composable () -> Unit = {
        WrapActions {
            Action(if (state.playing) zh.label("暂停", "Pause") else zh.label("播放", "Play"), onTogglePlay)
            if (state.hasAudio) {
                Action(if (state.muted) zh.label("取消静音", "Unmute") else zh.label("静音", "Mute"), state::toggleMute)
            }
        }
    }
    val timeLabel: @Composable () -> Unit = {
        Text(clock(position) + " / " + clock(length), color = Secondary, fontSize = 17.sp, fontWeight = FontWeight.Medium)
    }
    Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        BoxWithConstraints(Modifier.fillMaxWidth()) {
            val controlBreakpoint = if (LocalConfiguration.current.fontScale > 1.1f) 390.dp else 330.dp
            val twoRows = state.hasAudio && (maxWidth < controlBreakpoint)
            if (twoRows) {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) { transport(); timeLabel() }
            } else Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically) { transport(); timeLabel() }
        }
        if (captionAfterTransport) ViewerCaption(state, zh)
        if (length > 0) {
            val label = zh.label("播放位置", "Playback position")
            Slider(value = drag ?: current, onValueChange = { drag = it },
                onValueChangeFinished = {
                    drag?.let { state.seek((it.toDouble() * length).toLong().coerceIn(0L, length)) }
                    drag = null
                },
                colors = railColors(),
                modifier = Modifier.fillMaxWidth().sizeIn(minHeight = 62.dp).semantics { contentDescription = label })
        }
        if (length > 0) WrapActions {
            val step = minOf(5000L, maxOf(1L, length / 10))
            val stepLabel = String.format(Locale.ROOT, "%.1f s", step / 1000.0)
            Action(zh.label("后退 ", "Back ") + stepLabel,
                { state.seek((state.positionMs - step).coerceAtLeast(0L)) }, enabled = state.positionMs > 0L)
            Action(zh.label("前进 ", "Forward ") + stepLabel,
                { state.seek((state.positionMs + step).coerceAtMost(length)) }, enabled = state.positionMs < length)
        }
        state.audioNotice?.let { Failure(it) }
    }
}

private fun modeLabel(mode: DepthMode, zh: Boolean) = when (mode) {
    DepthMode.QUICK -> zh.label("快速估深", "Quick depth estimate")
    DepthMode.MODEL -> zh.label("模型估深", "Model depth estimate")
    DepthMode.MAP -> zh.label("外部深度图", "Imported depth map")
}

@Composable
private fun Adjustments(state: ViewerController, zh: Boolean, compareOriginal: () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        GroupLabel(zh.label("深度估计", "Depth estimation"))
        WrapActions {
            Action(zh.label("快速", "Quick"), { state.selectDepthMode(DepthMode.QUICK) },
                chosen = state.depthMode == DepthMode.QUICK)
            Action(zh.label("模型", "Model"), { state.selectDepthMode(DepthMode.MODEL) },
                chosen = state.depthMode == DepthMode.MODEL, enabled = state.modelAvailable)
        }
        if (!state.isVideo) {
            Action(if (state.hasMap) zh.label("更换深度图", "Replace depth map") else zh.label("打开深度图", "Open depth map"),
                state::chooseMap)
            if (state.hasMap) WrapActions {
                Action(zh.label("使用深度图", "Use depth map"), { state.selectDepthMode(DepthMode.MAP) },
                    chosen = state.depthMode == DepthMode.MAP)
                Action(zh.label("移除", "Remove"), state::clearMap)
            }
        }
    }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        val setting = zh.label("立体强度", "Stereo strength")
        var drag by remember { mutableStateOf<Float?>(null) }
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically) {
            GroupLabel(setting)
            Text("${((drag ?: state.strength) * 100).roundToInt()}%", color = Secondary, fontSize = 18.sp, fontWeight = FontWeight.Medium)
        }
        Slider(value = drag ?: state.strength, onValueChange = {
                drag = it
                if (abs(it - state.strength) >= .05f) state.setDepthStrength(it)
            },
            onValueChangeFinished = {
                drag?.let(state::setDepthStrength)
                drag = null
            },
            colors = railColors(),
            modifier = Modifier.fillMaxWidth().sizeIn(minHeight = 62.dp).semantics { contentDescription = setting })
        WrapActions {
            Action(zh.label("减弱 5%", "Decrease 5%"),
                { state.setDepthStrength((state.strength - .05f).coerceAtLeast(0f)) }, enabled = state.strength > 0f)
            Action(zh.label("增强 5%", "Increase 5%"),
                { state.setDepthStrength((state.strength + .05f).coerceAtMost(1f)) }, enabled = state.strength < 1f)
        }
        Action(if (state.strength == 0f) zh.label("恢复立体", "Restore stereo") else zh.label("对比原图", "Compare original"),
            compareOriginal)
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        GroupLabel(zh.label("双眼显示", "Eye views"))
        WrapActions {
            Action(zh.label("左右对照", "Side by side"), state::togglePreviewPair, chosen = state.previewPair)
            Action(zh.label("交换双眼", "Swap eyes"), state::swapEyes, chosen = state.swapped)
        }
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        GroupLabel(zh.label("内置样片", "Samples"))
        WrapActions {
            Action(zh.label("照片", "Photo"), { state.useSample(false) })
            Action(zh.label("光影习作", "Light study"), { state.useSample(true) })
            Action(zh.label("声画同步", "Sound & motion"), state::useSoundSample)
        }
    }
}

@Composable
private fun railColors() = SliderDefaults.sliderColors(
    trackColor = Color(0xFFC6D2D8), progressColor = Selected, progressHighColor = Ink,
    thumbColor = Color.White, thumbHighColor = Color.White)

@Composable
private fun GroupLabel(text: String) {
    Text(text, color = Ink, fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun WrapActions(content: @Composable () -> Unit) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) { content() }
}

@Composable
private fun Action(label: String, onClick: () -> Unit, primary: Boolean = false, chosen: Boolean? = null,
    enabled: Boolean = true, quiet: Boolean = false) {
    val accented = primary || chosen == true
    val interaction = remember { MutableInteractionSource() }
    val hovered by interaction.collectIsHoveredAsState()
    val focused by interaction.collectIsFocusedAsState()
    val cue = LocalSelectCue.current
    val rim = if (hovered || focused) Selected else if (accented) Color(0xFFA6BAC5) else Color.White
    val background = when {
        accented || hovered || focused -> Color.White
        quiet -> Color.Transparent
        else -> Control
    }
    val stateSemantics = if (chosen == null) Modifier else Modifier.semantics { selected = chosen }
    Button(onClick = { cue(); onClick() }, enabled = enabled, interactionSource = interaction, modifier = Modifier.sizeIn(minWidth = 62.dp, minHeight = 62.dp)
        .border(if (hovered || focused) 2.dp else 1.dp, rim, RoundedCornerShape(31.dp)).then(stateSemantics),
        colors = ButtonDefaults.buttonColors(containerColor = background,
            contentColor = if (accented) Selected else Ink)) {
        Text(label, fontSize = 17.sp, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
    }
}

package dev.spacepro.measure

import android.app.Application
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Bundle
import android.provider.Settings
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.ButtonDefaults
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.design.Text
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.Immersion
import com.pico.spatial.ui.foundation.dsl.Stage
import com.pico.spatial.ui.foundation.dsl.launch
import com.pico.spatial.ui.platform.ability.UpperLimbRenderMode
import com.pico.spatial.ui.platform.containers.LocalSpatialNavigator
import com.pico.spatial.ui.platform.containers.OpenStageResult
import com.pico.spatial.ui.platform.containers.StageStyle
import com.pico.spatial.ui.platform.stub.SpatialLaunchActivity
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.text.NumberFormat

private const val SPACE_ID = "PointRulerStage"
private const val SPATIAL_DATA = "com.picovr.permission.SPATIAL_DATA"
private val Ink = Color(0xFF172C2A)
private val Muted = Color(0xFF435653)
private val Teal = Color(0xFF14645D)
private val Surface = Brush.verticalGradient(listOf(Color(0xFCFFFFFF), Color(0xF5EBF2EF)))

class RulerActivity : SpatialLaunchActivity()

class RulerApplication : Application() {
    override fun onCreate() {
        super.onCreate()
        // Register two containers; only a person's action in the shared window opens Full Space.
        launch {
            DefaultWindowContainer { PicoTheme { Welcome() } }
            Stage(id = SPACE_ID, immersion = Immersion(0, 0, 100)) { PicoTheme { Survey() } }
        }
    }
}

@Composable
private fun Welcome() {
    val context = LocalContext.current
    val navigator = LocalSpatialNavigator.current
    val scope = rememberCoroutineScope()
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableIntStateOf(0) }
    val enter: () -> Unit = {
        scope.launch {
            try {
                val result = navigator.openStage(SPACE_ID, StageStyle.Mixed, Bundle(), UpperLimbRenderMode.Default)
                if (result != OpenStageResult.Allowed) error = R.string.stage_unavailable
            } catch (e: CancellationException) {
                throw e
            } catch (_: RuntimeException) {
                error = R.string.stage_unavailable
            } finally { busy = false }
        }
        Unit
    }
    val prompt = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { allowed ->
        if (allowed) enter() else {
            busy = false
            error = R.string.permission_denied
        }
    }
    Column(
        Modifier.fillMaxWidth().background(Surface, RoundedCornerShape(32.dp))
            .verticalScroll(rememberScrollState()).padding(horizontal = 32.dp, vertical = 26.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Endpoints()
        Text(stringResource(R.string.home_title), color = Ink, fontSize = 34.sp, fontWeight = FontWeight.SemiBold)
        Body(if (error == 0) R.string.home_hint else error)
        FlowRow(horizontalArrangement = Arrangement.spacedBy(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Control(if (busy) R.string.starting else R.string.start, !busy, true) {
                busy = true
                error = 0
                if (context.checkSelfPermission(SPATIAL_DATA) == PackageManager.PERMISSION_GRANTED) enter()
                else prompt.launch(SPATIAL_DATA)
            }
            if (error == R.string.permission_denied) {
                Control(R.string.permission_settings) {
                    val uri = Uri.fromParts("package", context.packageName, null)
                    context.startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, uri)
                        .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                }
            }
        }
        Body(R.string.home_scope)
    }
}

@Composable
private fun Endpoints() {
    Canvas(Modifier.width(164.dp).height(32.dp)) {
        val y = size.height * 0.5f
        val start = 8.dp.toPx()
        val end = size.width - start
        drawLine(Teal, Offset(start + 6.dp.toPx(), y), Offset(end, y), 2.dp.toPx())
        repeat(9) { i ->
            val x = start + (i + 1) * (end - start) / 10
            drawLine(Muted, Offset(x, y), Offset(x, y + (if (i == 4) 6.dp else 3.dp).toPx()), 1.dp.toPx())
        }
        drawCircle(Teal, 6.dp.toPx(), Offset(start, y), style = Stroke(2.dp.toPx()))
        drawCircle(Color(0xFFBA8645), 6.dp.toPx(), Offset(end, y))
    }
}

@Composable
private fun Body(resource: Int) = Text(stringResource(resource), color = Muted, fontSize = 18.sp)

@Composable
private fun Control(resource: Int, enabled: Boolean = true, primary: Boolean = false, action: () -> Unit) {
    Button(onClick = action, enabled = enabled, modifier = Modifier.sizeIn(minWidth = 70.dp, minHeight = 60.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = if (primary) Teal else Color(0xFFE1EBE7),
            contentColor = if (primary) Color.White else Ink,
        )) {
        Text(stringResource(resource), fontSize = 18.sp, fontWeight = FontWeight.Medium)
    }
}

internal data class TimedMark(val firstAnchor: String?, val seconds: Int = 3) {
    fun matches(reading: Reading): Boolean = reading.second == null && reading.first?.id == firstAnchor
}

@Composable
private fun Survey() {
    val context = LocalContext.current
    val navigator = LocalSpatialNavigator.current
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    val scope = rememberCoroutineScope()
    val session = remember { SurveySession() }
    var active by remember(lifecycle) { mutableStateOf(lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED)) }
    var sceneFailed by remember { mutableStateOf(false) }
    var timer by remember { mutableStateOf<TimedMark?>(null) }
    var missed by remember { mutableStateOf(false) }
    val permitted = context.checkSelfPermission(SPATIAL_DATA) == PackageManager.PERMISSION_GRANTED
    val reading = session.reading
    val result = reading.meters
    val canPlace = active && permitted && !sceneFailed && result == null && session.status.canArmTimer()
    val pending = timer
    val countdown = pending?.takeIf { canPlace && it.matches(reading) }?.seconds ?: 0
    val mark: () -> Unit = {
        missed = !session.place()
        timer = null
    }
    DisposableEffect(lifecycle) {
        val observer = LifecycleEventObserver { _, _ ->
            active = lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED)
            if (!active) timer = null
        }
        lifecycle.addObserver(observer)
        onDispose { lifecycle.removeObserver(observer) }
    }
    LaunchedEffect(active, permitted, sceneFailed) {
        if (active && permitted && !sceneFailed) session.run()
    }
    LaunchedEffect(pending, canPlace, reading.first?.id) {
        if (pending == null) return@LaunchedEffect
        if (!canPlace || !pending.matches(session.reading)) {
            timer = null
            return@LaunchedEffect
        }
        delay(1000)
        if (timer != pending) return@LaunchedEffect
        // A plane or its permission can disappear between the last recomposition and this tick.
        if (!active || sceneFailed || context.checkSelfPermission(SPATIAL_DATA) != PackageManager.PERMISSION_GRANTED ||
            !session.status.canArmTimer() || !pending.matches(session.reading)) {
            timer = null
        } else if (pending.seconds == 1) {
            mark()
        } else {
            timer = pending.copy(seconds = pending.seconds - 1)
        }
    }
    MeasureScene(first = reading.first?.point, second = reading.second?.point, aim = session.aim?.point,
        enabled = canPlace, onMark = mark, closeStage = {
            timer = null
            scope.launch { navigator.closeStage() }
        },
        onSceneUnavailable = { sceneFailed = true }) { onClose ->
        SurveyPanel(
            session, permitted, sceneFailed, canPlace, countdown, missed,
            onTimer = { timer = if (countdown == 0) TimedMark(session.reading.first?.id) else null; missed = false },
            onEdit = { timer = null; missed = false },
            onClose = onClose,
        )
    }
}

@Composable
private fun formattedLength(meters: Float, centimeters: Boolean): String {
    val locale = LocalConfiguration.current.locales[0]
    val formatter = remember(locale, centimeters) {
        NumberFormat.getNumberInstance(locale).apply {
            maximumFractionDigits = if (centimeters) 0 else 2
            minimumFractionDigits = maximumFractionDigits
        }
    }
    val value = if (centimeters) meters.toDouble() * 100.0 else meters.toDouble()
    return stringResource(if (centimeters) R.string.centimeters else R.string.meters, formatter.format(value))
}

@Composable
internal fun SurveyPanel(
    session: SurveySession, permitted: Boolean, sceneFailed: Boolean, canPlace: Boolean,
    countdown: Int, missed: Boolean, onTimer: () -> Unit, onEdit: () -> Unit, onClose: () -> Unit,
) {
    var centimeters by remember { mutableStateOf(false) }
    val reading = session.reading
    val result = reading.meters
    val reference = reading.referenceMeters
    val preview = if (canPlace) reading.previewMeters(session.freshAim()) else null
    val nearStart = reading.first != null && preview != null && preview < MIN_MARK_SEPARATION_METERS
    Column(
        Modifier.width(600.dp).heightIn(max = 430.dp)
            .background(Surface, RoundedCornerShape(30.dp)).verticalScroll(rememberScrollState()).padding(22.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        val heading = when {
            result != null -> formattedLength(result, centimeters)
            countdown > 0 -> stringResource(R.string.countdown, countdown)
            else -> stringResource(if (reading.first == null) R.string.point_start else R.string.point_end)
        }
        Text(heading, color = Ink, fontSize = 33.sp, fontWeight = FontWeight.SemiBold,
            modifier = Modifier.semantics { liveRegion = LiveRegionMode.Polite })
        if (reference != null) {
            val original = formattedLength(reference, centimeters)
            val difference = reading.differenceMeters
            val summary = if (difference == null) stringResource(R.string.reference_distance, original) else {
                val delta = if (difference > 0f && difference < MIN_MARK_SEPARATION_METERS) stringResource(R.string.sub_centimeter)
                    else formattedLength(difference, centimeters)
                stringResource(R.string.repeat_difference, original, delta)
            }
            Text(summary, color = Teal, fontSize = 20.sp, fontWeight = FontWeight.Medium)
        }
        if (preview != null) {
            val source = if (reading.first == null) R.string.head_to_plane else R.string.start_to_cursor
            val value = if (preview < MIN_MARK_SEPARATION_METERS) stringResource(R.string.sub_centimeter)
                else formattedLength(preview, centimeters)
            Text(stringResource(source, value), color = Teal, fontSize = 20.sp)
        }
        Body(when {
            sceneFailed -> R.string.stage_scene_failed
            !permitted -> R.string.permission_denied
            result != null && reference != null -> R.string.repeat_done
            result != null -> R.string.done_hint
            nearStart -> R.string.end_too_close
            missed && session.aim == null -> R.string.last_missed
            session.status == SurveyStatus.AIMING && reference != null -> R.string.repeat_hint
            session.status == SurveyStatus.AIMING -> R.string.stage_instruction
            else -> session.status.message()
        })
        FlowRow(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (result == null && permitted && !sceneFailed) {
                Control(if (countdown == 0) R.string.timer else R.string.cancel, canPlace, true, onTimer)
            }
            if (result != null && permitted && !sceneFailed) {
                Control(R.string.repeat_measure, primary = true) { onEdit(); session.beginRepeat() }
            }
            if (reading.first != null && result == null) {
                Control(R.string.undo_start) { onEdit(); session.undoStart() }
            }
            if (result != null) {
                Control(if (centimeters) R.string.cm_to_m else R.string.m_to_cm) { centimeters = !centimeters }
            }
            if (result != null || reference != null) {
                Control(R.string.new_measurement) { onEdit(); session.clear() }
            }
            Control(R.string.exit, action = onClose)
        }
    }
}

private fun SurveyStatus.canArmTimer() =
    this != SurveyStatus.INTERRUPTED && this != SurveyStatus.DENIED && this != SurveyStatus.UNSUPPORTED

private fun SurveyStatus.message() = when (this) {
    SurveyStatus.STARTING -> R.string.tracking_start
    SurveyStatus.SCANNING -> R.string.tracking_scan
    SurveyStatus.HEAD_UNAVAILABLE -> R.string.tracking_head
    SurveyStatus.OUTSIDE_SURFACE -> R.string.tracking_out
    SurveyStatus.AIMING -> R.string.tracking_aim
    SurveyStatus.INTERRUPTED -> R.string.tracking_lost
    SurveyStatus.DENIED -> R.string.permission_denied
    SurveyStatus.UNSUPPORTED -> R.string.tracking_unsupported
}

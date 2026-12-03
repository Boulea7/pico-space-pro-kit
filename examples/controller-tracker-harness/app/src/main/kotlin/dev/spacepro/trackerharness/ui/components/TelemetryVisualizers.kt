package dev.spacepro.trackerharness.ui.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.pico.spatial.ui.design.Text
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.DriftSeverity
import dev.spacepro.trackerharness.model.JointSnapshot
import dev.spacepro.trackerharness.model.SkeletonProjection
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.sin

/**
 * Compact status pill badge using calibrated translucent Cloud Crystal fills.
 */
@Composable
fun TelemetryBadge(
    label: String,
    accent: Color,
    fill: Color,
    modifier: Modifier = Modifier,
) {
    Box(
        modifier = modifier
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusPill),
                fill = fill,
                border = accent.copy(alpha = 0.72f),
            )
            .padding(horizontal = 12.dp, vertical = 6.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = label,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = accent,
        )
    }
}

/**
 * Smooth spring-animated horizontal analog meter with optional hysteresis markers (0.45 / 0.75).
 */
@Composable
fun AnalogMeterBar(
    label: String,
    value: Float,
    pressed: Boolean,
    accent: Color,
    pressedTag: String = "CLICK",
    showHysteresisMarkers: Boolean = false,
    modifier: Modifier = Modifier,
) {
    val clamped = value.coerceIn(0f, 1f)
    val animatedVal by animateFloatAsState(
        targetValue = clamped,
        animationSpec = spring(stiffness = Spring.StiffnessMediumLow, dampingRatio = Spring.DampingRatioNoBouncy),
        label = "analog_meter",
    )
    val barColor by animateColorAsState(
        targetValue = if (pressed) SpatialTokens.EmeraldAccent else accent,
        animationSpec = tween(durationMillis = 160),
        label = "analog_color",
    )

    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = label,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextSecondary,
            )
            Text(
                text = "${(clamped * 100).toInt()}%${if (pressed) " · $pressedTag" else ""}",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
                fontFamily = FontFamily.Monospace,
                color = barColor,
            )
        }
        Canvas(
            modifier = Modifier
                .fillMaxWidth()
                .height(14.dp),
        ) {
            val radius = CornerRadius(size.height / 2f, size.height / 2f)
            drawRoundRect(
                color = SpatialTokens.TrackFill,
                size = size,
                cornerRadius = radius,
            )
            if (animatedVal > 0.005f) {
                drawRoundRect(
                    color = barColor,
                    size = Size(size.width * animatedVal, size.height),
                    cornerRadius = radius,
                )
            }
            if (showHysteresisMarkers) {
                val releaseX = size.width * 0.45f
                val engageX = size.width * 0.75f
                drawLine(
                    color = SpatialTokens.AmberAccent.copy(alpha = 0.85f),
                    start = Offset(releaseX, 0f),
                    end = Offset(releaseX, size.height),
                    strokeWidth = 2.5f,
                )
                drawLine(
                    color = SpatialTokens.EmeraldAccent.copy(alpha = 0.9f),
                    start = Offset(engageX, 0f),
                    end = Offset(engageX, size.height),
                    strokeWidth = 2.5f,
                )
            }
        }
    }
}

/**
 * Animated 2D circular Thumbstick vector plot with deadzone ring, crosshair, and press halo.
 */
@Composable
fun ThumbstickReticleCanvas(
    x: Float,
    y: Float,
    pressed: Boolean,
    touched: Boolean,
    accent: Color,
    modifier: Modifier = Modifier,
) {
    val animX by animateFloatAsState(
        targetValue = x.coerceIn(-1f, 1f),
        animationSpec = spring(stiffness = Spring.StiffnessMedium),
        label = "stick_x",
    )
    val animY by animateFloatAsState(
        targetValue = y.coerceIn(-1f, 1f),
        animationSpec = spring(stiffness = Spring.StiffnessMedium),
        label = "stick_y",
    )

    Canvas(
        modifier = modifier
            .size(112.dp)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                fill = SpatialTokens.GlassCanvasWell,
                border = if (pressed) SpatialTokens.EmeraldAccent else SpatialTokens.GlassBorder,
            )
            .padding(8.dp),
    ) {
        val center = Offset(size.width / 2f, size.height / 2f)
        val radius = minOf(size.width, size.height) * 0.44f

        // Outer travel ring and inner deadzone ring
        drawCircle(
            color = SpatialTokens.GlassBorder,
            radius = radius,
            center = center,
            style = Stroke(width = 2.2f),
        )
        drawCircle(
            color = SpatialTokens.TrackFill,
            radius = radius * 0.22f,
            center = center,
            style = Stroke(width = 1.6f),
        )
        // Crosshair axes
        drawLine(
            color = SpatialTokens.TrackFill,
            start = Offset(center.x - radius, center.y),
            end = Offset(center.x + radius, center.y),
            strokeWidth = 1.5f,
        )
        drawLine(
            color = SpatialTokens.TrackFill,
            start = Offset(center.x, center.y - radius),
            end = Offset(center.x, center.y + radius),
            strokeWidth = 1.5f,
        )

        val dot = Offset(center.x + animX * radius, center.y - animY * radius)
        val dotColor = when {
            pressed -> SpatialTokens.EmeraldAccent
            touched -> accent
            else -> SpatialTokens.TextSecondary
        }

        drawLine(
            color = dotColor.copy(alpha = 0.75f),
            start = center,
            end = dot,
            strokeWidth = 3f,
            cap = StrokeCap.Round,
        )
        if (pressed || touched) {
            drawCircle(
                color = dotColor.copy(alpha = 0.28f),
                radius = 15f,
                center = dot,
            )
        }
        drawCircle(
            color = dotColor,
            radius = 7.5f,
            center = dot,
        )
    }
}

/**
 * Real-time animated HyperSense 50-500 Hz broadband LRA damped sine oscilloscope preview.
 */
@Composable
fun HapticWaveformCanvas(
    frequencyHz: Int,
    amplitude: Float,
    durationMs: Int,
    masterEnabled: Boolean,
    pulseCount: Int,
    modifier: Modifier = Modifier,
) {
    val infinite = rememberInfiniteTransition(label = "haptic_wave")
    val phaseShift by infinite.animateFloat(
        initialValue = 0f,
        targetValue = (2f * PI).toFloat(),
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 1600, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Restart,
        ),
        label = "wave_phase",
    )
    val animatedAmp by animateFloatAsState(
        targetValue = if (masterEnabled) amplitude.coerceIn(0.05f, 1f) else 0.04f,
        animationSpec = spring(stiffness = Spring.StiffnessMediumLow),
        label = "wave_amp",
    )
    val bandColor by animateColorAsState(
        targetValue = when {
            !masterEnabled -> SpatialTokens.TextMuted
            frequencyHz <= 110 -> SpatialTokens.VioletAccent
            frequencyHz <= 210 -> SpatialTokens.CyanAccent
            frequencyHz <= 360 -> SpatialTokens.EmeraldAccent
            else -> SpatialTokens.AmberAccent
        },
        animationSpec = tween(220),
        label = "wave_color",
    )

    Canvas(
        modifier = modifier
            .fillMaxWidth()
            .height(126.dp)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                fill = SpatialTokens.GlassCanvasWell,
                border = bandColor.copy(alpha = 0.55f),
            )
            .padding(horizontal = 14.dp, vertical = 12.dp),
    ) {
        val midY = size.height / 2f
        // Centerline & amplitude guide rails
        drawLine(
            color = SpatialTokens.TrackFill,
            start = Offset(0f, midY),
            end = Offset(size.width, midY),
            strokeWidth = 1.5f,
        )
        drawLine(
            color = SpatialTokens.TrackFill.copy(alpha = 0.45f),
            start = Offset(0f, size.height * 0.2f),
            end = Offset(size.width, size.height * 0.2f),
            strokeWidth = 1f,
        )
        drawLine(
            color = SpatialTokens.TrackFill.copy(alpha = 0.45f),
            start = Offset(0f, size.height * 0.8f),
            end = Offset(size.width, size.height * 0.8f),
            strokeWidth = 1f,
        )

        val cycles = 2.5f + ((frequencyHz - 50f) / 450f) * 14f
        val decayRate = 2.6f - ((durationMs.coerceIn(8, 200) - 8f) / 192f) * 1.8f
        val pulseBoost = if (pulseCount > 0) 1.0f else 0.82f
        val maxY = (size.height * 0.42f) * animatedAmp * pulseBoost
        val path = Path()
        val samples = 140
        for (i in 0..samples) {
            val t = i.toFloat() / samples.toFloat()
            val x = t * size.width
            val envelope = sin(t * PI).toFloat() * exp(-t * decayRate)
            val y = midY - sin(t * cycles * 2f * PI.toFloat() - phaseShift) * maxY * envelope * 1.45f
            if (i == 0) path.moveTo(x, y) else path.lineTo(x, y)
        }
        drawPath(
            path = path,
            color = bandColor.copy(alpha = 0.28f),
            style = Stroke(width = 8f, cap = StrokeCap.Round),
        )
        drawPath(
            path = path,
            color = bandColor,
            style = Stroke(width = 3.2f, cap = StrokeCap.Round),
        )
    }
}

/**
 * Interactive 24-joint anatomical stick-figure visualizer supporting Front 2D, Side 2D,
 * Top-Down XZ, and rotatable 3D Orbit projection with glowing beacons on Pelvis + Left/Right Ankle.
 */
@Composable
fun BodySkeletonCanvas(
    joints: Map<BodyJointId, JointSnapshot>,
    projection: SkeletonProjection,
    orbitYawDeg: Float,
    driftSeverity: DriftSeverity,
    modifier: Modifier = Modifier,
) {
    val animatedYaw by animateFloatAsState(
        targetValue = orbitYawDeg,
        animationSpec = spring(stiffness = Spring.StiffnessLow),
        label = "skeleton_orbit",
    )
    val infinite = rememberInfiniteTransition(label = "beacon_pulse")
    val beaconPulse by infinite.animateFloat(
        initialValue = 0.85f,
        targetValue = 1.35f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 1100, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse,
        ),
        label = "beacon_scale",
    )
    val anchorRingColor by animateColorAsState(
        targetValue = when (driftSeverity) {
            DriftSeverity.NOMINAL -> SpatialTokens.EmeraldAccent
            DriftSeverity.CAUTION -> SpatialTokens.AmberAccent
            DriftSeverity.WARNING -> SpatialTokens.CrimsonAccent
        },
        animationSpec = tween(250),
        label = "anchor_drift_color",
    )

    Canvas(
        modifier = modifier
            .fillMaxWidth()
            .height(276.dp)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                fill = SpatialTokens.GlassCanvasWell,
                border = anchorRingColor.copy(alpha = 0.45f),
            )
            .padding(16.dp),
    ) {
        val w = size.width
        val h = size.height
        val cx = w / 2f
        val floorY = h * 0.90f

        // Floor reference grid
        drawLine(
            color = SpatialTokens.TrackFill,
            start = Offset(w * 0.12f, floorY),
            end = Offset(w * 0.88f, floorY),
            strokeWidth = 2f,
        )
        drawLine(
            color = SpatialTokens.TrackFill.copy(alpha = 0.45f),
            start = Offset(cx, h * 0.08f),
            end = Offset(cx, floorY),
            strokeWidth = 1.4f,
        )

        if (joints.isEmpty()) {
            // Calm anatomical calibration silhouette outline while awaiting hardware frames
            val guideColor = SpatialTokens.TextMuted.copy(alpha = 0.45f)
            drawCircle(color = guideColor, radius = 16f, center = Offset(cx, h * 0.20f), style = Stroke(2.5f))
            drawLine(color = guideColor, start = Offset(cx, h * 0.27f), end = Offset(cx, h * 0.56f), strokeWidth = 3f)
            drawLine(color = guideColor, start = Offset(cx - 52f, h * 0.34f), end = Offset(cx + 52f, h * 0.34f), strokeWidth = 3f)
            drawLine(color = guideColor, start = Offset(cx, h * 0.56f), end = Offset(cx - 32f, h * 0.86f), strokeWidth = 3f)
            drawLine(color = guideColor, start = Offset(cx, h * 0.56f), end = Offset(cx + 32f, h * 0.86f), strokeWidth = 3f)
            // Highlight 3 expected tracker anchor rings
            listOf(
                Offset(cx, h * 0.56f),
                Offset(cx - 32f, h * 0.86f),
                Offset(cx + 32f, h * 0.86f),
            ).forEach { pt ->
                drawCircle(color = SpatialTokens.CyanAccent.copy(alpha = 0.45f), radius = 12f * beaconPulse, center = pt, style = Stroke(2.5f))
            }
            return@Canvas
        }

        // Normalize positions around pelvis X/Z so skeleton stays cleanly centered in the viewport
        val pelvisPos = joints[BodyJointId.PELVIS]?.position
        val refX = pelvisPos?.x ?: 0f
        val refZ = pelvisPos?.z ?: 0f
        val minY = joints.values.minOfOrNull { it.position.y } ?: 0f
        val maxY = joints.values.maxOfOrNull { it.position.y } ?: 1.7f
        val bodyHeight = (maxY - minY).coerceAtLeast(0.6f)
        val scale = (h * 0.78f) / bodyHeight
        val yawRad = animatedYaw * (PI.toFloat() / 180f)
        val cosY = cos(yawRad)
        val sinY = sin(yawRad)

        fun project(id: BodyJointId): Pair<Offset, Float>? {
            val p = joints[id]?.position ?: return null
            val rx = p.x - refX
            val ry = p.y - minY
            val rz = p.z - refZ
            return when (projection) {
                SkeletonProjection.FRONT_2D -> Offset(cx + rx * scale, floorY - ry * scale) to 1f
                SkeletonProjection.SIDE_2D -> Offset(cx + rz * scale, floorY - ry * scale) to 1f
                SkeletonProjection.TOP_DOWN -> Offset(cx + rx * scale, h * 0.50f - rz * scale) to 1f
                SkeletonProjection.ORBIT_3D -> {
                    val rotX = rx * cosY - rz * sinY
                    val rotZ = rx * sinY + rz * cosY
                    val depth = (2.8f / (2.8f - rotZ * 0.75f)).coerceIn(0.65f, 1.45f)
                    Offset(cx + rotX * scale * depth, floorY - ry * scale * depth) to depth
                }
            }
        }

        val projected = HashMap<BodyJointId, Pair<Offset, Float>>(joints.size)
        joints.keys.forEach { id ->
            project(id)?.let { projected[id] = it }
        }

        // Draw bones
        for ((fromId, toId) in BodyJointId.SKELETON_BONES) {
            val a = projected[fromId] ?: continue
            val b = projected[toId] ?: continue
            val isLowerAnchorChain = fromId == BodyJointId.PELVIS || toId == BodyJointId.LEFT_ANKLE || toId == BodyJointId.RIGHT_ANKLE
            drawLine(
                color = if (isLowerAnchorChain) SpatialTokens.CyanAccent.copy(alpha = 0.85f) else SpatialTokens.TextSecondary.copy(alpha = 0.75f),
                start = a.first,
                end = b.first,
                strokeWidth = if (isLowerAnchorChain) 4.5f else 3.2f,
                cap = StrokeCap.Round,
            )
        }

        // Draw all 24 joints with glowing anchor beacons on Pelvis (#0), Left Ankle (#7), Right Ankle (#8)
        projected.forEach { (id, pt) ->
            val (offset, depth) = pt
            if (id.isPrimaryTrackerAnchor) {
                val beaconColor = if (id == BodyJointId.PELVIS) anchorRingColor else SpatialTokens.CyanAccent
                drawCircle(
                    color = beaconColor.copy(alpha = 0.25f),
                    radius = 16f * depth * beaconPulse,
                    center = offset,
                )
                drawCircle(
                    color = beaconColor,
                    radius = 11f * depth,
                    center = offset,
                    style = Stroke(width = 3f),
                )
                drawCircle(
                    color = SpatialTokens.TextPrimary,
                    radius = 4.5f * depth,
                    center = offset,
                )
            } else {
                val r = if (id == BodyJointId.HEAD) 9f * depth else 4.5f * depth
                drawCircle(
                    color = if (id == BodyJointId.HEAD) SpatialTokens.VioletAccent else SpatialTokens.TextPrimary.copy(alpha = 0.9f),
                    radius = r,
                    center = offset,
                )
            }
        }
    }
}

/**
 * Animated protective pulse ring showing live OnBackInvokedCallback interception status.
 */
@Composable
fun BackShieldRing(
    armed: Boolean,
    interceptedCount: Int,
    armedLabel: String = "SHIELD",
    openLabel: String = "OPEN",
    modifier: Modifier = Modifier,
) {
    val infinite = rememberInfiniteTransition(label = "back_shield")
    val pulse by infinite.animateFloat(
        initialValue = 0.88f,
        targetValue = 1.05f,
        animationSpec = infiniteRepeatable(
            animation = tween(durationMillis = 1200, easing = FastOutSlowInEasing),
            repeatMode = RepeatMode.Reverse,
        ),
        label = "shield_pulse",
    )
    val ringColor by animateColorAsState(
        targetValue = if (armed) SpatialTokens.EmeraldAccent else SpatialTokens.AmberAccent,
        animationSpec = tween(220),
        label = "shield_color",
    )

    Box(
        modifier = modifier.size(128.dp),
        contentAlignment = Alignment.Center,
    ) {
        Canvas(modifier = Modifier.size(128.dp)) {
            val center = Offset(size.width / 2f, size.height / 2f)
            val outer = size.minDimension * 0.44f * (if (armed) pulse else 1f)
            drawCircle(
                color = ringColor.copy(alpha = 0.16f),
                radius = outer,
                center = center,
            )
            drawCircle(
                color = ringColor,
                radius = size.minDimension * 0.40f,
                center = center,
                style = Stroke(width = 5f),
            )
        }
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Text(
                text = interceptedCount.toString(),
                fontSize = SpatialTokens.DisplaySize,
                fontWeight = SpatialTokens.StrongWeight,
                fontFamily = FontFamily.Monospace,
                color = ringColor,
            )
            Text(
                text = if (armed) armedLabel else openLabel,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextSecondary,
            )
        }
    }
}

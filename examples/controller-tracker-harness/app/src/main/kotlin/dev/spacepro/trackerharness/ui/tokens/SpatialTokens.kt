package dev.spacepro.trackerharness.ui.tokens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * Calibrated PICO OS 6 Cloud Crystal & Spatial Ergonomics Design Tokens.
 *
 * Strictly enforces:
 * - >= 60.dp eye-gaze + pinch minimum hit targets (SP-ERG-001)
 * - >= 16.dp spacing between interactive controls, >= 24.dp before destructive actions (SP-ERG-002)
 * - Translucent single-layer Cloud Crystal glass (zero opaque #fff/#000 slabs, CE-001)
 * - Concentric radii (32.dp window -> 22.dp panel -> 16.dp control)
 * - Medium+ spatial typography (>= 17.sp body, >= 14.sp metadata, CE-002)
 */
object SpatialTokens {
    val HitMin: Dp = 60.dp
    val GapMin: Dp = 16.dp
    val DestructiveGap: Dp = 24.dp
    val SectionGap: Dp = 20.dp
    val WindowPadding: Dp = 24.dp
    val CardPadding: Dp = 20.dp
    val RailWidth: Dp = 128.dp

    val RadiusWindow: Dp = 32.dp
    val RadiusPanel: Dp = 22.dp
    val RadiusControl: Dp = 16.dp
    val RadiusPill: Dp = 999.dp

    // Calibrated Cloud Crystal frosted glass fills (translucent, never opaque black/white)
    val GlassWindow: Color = Color(0xA6101929)
    val GlassSurface: Color = Color(0x8A18253A)
    val GlassElevated: Color = Color(0xBA1E2E47)
    val GlassPill: Color = Color(0xC2131E30)
    val GlassCanvasWell: Color = Color(0x990D1626)
    val GlassBorder: Color = Color(0x3DBAD8FF)
    val GlassReflection = Brush.linearGradient(
        0f to Color(0xBBF7FCFA),
        .20f to Color(0x5CEBF4F1),
        .42f to Color.Transparent,
        .78f to Color.Transparent,
        1f to Color(0x54D5E5E2),
    )

    // High-contrast legibility text tokens
    val TextPrimary: Color = Color(0xF7F4F8FF)
    val TextSecondary: Color = Color(0xD6C8D8F2)
    val TextMuted: Color = Color(0xB89FB6DA)

    // Semantic telemetry accents
    val CyanAccent: Color = Color(0xFF38BDF8)
    val CyanTint: Color = Color(0x3338BDF8)
    val EmeraldAccent: Color = Color(0xFF34D399)
    val EmeraldTint: Color = Color(0x3334D399)
    val AmberAccent: Color = Color(0xFFFBBF24)
    val AmberTint: Color = Color(0x38F59E0B)
    val CrimsonAccent: Color = Color(0xFFFB7185)
    val CrimsonTint: Color = Color(0x40F43F5E)
    val VioletAccent: Color = Color(0xFFA78BFA)
    val VioletTint: Color = Color(0x338B5CF6)

    val TrackFill: Color = Color(0x4794A3B8)

    // Calm spatial typography scale (Medium+ prevents micro-OLED shimmer)
    val DisplaySize = 24.sp
    val TitleSize = 19.sp
    val BodySize = 17.sp
    val MetaSize = 14.sp
    val BodyWeight: FontWeight = FontWeight.Medium
    val StrongWeight: FontWeight = FontWeight.SemiBold
}

fun Modifier.spatialHitTarget(): Modifier =
    this.sizeIn(minWidth = SpatialTokens.HitMin, minHeight = SpatialTokens.HitMin)

fun Modifier.spatialGlassSurface(
    shape: Shape = RoundedCornerShape(SpatialTokens.RadiusPanel),
    fill: Color = SpatialTokens.GlassSurface,
    border: Color = SpatialTokens.GlassBorder,
    borderWidth: Dp = 1.dp,
): Modifier =
    this
        .clip(shape)
        .background(fill)
        .border(
            width = borderWidth,
            brush = if (border == SpatialTokens.GlassBorder) SpatialTokens.GlassReflection else SolidColor(border),
            shape = shape,
        )

package com.example.spacepro.tokens

import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.sizeIn
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * Reusable PICO OS 6 Cloud Crystal & visionOS -> PICO Space Pro Spatial Ergonomics Tokens.
 *
 * Guarantees across Shared Space and Full Space screens:
 * - >= 60.dp eye-gaze + pinch hit targets (SP-ERG-001)
 * - >= 16.dp spacing between adjacent interactive controls (SP-ERG-002)
 * - >= 24.dp separation before destructive actions
 * - Single-layer Cloud Crystal translucent glass (zero opaque #fff/#000 slabs, CE-001)
 * - Concentric corner geometry (window 32.dp -> panel 22.dp -> control 16.dp)
 * - Calm arm's-length typography (>= 17.sp body Medium+, >= 15.sp metadata, CE-002)
 */
object SpatialTokens {
    // 1. Spatial Ergonomics Geometry
    val HitMin: Dp = 60.dp
    val GapMin: Dp = 16.dp
    val DestructiveGap: Dp = 24.dp
    val SectionGap: Dp = 24.dp
    val WindowPadding: Dp = 24.dp
    val CardPadding: Dp = 20.dp
    val SubwindowWidth: Dp = 360.dp

    // 2. Concentric Radii (outer = inner + inset)
    val RadiusWindow: Dp = 32.dp
    val RadiusPanel: Dp = 22.dp
    val RadiusControl: Dp = 16.dp
    val RadiusPill: Dp = 999.dp

    // 3. Cloud Crystal Calibrated Frosted Glass Palette (never opaque #fff/#000 slabs)
    val GlassWindow: Color = Color(0xF4FEFEFD)
    val GlassSurface: Color = Color(0xFFF1F2EF)
    val GlassElevated: Color = Color(0xF3FCFCFB)
    val GlassPill: Color = Color(0xB5E8EEEB)
    val FaceLight = Brush.linearGradient(
        0f to Color.White.copy(alpha = .32f),
        .42f to Color.Transparent,
        .76f to Color.Transparent,
        1f to Color(0x26EDF9F5),
    )
    val EdgeLight = Brush.linearGradient(
        0f to Color.White,
        .16f to Color.White.copy(alpha = .82f),
        .40f to Color.White.copy(alpha = .10f),
        .56f to Color.Transparent,
        .75f to Color.Transparent,
        1f to Color(0x8EF8FFFD),
    )

    // 4. Semantic Foreground & High-Contrast Action Palette (CE-014)
    val TextPrimary: Color = Color(0xFF252928)
    val TextSecondary: Color = Color(0xFF4D5551)
    val TextMuted: Color = Color(0xFF58635D)

    val AccentSurface: Color = Color(0xFF303C37)
    val AccentInk: Color = Color(0xFFF9FAF8)
    val OkSurface: Color = Color(0xFFE2EEE5)
    val OkInk: Color = Color(0xFF325740)
    val DangerSurface: Color = Color(0xFFF3E6E2)
    val DangerInk: Color = Color(0xFF96392F)

    // 5. Calm Spatial Typography Scale (Medium+ avoids micro-OLED shimmer)
    val DisplaySize = 34.sp
    val TitleSize = 22.sp
    val BodySize = 17.sp
    val MetaSize = 15.sp
    val BodyWeight: FontWeight = FontWeight.Medium
    val StrongWeight: FontWeight = FontWeight.SemiBold

    // 6. Calibrated Cloud Crystal Spring Motion
    fun <T> contentSpring() = spring<T>(
        dampingRatio = Spring.DampingRatioNoBouncy,
        stiffness = Spring.StiffnessMediumLow,
    )
}

/** Enforces the 60.dp x 60.dp eye-gaze + pinch minimum hit target on interactive controls. */
fun Modifier.spatialHitTarget(): Modifier =
    this.sizeIn(minWidth = SpatialTokens.HitMin, minHeight = SpatialTokens.HitMin)

/** A softbox reflects from the upper left and a weaker light catches the opposite edge. */
fun Modifier.spatialGlassSurface(
    shape: Shape = RoundedCornerShape(SpatialTokens.RadiusPanel),
    fill: Color = SpatialTokens.GlassSurface,
    opaque: Boolean = false,
): Modifier {
    if (opaque) return this.clip(shape).background(fill.copy(alpha = 1f))
    return this
        .shadow(2.dp, shape, clip = false, ambientColor = Color(0x2426312B), spotColor = Color(0x2A26312B))
        .clip(shape)
        .background(fill)
        .background(SpatialTokens.FaceLight)
        .border(width = 1.dp, brush = SpatialTokens.EdgeLight, shape = shape)
}

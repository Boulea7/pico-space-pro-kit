package dev.spacepro.trackerharness.ui.screens

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.pico.spatial.ui.design.Text
import dev.spacepro.trackerharness.i18n.HarnessCopy
import dev.spacepro.trackerharness.model.ControllerSideSnapshot
import dev.spacepro.trackerharness.model.ControllerTelemetryState
import dev.spacepro.trackerharness.model.InputTier
import dev.spacepro.trackerharness.ui.components.AnalogMeterBar
import dev.spacepro.trackerharness.ui.components.TelemetryBadge
import dev.spacepro.trackerharness.ui.components.ThumbstickReticleCanvas
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import java.util.Locale

@Composable
fun ControllersPanel(
    state: ControllerTelemetryState,
    copy: HarnessCopy,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
    ) {
        // Provider telemetry status bar
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(
                    text = "ControllerTrackingProvider · ${state.supportState} / ${state.providerState}",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = "HMD=${state.hmdActive} · Eye=${state.eyeTrackingActive} · Hand=${state.handTrackingActive} · HID=${if (state.externalHidConnected) state.externalHidName else "—"}",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextSecondary,
                )
            }
            TelemetryBadge(
                label = "${copy.activeTierBadge}: T${state.activeTier.level}",
                accent = SpatialTokens.CyanAccent,
                fill = SpatialTokens.CyanTint,
            )
        }

        // Side-by-side Left & Right 6DoF Space Controller cards
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            ControllerCard(
                title = copy.leftControllerTitle,
                primaryBtnName = "X",
                secondaryBtnName = "Y (Back)",
                snapshot = state.left,
                accent = SpatialTokens.CyanAccent,
                copy = copy,
                modifier = Modifier.weight(1f),
            )
            ControllerCard(
                title = copy.rightControllerTitle,
                primaryBtnName = "A",
                secondaryBtnName = "B (Back)",
                snapshot = state.right,
                accent = SpatialTokens.EmeraldAccent,
                copy = copy,
                modifier = Modifier.weight(1f),
            )
        }

        // 5-Tier Progressive Input Fallback Indicator
        FiveTierFallbackCard(
            state = state,
            copy = copy,
        )
    }
}

@Composable
private fun ControllerCard(
    title: String,
    primaryBtnName: String,
    secondaryBtnName: String,
    snapshot: ControllerSideSnapshot,
    accent: Color,
    copy: HarnessCopy,
    modifier: Modifier = Modifier,
) {
    val borderColor by animateColorAsState(
        targetValue = if (snapshot.connected) accent.copy(alpha = 0.72f) else SpatialTokens.GlassBorder,
        animationSpec = tween(220),
        label = "ctrl_border",
    )

    Column(
        modifier = modifier
            .spatialGlassSurface(border = borderColor)
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = title,
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            TelemetryBadge(
                label = if (snapshot.connected) "${copy.connectedBadge} · ${snapshot.sampleRateHz} Hz" else copy.standbyBadge,
                accent = if (snapshot.connected) SpatialTokens.EmeraldAccent else SpatialTokens.TextMuted,
                fill = if (snapshot.connected) SpatialTokens.EmeraldTint else SpatialTokens.GlassCanvasWell,
            )
        }

        // Battery readout
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = copy.batteryLabel,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextSecondary,
            )
            val batteryText = snapshot.batteryPercent?.let { "$it%" } ?: copy.batteryUnavailable
            val batteryColor = when {
                snapshot.batteryPercent == null -> SpatialTokens.TextMuted
                snapshot.batteryPercent <= 20 -> SpatialTokens.CrimsonAccent
                snapshot.batteryPercent <= 45 -> SpatialTokens.AmberAccent
                else -> SpatialTokens.EmeraldAccent
            }
            Text(
                text = batteryText,
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.StrongWeight,
                fontFamily = FontFamily.Monospace,
                color = batteryColor,
            )
        }

        // 6DoF Pose readout
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface(
                    shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                    fill = SpatialTokens.GlassCanvasWell,
                )
                .padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            Text(
                text = "${copy.positionLabel}: ${fmt3(snapshot.position.x, snapshot.position.y, snapshot.position.z)}",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                fontFamily = FontFamily.Monospace,
                color = SpatialTokens.TextPrimary,
            )
            Text(
                text = "${copy.quatLabel}: ${fmt4(snapshot.rotation.x, snapshot.rotation.y, snapshot.rotation.z, snapshot.rotation.w)}",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                fontFamily = FontFamily.Monospace,
                color = SpatialTokens.TextSecondary,
            )
            Text(
                text = "${copy.eulerLabel}: ${fmtDeg(snapshot.eulerDeg.pitch, snapshot.eulerDeg.yaw, snapshot.eulerDeg.roll)}",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                fontFamily = FontFamily.Monospace,
                color = accent,
            )
        }

        // Analog Trigger + Grip bars
        AnalogMeterBar(
            label = copy.triggerLabel,
            value = snapshot.triggerValue,
            pressed = snapshot.triggerPressed,
            accent = accent,
            pressedTag = copy.clickTag,
            showHysteresisMarkers = true,
        )
        AnalogMeterBar(
            label = copy.gripLabel,
            value = snapshot.gripValue,
            pressed = snapshot.gripPressed,
            accent = SpatialTokens.VioletAccent,
            pressedTag = copy.clickTag,
        )

        // Thumbstick 2D Reticle + Face buttons
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            ThumbstickReticleCanvas(
                x = snapshot.thumbstickX,
                y = snapshot.thumbstickY,
                pressed = snapshot.thumbstickPressed,
                touched = snapshot.thumbstickTouched,
                accent = accent,
            )
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Text(
                    text = "${copy.thumbstickLabel}: (${fmt2(snapshot.thumbstickX)}, ${fmt2(snapshot.thumbstickY)})",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = copy.faceButtonsLabel,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    FaceButtonPill(
                        label = primaryBtnName,
                        pressed = snapshot.primaryButtonPressed,
                        touched = snapshot.primaryButtonTouched,
                        accent = accent,
                    )
                    FaceButtonPill(
                        label = secondaryBtnName,
                        pressed = snapshot.secondaryButtonPressed,
                        touched = snapshot.secondaryButtonTouched,
                        accent = SpatialTokens.AmberAccent,
                    )
                }
            }
        }
    }
}

@Composable
private fun FaceButtonPill(
    label: String,
    pressed: Boolean,
    touched: Boolean,
    accent: Color,
) {
    val activeColor = when {
        pressed -> SpatialTokens.EmeraldAccent
        touched -> accent
        else -> SpatialTokens.TextMuted
    }
    val fill = when {
        pressed -> SpatialTokens.EmeraldTint
        touched -> accent.copy(alpha = 0.22f)
        else -> SpatialTokens.GlassCanvasWell
    }
    TelemetryBadge(
        label = "$label${if (pressed) " ●" else if (touched) " ○" else ""}",
        accent = activeColor,
        fill = fill,
    )
}

@Composable
private fun FiveTierFallbackCard(
    state: ControllerTelemetryState,
    copy: HarnessCopy,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            text = copy.fallbackLadderTitle,
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.fallbackLadderDesc,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )

        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            InputTier.entries.forEach { tier ->
                val isActive = tier == state.activeTier
                val isReady = when (tier) {
                    InputTier.EYE_PINCH -> state.eyeTrackingActive || state.handTrackingActive
                    InputTier.DIRECT_HAND -> state.handTrackingActive
                    InputTier.SPACE_CONTROLLER -> state.left.connected || state.right.connected
                    InputTier.KEYBOARD_MOUSE_GAMEPAD -> state.externalHidConnected
                    InputTier.VOICE_CHIPS -> true
                }
                val rowFill by animateColorAsState(
                    targetValue = if (isActive) SpatialTokens.CyanTint else SpatialTokens.GlassCanvasWell,
                    animationSpec = tween(220),
                    label = "tier_fill",
                )
                val rowBorder by animateColorAsState(
                    targetValue = if (isActive) SpatialTokens.CyanAccent else SpatialTokens.GlassBorder,
                    animationSpec = tween(220),
                    label = "tier_border",
                )

                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .spatialGlassSurface(
                            shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                            fill = rowFill,
                            border = rowBorder,
                        )
                        .padding(horizontal = 16.dp, vertical = 12.dp),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Column(
                        modifier = Modifier.weight(1f),
                        verticalArrangement = Arrangement.spacedBy(2.dp),
                    ) {
                        Text(
                            text = copy.tierNames[tier].orEmpty(),
                            fontSize = SpatialTokens.BodySize,
                            fontWeight = if (isActive) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                            color = SpatialTokens.TextPrimary,
                        )
                        Text(
                            text = if (tier == InputTier.KEYBOARD_MOUSE_GAMEPAD && state.externalHidConnected) {
                                "${copy.tierHints[tier]} · ${state.externalHidName}"
                            } else {
                                copy.tierHints[tier].orEmpty()
                            },
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.BodyWeight,
                            color = SpatialTokens.TextSecondary,
                        )
                    }
                    TelemetryBadge(
                        label = when {
                            isActive -> copy.activeTierBadge
                            isReady -> copy.connectedBadge
                            else -> copy.standbyBadge
                        },
                        accent = when {
                            isActive -> SpatialTokens.CyanAccent
                            isReady -> SpatialTokens.EmeraldAccent
                            else -> SpatialTokens.TextMuted
                        },
                        fill = when {
                            isActive -> SpatialTokens.CyanTint
                            isReady -> SpatialTokens.EmeraldTint
                            else -> SpatialTokens.GlassSurface
                        },
                    )
                }
            }
        }
    }
}

private fun fmt2(v: Float): String = String.format(Locale.US, "%+.2f", v)

private fun fmt3(x: Float, y: Float, z: Float): String =
    String.format(Locale.US, "(%+.2f, %+.2f, %+.2f)", x, y, z)

private fun fmt4(x: Float, y: Float, z: Float, w: Float): String =
    String.format(Locale.US, "(%+.2f, %+.2f, %+.2f, %+.2f)", x, y, z, w)

private fun fmtDeg(p: Float, y: Float, r: Float): String =
    String.format(Locale.US, "%+.1f° / %+.1f° / %+.1f°", p, y, r)

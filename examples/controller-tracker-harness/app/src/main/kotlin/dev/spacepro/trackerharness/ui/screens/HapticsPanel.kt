package dev.spacepro.trackerharness.ui.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.Text
import dev.spacepro.trackerharness.i18n.HarnessCopy
import dev.spacepro.trackerharness.model.HapticPresetId
import dev.spacepro.trackerharness.model.HapticTarget
import dev.spacepro.trackerharness.model.HapticTesterState
import dev.spacepro.trackerharness.spatial.SpatialHapticFeedback
import dev.spacepro.trackerharness.ui.components.HapticWaveformCanvas
import dev.spacepro.trackerharness.ui.components.TelemetryBadge
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import dev.spacepro.trackerharness.ui.tokens.spatialHitTarget

@Composable
fun HapticsPanel(
    state: HapticTesterState,
    copy: HarnessCopy,
    haptic: SpatialHapticFeedback,
    onToggleMaster: (Boolean) -> Unit,
    onSelectTarget: (HapticTarget) -> Unit,
    onApplyPreset: (HapticPresetId) -> Unit,
    onAdjustFrequency: (Int) -> Unit,
    onSetFrequency: (Int) -> Unit,
    onAdjustAmplitude: (Float) -> Unit,
    onAdjustDuration: (Int) -> Unit,
    onFirePulse: () -> Unit,
    onRunSweep: () -> Unit,
    onStopAll: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
    ) {
        // Zero Hover Buzz Redline Card + Master Enable Toggle
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface(
                    fill = if (state.masterEnabled) SpatialTokens.EmeraldTint else SpatialTokens.AmberTint,
                    border = if (state.masterEnabled) SpatialTokens.EmeraldAccent.copy(alpha = 0.7f) else SpatialTokens.AmberAccent.copy(alpha = 0.7f),
                )
                .padding(SpatialTokens.CardPadding),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                Text(
                    text = copy.hapticsZeroHoverTitle,
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = copy.hapticsZeroHoverDesc,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
            }
            Spacer(modifier = Modifier.width(SpatialTokens.GapMin))
            Button(
                onClick = { onToggleMaster(!state.masterEnabled) },
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = if (state.masterEnabled) copy.hapticsMasterOn else copy.hapticsMasterMuted,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
        }

        // Live Waveform Oscilloscope + Target Channel Selector
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "${state.spec.frequencyHz} Hz · ${(state.spec.amplitude * 100).toInt()}% (SDK ${state.spec.toSdkLevel()}/255) · ${state.spec.durationMs} ms",
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.CyanAccent,
                )
                TelemetryBadge(
                    label = "${copy.zeroHoverBadge} #${state.pulseCount}",
                    accent = SpatialTokens.EmeraldAccent,
                    fill = SpatialTokens.EmeraldTint,
                )
            }

            HapticWaveformCanvas(
                frequencyHz = state.spec.frequencyHz,
                amplitude = state.spec.amplitude,
                durationMs = state.spec.durationMs,
                masterEnabled = state.masterEnabled,
                pulseCount = state.pulseCount,
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = copy.hapticsTargetLabel,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
                HapticTarget.entries.forEach { target ->
                    val selected = target == state.spec.target
                    Button(
                        onClick = { onSelectTarget(target) },
                        modifier = Modifier.spatialHitTarget(),
                    ) {
                        Text(
                            text = if (selected) "● ${copy.targetLabels[target]}" else copy.targetLabels[target].orEmpty(),
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = if (selected) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                        )
                    }
                }
            }
        }

        // Curated 50-500 Hz Band Presets (2 x 2 grid with >= 16.dp spacing)
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Text(
                text = copy.hapticsPresetsTitle,
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            val presets = HapticPresetId.entries
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
            ) {
                PresetCard(presets[0], copy, onApplyPreset, Modifier.weight(1f))
                PresetCard(presets[1], copy, onApplyPreset, Modifier.weight(1f))
            }
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
            ) {
                PresetCard(presets[2], copy, onApplyPreset, Modifier.weight(1f))
                PresetCard(presets[3], copy, onApplyPreset, Modifier.weight(1f))
            }
        }

        // Custom Stepped Tuning + Fire / Sweep / Stop Controls
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Text(
                text = copy.customTuneTitle,
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )

            // Frequency controls
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "${copy.freqLabel}: ${state.spec.frequencyHz} Hz",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                    modifier = Modifier.weight(1f),
                )
                Button(onClick = { onAdjustFrequency(-25) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "-25 Hz", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
                Button(onClick = { onAdjustFrequency(25) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "+25 Hz", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
                Button(onClick = { onSetFrequency(50) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "50 Hz", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.BodyWeight)
                }
                Button(onClick = { onSetFrequency(500) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "500 Hz", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.BodyWeight)
                }
            }

            // Amplitude controls
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "${copy.ampLabel}: ${(state.spec.amplitude * 100).toInt()}% (SDK ${state.spec.toSdkLevel()}/255)",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                    modifier = Modifier.weight(1f),
                )
                Button(onClick = { onAdjustAmplitude(-0.10f) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "-10%", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
                Button(onClick = { onAdjustAmplitude(0.10f) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "+10%", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
            }

            // Duration controls
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "${copy.durLabel}: ${state.spec.durationMs} ms",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                    modifier = Modifier.weight(1f),
                )
                Button(onClick = { onAdjustDuration(-6) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "-6 ms", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
                Button(onClick = { onAdjustDuration(10) }, modifier = Modifier.spatialHitTarget()) {
                    Text(text = "+10 ms", fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.StrongWeight)
                }
            }

            // Trigger / Sweep / Emergency Stop (separated by DestructiveGap = 24.dp)
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.DestructiveGap),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = onFirePulse,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.firePulseButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = onRunSweep,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = if (state.sweepRunning) "${copy.sweepRunningButton} (${state.sweepCurrentHz} Hz)" else copy.sweepButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = onStopAll,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.stopHapticsButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }

        // Recent Pulse History
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Text(
                text = "${copy.recentPulsesTitle} (${haptic.javaClass.simpleName})",
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            if (state.recentPulses.isEmpty()) {
                Text(
                    text = copy.noPulsesYet,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextMuted,
                )
            } else {
                state.recentPulses.forEach { rec ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .spatialGlassSurface(
                                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                                fill = SpatialTokens.GlassCanvasWell,
                            )
                            .padding(horizontal = 14.dp, vertical = 10.dp),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text(
                            text = "#${rec.id} · ${rec.timestampLabel} · ${copy.targetLabels[rec.target]}",
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.BodyWeight,
                            fontFamily = FontFamily.Monospace,
                            color = SpatialTokens.TextSecondary,
                        )
                        Text(
                            text = "${rec.frequencyHz} Hz · ${(rec.amplitude * 100).toInt()}% · ${rec.durationMs} ms",
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.StrongWeight,
                            fontFamily = FontFamily.Monospace,
                            color = SpatialTokens.CyanAccent,
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun PresetCard(
    preset: HapticPresetId,
    copy: HarnessCopy,
    onApplyPreset: (HapticPresetId) -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                fill = SpatialTokens.GlassCanvasWell,
            )
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Text(
            text = copy.presetTitles[preset].orEmpty(),
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.presetBands[preset].orEmpty(),
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Button(
            onClick = { onApplyPreset(preset) },
            modifier = Modifier.spatialHitTarget(),
        ) {
            Text(
                text = "${preset.frequencyHz} Hz · ${preset.durationMs} ms",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
    }
}

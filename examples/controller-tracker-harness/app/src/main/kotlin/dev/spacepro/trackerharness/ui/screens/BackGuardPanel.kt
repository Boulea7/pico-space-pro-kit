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
import dev.spacepro.trackerharness.model.BackGuardState
import dev.spacepro.trackerharness.model.BackSource
import dev.spacepro.trackerharness.ui.components.BackShieldRing
import dev.spacepro.trackerharness.ui.components.TelemetryBadge
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import dev.spacepro.trackerharness.ui.tokens.spatialHitTarget

@Composable
fun BackGuardPanel(
    state: BackGuardState,
    copy: HarnessCopy,
    onToggleArmed: (Boolean) -> Unit,
    onOpenTestModal: () -> Unit,
    onSimulateBack: (BackSource) -> Unit,
    onResetCounters: () -> Unit,
    onIntentionalExit: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
    ) {
        // Shield Status Hero Card
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface(
                    fill = if (state.guardArmed) SpatialTokens.EmeraldTint else SpatialTokens.AmberTint,
                    border = if (state.guardArmed) SpatialTokens.EmeraldAccent.copy(alpha = 0.8f) else SpatialTokens.AmberAccent.copy(alpha = 0.8f),
                )
                .padding(SpatialTokens.CardPadding),
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            BackShieldRing(
                armed = state.guardArmed,
                interceptedCount = state.interceptedCount,
                armedLabel = copy.shieldArmedTag,
                openLabel = copy.shieldOpenTag,
            )

            Column(
                modifier = Modifier.weight(1f),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Text(
                    text = if (state.guardArmed) copy.backShieldArmedTitle else copy.backShieldDisarmedTitle,
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = copy.backShieldDesc,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )

                Row(
                    horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    TelemetryBadge(
                        label = "${copy.leftYLabel}: ${state.leftYCount}",
                        accent = SpatialTokens.CyanAccent,
                        fill = SpatialTokens.GlassCanvasWell,
                    )
                    TelemetryBadge(
                        label = "${copy.rightBLabel}: ${state.rightBCount}",
                        accent = SpatialTokens.EmeraldAccent,
                        fill = SpatialTokens.GlassCanvasWell,
                    )
                    TelemetryBadge(
                        label = "${copy.systemBackLabel}: ${state.systemBackCount}",
                        accent = SpatialTokens.VioletAccent,
                        fill = SpatialTokens.GlassCanvasWell,
                    )
                }
            }
        }

        // Interactive Verification Actions
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = { onToggleArmed(!state.guardArmed) },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = if (state.guardArmed) copy.disarmShieldButton else copy.armShieldButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = onOpenTestModal,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.openTestModalButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = { onSimulateBack(BackSource.LEFT_Y) },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.simulateLeftYButton,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.BodyWeight,
                    )
                }
                Button(
                    onClick = { onSimulateBack(BackSource.RIGHT_B) },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.simulateRightBButton,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.BodyWeight,
                    )
                }
            }

            // Destructive / Exit actions separated by SpatialTokens.DestructiveGap (24.dp)
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.DestructiveGap),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = onResetCounters,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.resetBackLogButton,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.BodyWeight,
                    )
                }
                Spacer(modifier = Modifier.width(SpatialTokens.GapMin))
                Button(
                    onClick = onIntentionalExit,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.safeExitAppButton,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }

        // Live Interception Event Stream
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Text(
                text = "${copy.backLogTitle} (${copy.interceptedTotalLabel}: ${state.interceptedCount})",
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            if (state.events.isEmpty()) {
                Text(
                    text = copy.backLogWaiting,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
            } else {
                state.events.forEach { ev ->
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
                            text = "#${ev.seq} · ${ev.timestampLabel} · ${copy.backSourceLabels[ev.source]}",
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.StrongWeight,
                            fontFamily = FontFamily.Monospace,
                            color = SpatialTokens.TextPrimary,
                        )
                        TelemetryBadge(
                            label = if (ev.dismissedModal) copy.modalDismissedTag else copy.survivedTag,
                            accent = SpatialTokens.EmeraldAccent,
                            fill = SpatialTokens.EmeraldTint,
                        )
                    }
                }
            }
        }
    }
}

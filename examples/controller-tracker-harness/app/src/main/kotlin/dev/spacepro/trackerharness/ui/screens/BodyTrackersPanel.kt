package dev.spacepro.trackerharness.ui.screens

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.Text
import dev.spacepro.trackerharness.i18n.HarnessCopy
import dev.spacepro.trackerharness.i18n.HarnessI18n
import dev.spacepro.trackerharness.model.AppLanguage
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.BodyTrackerTelemetryState
import dev.spacepro.trackerharness.model.CalibrationStatus
import dev.spacepro.trackerharness.model.DriftSeverity
import dev.spacepro.trackerharness.model.JointSnapshot
import dev.spacepro.trackerharness.model.SkeletonProjection
import dev.spacepro.trackerharness.ui.components.BodySkeletonCanvas
import dev.spacepro.trackerharness.ui.components.TelemetryBadge
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import dev.spacepro.trackerharness.ui.tokens.spatialHitTarget
import java.util.Locale

@Composable
fun BodyTrackersPanel(
    state: BodyTrackerTelemetryState,
    language: AppLanguage,
    signalPreviewMode: Boolean,
    previewDriftInjected: Boolean,
    copy: HarnessCopy,
    onSelectProjection: (SkeletonProjection) -> Unit,
    onRotateOrbitYaw: (Float) -> Unit,
    onToggle24Table: () -> Unit,
    onTriggerCalibration: () -> Unit,
    onTogglePreviewDrift: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val driftFill by animateColorAsState(
        targetValue = when (state.drift.severity) {
            DriftSeverity.NOMINAL -> SpatialTokens.EmeraldTint
            DriftSeverity.CAUTION -> SpatialTokens.AmberTint
            DriftSeverity.WARNING -> SpatialTokens.CrimsonTint
        },
        animationSpec = tween(220),
        label = "drift_fill",
    )
    val driftAccent by animateColorAsState(
        targetValue = when (state.drift.severity) {
            DriftSeverity.NOMINAL -> SpatialTokens.EmeraldAccent
            DriftSeverity.CAUTION -> SpatialTokens.AmberAccent
            DriftSeverity.WARNING -> SpatialTokens.CrimsonAccent
        },
        animationSpec = tween(220),
        label = "drift_accent",
    )

    Column(
        modifier = modifier.fillMaxWidth(),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
    ) {
        // 1. Magnetic-Interference & Occlusion Drift Warning Banner + 1-Pinch 5s Calibration Trigger
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface(
                    fill = driftFill,
                    border = driftAccent.copy(alpha = 0.8f),
                )
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = when (state.drift.severity) {
                        DriftSeverity.NOMINAL -> copy.driftNominalTitle
                        DriftSeverity.CAUTION -> copy.driftCautionTitle
                        DriftSeverity.WARNING -> copy.driftWarningTitle
                    },
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                    modifier = Modifier.weight(1f),
                )
                TelemetryBadge(
                    label = copy.driftMetricsFormat(
                        state.drift.pelvisHeadYawDeltaDeg,
                        state.drift.maxAngularJumpDeg,
                    ),
                    accent = driftAccent,
                    fill = SpatialTokens.GlassCanvasWell,
                )
            }

            Text(
                text = copy.driftReasonText[state.drift.reason].orEmpty(),
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextPrimary,
            )
            Text(
                text = copy.driftGuidanceText,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextSecondary,
            )

            // 1-Pinch StartMotionTrackerCalibApp 5-second Calibration CTA
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = onTriggerCalibration,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = if (state.calibrationStatus == CalibrationStatus.COUNTDOWN) {
                            "${state.calibrationCountdownSec}s · ${copy.calibrate5sButton}"
                        } else {
                            copy.calibrate5sButton
                        },
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                if (signalPreviewMode) {
                    Button(
                        onClick = onTogglePreviewDrift,
                        modifier = Modifier.spatialHitTarget(),
                    ) {
                        Text(
                            text = if (previewDriftInjected) copy.clearDriftButton else copy.injectDriftButton,
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.StrongWeight,
                        )
                    }
                }
            }

            Text(
                text = HarnessI18n.calibrationNoteText(state.calibrationStatus, copy, state.calibrationCountdownSec) +
                    if (state.calibrationChannelNote.isNotEmpty()) " · [${state.calibrationChannelNote}]" else "",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                fontFamily = FontFamily.Monospace,
                color = SpatialTokens.TextSecondary,
            )
        }

        // 2. 3-Point Primary Tracker Anchor Cards: Pelvis (Waist #0), Left Ankle (#7), Right Ankle (#8)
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
                    text = copy.bodyAnchorsTitle,
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                )
                TelemetryBadge(
                    label = "${state.joints.size}/24 ${copy.jointsBadgeSuffix} · ${state.sampleRateHz} Hz · ${state.bodyStatus}",
                    accent = SpatialTokens.CyanAccent,
                    fill = SpatialTokens.CyanTint,
                )
            }

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
            ) {
                AnchorJointCard(
                    jointId = BodyJointId.PELVIS,
                    snapshot = state.joints[BodyJointId.PELVIS],
                    language = language,
                    accent = SpatialTokens.EmeraldAccent,
                    modifier = Modifier.weight(1f),
                )
                AnchorJointCard(
                    jointId = BodyJointId.LEFT_ANKLE,
                    snapshot = state.joints[BodyJointId.LEFT_ANKLE],
                    language = language,
                    accent = SpatialTokens.CyanAccent,
                    modifier = Modifier.weight(1f),
                )
                AnchorJointCard(
                    jointId = BodyJointId.RIGHT_ANKLE,
                    snapshot = state.joints[BodyJointId.RIGHT_ANKLE],
                    language = language,
                    accent = SpatialTokens.CyanAccent,
                    modifier = Modifier.weight(1f),
                )
            }
        }

        // 3. Interactive 2D/3D 24-Joint Skeleton Stick-Figure Visualizer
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
                    text = copy.skeletonVisualizerTitle,
                    fontSize = SpatialTokens.TitleSize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = "Body=${state.bodySupportState} · Motion=${state.motionSupportState}",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextSecondary,
                )
            }

            BodySkeletonCanvas(
                joints = state.joints,
                projection = state.projection,
                orbitYawDeg = state.orbitYawDeg,
                driftSeverity = state.drift.severity,
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                SkeletonProjection.entries.forEach { proj ->
                    val selected = proj == state.projection
                    Button(
                        onClick = { onSelectProjection(proj) },
                        modifier = Modifier.spatialHitTarget(),
                    ) {
                        Text(
                            text = if (selected) "● ${copy.projectionLabels[proj]}" else copy.projectionLabels[proj].orEmpty(),
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = if (selected) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                        )
                    }
                }
            }

            if (state.projection == SkeletonProjection.ORBIT_3D) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Button(onClick = { onRotateOrbitYaw(-20f) }, modifier = Modifier.spatialHitTarget()) {
                        Text(text = copy.rotateLeftButton, fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.BodyWeight)
                    }
                    Button(onClick = { onRotateOrbitYaw(20f) }, modifier = Modifier.spatialHitTarget()) {
                        Text(text = copy.rotateRightButton, fontSize = SpatialTokens.MetaSize, fontWeight = SpatialTokens.BodyWeight)
                    }
                    Button(
                        onClick = onToggle24Table,
                        modifier = Modifier.spatialHitTarget(),
                    ) {
                        Text(
                            text = if (state.showAll24Table) copy.toggle24TableHide else copy.toggle24TableShow,
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.StrongWeight,
                        )
                    }
                }
            } else {
                Button(
                    onClick = onToggle24Table,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = if (state.showAll24Table) copy.toggle24TableHide else copy.toggle24TableShow,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }

            AnimatedVisibility(
                visible = state.showAll24Table,
                enter = fadeIn(tween(180)) + expandVertically(
                    animationSpec = spring(stiffness = Spring.StiffnessMediumLow),
                ),
                exit = fadeOut(tween(140)) + shrinkVertically(
                    animationSpec = tween(160),
                ),
            ) {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    BodyJointId.entries.forEach { jointId ->
                        val snap = state.joints[jointId]
                        val name = if (language == AppLanguage.ZH_CN) jointId.zhLabel else jointId.enLabel
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .spatialGlassSurface(
                                    shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                                    fill = if (jointId.isPrimaryTrackerAnchor) SpatialTokens.CyanTint else SpatialTokens.GlassCanvasWell,
                                )
                                .padding(horizontal = 12.dp, vertical = 8.dp),
                            horizontalArrangement = Arrangement.SpaceBetween,
                        ) {
                            Text(
                                text = "#${jointId.index} $name",
                                fontSize = SpatialTokens.MetaSize,
                                fontWeight = if (jointId.isPrimaryTrackerAnchor) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                                color = SpatialTokens.TextPrimary,
                            )
                            Text(
                                text = if (snap != null) {
                                    String.format(
                                        Locale.US,
                                        "P(%+.2f,%+.2f,%+.2f) Q(%+.2f,%+.2f,%+.2f,%+.2f)",
                                        snap.position.x, snap.position.y, snap.position.z,
                                        snap.rotation.x, snap.rotation.y, snap.rotation.z, snap.rotation.w,
                                    )
                                } else {
                                    "—"
                                },
                                fontSize = SpatialTokens.MetaSize,
                                fontWeight = SpatialTokens.BodyWeight,
                                fontFamily = FontFamily.Monospace,
                                color = SpatialTokens.TextSecondary,
                            )
                        }
                    }
                }
            }
        }

        // 4. Independent MotionTrackingProvider 3-Point Hardware Nodes (Battery + Charging + Link)
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .spatialGlassSurface()
                .padding(SpatialTokens.CardPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Text(
                text = copy.trackerNodesTitle,
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            if (state.trackers.isEmpty()) {
                Text(
                    text = copy.trackerWaitingText,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
            } else {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                ) {
                    state.trackers.take(3).forEach { node ->
                        Column(
                            modifier = Modifier
                                .weight(1f)
                                .spatialGlassSurface(
                                    shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                                    fill = SpatialTokens.GlassCanvasWell,
                                    border = if (node.connected) SpatialTokens.EmeraldAccent.copy(alpha = 0.65f) else SpatialTokens.GlassBorder,
                                )
                                .padding(14.dp),
                            verticalArrangement = Arrangement.spacedBy(6.dp),
                        ) {
                            Text(
                                text = "${node.slotLabel} (#${node.trackerId})",
                                fontSize = SpatialTokens.BodySize,
                                fontWeight = SpatialTokens.StrongWeight,
                                fontFamily = FontFamily.Monospace,
                                color = SpatialTokens.TextPrimary,
                            )
                            Text(
                                text = "${copy.batteryShortPrefix}: ${node.batteryPercent?.let { "$it%" } ?: "—"} · ${node.chargingState}",
                                fontSize = SpatialTokens.MetaSize,
                                fontWeight = SpatialTokens.StrongWeight,
                                fontFamily = FontFamily.Monospace,
                                color = SpatialTokens.EmeraldAccent,
                            )
                            Text(
                                text = String.format(
                                    Locale.US,
                                    "${copy.positionShortPrefix}: (%+.2f, %+.2f, %+.2f)",
                                    node.position.x, node.position.y, node.position.z,
                                ),
                                fontSize = SpatialTokens.MetaSize,
                                fontWeight = SpatialTokens.BodyWeight,
                                fontFamily = FontFamily.Monospace,
                                color = SpatialTokens.TextSecondary,
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun AnchorJointCard(
    jointId: BodyJointId,
    snapshot: JointSnapshot?,
    language: AppLanguage,
    accent: androidx.compose.ui.graphics.Color,
    modifier: Modifier = Modifier,
) {
    val label = if (language == AppLanguage.ZH_CN) jointId.zhLabel else jointId.enLabel
    Column(
        modifier = modifier
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                fill = SpatialTokens.GlassCanvasWell,
                border = accent.copy(alpha = 0.6f),
            )
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Text(
            text = "#${jointId.index} $label",
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.StrongWeight,
            color = accent,
        )
        Text(
            text = if (snapshot != null) {
                String.format(Locale.US, "P: (%+.2f, %+.2f, %+.2f) m", snapshot.position.x, snapshot.position.y, snapshot.position.z)
            } else {
                "P: —"
            },
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            fontFamily = FontFamily.Monospace,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = if (snapshot != null) {
                String.format(Locale.US, "Q: (%+.2f, %+.2f, %+.2f, %+.2f)", snapshot.rotation.x, snapshot.rotation.y, snapshot.rotation.z, snapshot.rotation.w)
            } else {
                "Q: —"
            },
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            fontFamily = FontFamily.Monospace,
            color = SpatialTokens.TextSecondary,
        )
        Text(
            text = if (snapshot != null) {
                String.format(Locale.US, "Euler: %+.1f° / %+.1f° / %+.1f°", snapshot.eulerDeg.pitch, snapshot.eulerDeg.yaw, snapshot.eulerDeg.roll)
            } else {
                "Euler: —"
            },
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            fontFamily = FontFamily.Monospace,
            color = SpatialTokens.TextMuted,
        )
    }
}

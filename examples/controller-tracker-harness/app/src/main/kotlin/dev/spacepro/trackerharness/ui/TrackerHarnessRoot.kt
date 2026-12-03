package dev.spacepro.trackerharness.ui

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.Text
import com.pico.spatial.ui.platform.containers.LocalSpatialNavigator
import dev.spacepro.trackerharness.TRACKER_HARNESS_STAGE_ID
import dev.spacepro.trackerharness.i18n.HarnessCopy
import dev.spacepro.trackerharness.i18n.HarnessI18n
import dev.spacepro.trackerharness.model.BodyJointId
import dev.spacepro.trackerharness.model.CalibrationStatus
import dev.spacepro.trackerharness.model.HarnessTab
import dev.spacepro.trackerharness.model.HarnessUiState
import dev.spacepro.trackerharness.spatial.HarnessController
import dev.spacepro.trackerharness.spatial.rememberSpatialHapticFeedback
import dev.spacepro.trackerharness.ui.components.BodySkeletonCanvas
import dev.spacepro.trackerharness.ui.components.TelemetryBadge
import dev.spacepro.trackerharness.ui.screens.BackGuardPanel
import dev.spacepro.trackerharness.ui.screens.BodyTrackersPanel
import dev.spacepro.trackerharness.ui.screens.ControllersPanel
import dev.spacepro.trackerharness.ui.screens.HapticsPanel
import dev.spacepro.trackerharness.ui.tokens.SpatialTokens
import dev.spacepro.trackerharness.ui.tokens.spatialGlassSurface
import dev.spacepro.trackerharness.ui.tokens.spatialHitTarget
import kotlinx.coroutines.launch

@Composable
fun TrackerHarnessWorkspaceRoot(
    controller: HarnessController,
    modifier: Modifier = Modifier,
) {
    val state by controller.state.collectAsState()
    val copy = HarnessI18n.copyFor(state.language)
    val haptic = rememberSpatialHapticFeedback()
    val navigator = LocalSpatialNavigator.current
    val uiScope = rememberCoroutineScope()
    val context = LocalContext.current

    LaunchedEffect(controller) {
        controller.startTrackingSession(inFullSpace = state.fullSpaceStageOpen)
    }

    Box(
        modifier = modifier
            .fillMaxSize()
            .padding(SpatialTokens.WindowPadding),
    ) {
        Row(
            modifier = Modifier
                .fillMaxSize()
                .padding(bottom = 96.dp),
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            // 1. Collapsed Leading Vertical Rail (4 primary tabs — single navigation authority per CE-012)
            HarnessLeadingRail(
                activeTab = state.activeTab,
                copy = copy,
                onSelect = controller::selectTab,
            )

            // 2. Single Primary Cloud Crystal Content Surface (zero dual headers per CE-004)
            Column(
                modifier = Modifier
                    .weight(1f)
                    .fillMaxHeight()
                    .spatialGlassSurface(
                        shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                        fill = SpatialTokens.GlassWindow,
                    )
                    .padding(SpatialTokens.WindowPadding),
                verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Column(
                        modifier = Modifier.weight(1f),
                        verticalArrangement = Arrangement.spacedBy(4.dp),
                    ) {
                        Text(
                            text = copy.tabHeading[state.activeTab].orEmpty(),
                            fontSize = SpatialTokens.DisplaySize,
                            fontWeight = SpatialTokens.StrongWeight,
                            color = SpatialTokens.TextPrimary,
                        )
                        Text(
                            text = copy.tabSubtitle[state.activeTab].orEmpty(),
                            fontSize = SpatialTokens.MetaSize,
                            fontWeight = SpatialTokens.BodyWeight,
                            color = SpatialTokens.TextSecondary,
                        )
                    }
                    Spacer(modifier = Modifier.width(SpatialTokens.GapMin))
                    TelemetryBadge(
                        label = if (state.signalPreviewMode) copy.dryRunPreviewMode else copy.liveHardwareMode,
                        accent = if (state.signalPreviewMode) SpatialTokens.AmberAccent else SpatialTokens.EmeraldAccent,
                        fill = if (state.signalPreviewMode) SpatialTokens.AmberTint else SpatialTokens.EmeraldTint,
                    )
                }

                // Bounded scroll region with smooth animated tab transitions (CE-008)
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .verticalScroll(rememberScrollState()),
                ) {
                    AnimatedContent(
                        targetState = state.activeTab,
                        transitionSpec = {
                            fadeIn(animationSpec = tween(180)) togetherWith fadeOut(animationSpec = tween(140))
                        },
                        label = "harness_tab_transition",
                    ) { tab ->
                        when (tab) {
                            HarnessTab.CONTROLLERS -> ControllersPanel(
                                state = state.controllers,
                                copy = copy,
                            )

                            HarnessTab.HAPTICS -> HapticsPanel(
                                state = state.haptics,
                                copy = copy,
                                haptic = haptic,
                                onToggleMaster = controller::setHapticsMasterEnabled,
                                onSelectTarget = controller::selectHapticTarget,
                                onApplyPreset = { preset -> controller.applyHapticPreset(preset, haptic) },
                                onAdjustFrequency = controller::adjustHapticFrequency,
                                onSetFrequency = controller::setHapticFrequency,
                                onAdjustAmplitude = controller::adjustHapticAmplitude,
                                onAdjustDuration = controller::adjustHapticDuration,
                                onFirePulse = { controller.fireCurrentHapticPulse(haptic) },
                                onRunSweep = { controller.runFrequencySweep(haptic) },
                                onStopAll = { controller.stopAllHaptics(haptic) },
                            )

                            HarnessTab.BODY_TRACKERS -> BodyTrackersPanel(
                                state = state.body,
                                language = state.language,
                                signalPreviewMode = state.signalPreviewMode,
                                previewDriftInjected = state.previewInjectMagneticDrift,
                                copy = copy,
                                onSelectProjection = controller::selectProjection,
                                onRotateOrbitYaw = controller::rotateOrbitYaw,
                                onToggle24Table = controller::toggleAll24JointsTable,
                                onTriggerCalibration = controller::triggerFiveSecondCalibration,
                                onTogglePreviewDrift = controller::togglePreviewMagneticDrift,
                            )

                            HarnessTab.BACK_GUARD -> BackGuardPanel(
                                state = state.backGuard,
                                copy = copy,
                                onToggleArmed = controller::setBackGuardArmed,
                                onOpenTestModal = { controller.setVerificationModalOpen(true) },
                                onSimulateBack = { source -> controller.handleSystemBackInvoked(source) },
                                onResetCounters = controller::resetBackGuardStats,
                                onIntentionalExit = {
                                    controller.setBackGuardArmed(false)
                                    context.findActivity()?.finish()
                                },
                            )
                        }
                    }
                }
            }
        }

        // 3. Single Compact Bottom Pill Ornament
        HarnessBottomOrnament(
            modifier = Modifier.align(Alignment.BottomCenter),
            state = state,
            copy = copy,
            onToggleFullSpace = {
                uiScope.launch {
                    if (state.fullSpaceStageOpen) {
                        runCatching { navigator.closeStage() }
                        controller.stopFullSpaceFlag()
                    } else {
                        runCatching { navigator.openStage(id = TRACKER_HARNESS_STAGE_ID) }
                        controller.startTrackingSession(inFullSpace = true)
                    }
                }
            },
            onTogglePreview = { controller.setSignalPreviewMode(!state.signalPreviewMode) },
            onOpenInspector = { controller.setInspectorOpen(true) },
            onToggleLanguage = controller::toggleLanguage,
        )

        // 4. Layered OnBackInvokedCallback Verification Modal (CE-011 complete dismiss lifecycle)
        AnimatedVisibility(
            visible = state.backGuard.verificationModalOpen,
            enter = fadeIn(tween(180)) + scaleIn(initialScale = 0.96f, animationSpec = spring(stiffness = Spring.StiffnessMedium)),
            exit = fadeOut(tween(140)) + scaleOut(targetScale = 0.97f),
        ) {
            BackVerificationModal(
                copy = copy,
                onDismissRequest = { controller.setVerificationModalOpen(false) },
            )
        }

        // 5. Day-1 Hardware Arrival Inspector Modal (CE-011 complete dismiss lifecycle)
        AnimatedVisibility(
            visible = state.inspectorOpen,
            enter = fadeIn(tween(180)) + scaleIn(initialScale = 0.96f, animationSpec = spring(stiffness = Spring.StiffnessMedium)),
            exit = fadeOut(tween(140)) + scaleOut(targetScale = 0.97f),
        ) {
            DayOneInspectorModal(
                state = state,
                copy = copy,
                onRefresh = controller::refreshProviderSnapshots,
                onDismissRequest = { controller.setInspectorOpen(false) },
            )
        }
    }
}

/**
 * Full Space VST Passthrough Stage HUD (`TrackerHarnessFullStage`) so PICO OS 6 activates
 * TrackingPack (`ControllerTrackingProvider`, `BodyTrackingProvider`, `MotionTrackingProvider`,
 * `HandTrackingProvider`, `EyeTrackingProvider`, `HMDTrackingProvider`) at full hardware fidelity.
 */
@Composable
fun TrackerHarnessStageScreen(
    controller: HarnessController,
    modifier: Modifier = Modifier,
) {
    val state by controller.state.collectAsState()
    val copy = HarnessI18n.copyFor(state.language)
    val navigator = LocalSpatialNavigator.current
    val scope = rememberCoroutineScope()

    DisposableEffect(controller) {
        controller.startTrackingSession(inFullSpace = true)
        onDispose {
            controller.stopFullSpaceFlag()
        }
    }

    Box(
        modifier = modifier
            .fillMaxSize()
            .padding(SpatialTokens.WindowPadding),
    ) {
        Column(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth(0.90f)
                .spatialGlassSurface(
                    shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                    fill = SpatialTokens.GlassWindow,
                    border = SpatialTokens.CyanAccent.copy(alpha = 0.72f),
                    borderWidth = 1.5.dp,
                )
                .padding(SpatialTokens.WindowPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Column(
                    modifier = Modifier.weight(1f),
                    verticalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Text(
                        text = copy.stageHudTitle,
                        fontSize = SpatialTokens.TitleSize,
                        fontWeight = SpatialTokens.StrongWeight,
                        color = SpatialTokens.CyanAccent,
                    )
                    Text(
                        text = copy.stageHudHint,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.BodyWeight,
                        color = SpatialTokens.TextSecondary,
                    )
                }
                TelemetryBadge(
                    label = "Tier ${state.controllers.activeTier.level} · ${state.body.joints.size}/24J · Y/B=${state.backGuard.interceptedCount}",
                    accent = SpatialTokens.EmeraldAccent,
                    fill = SpatialTokens.EmeraldTint,
                )
            }

            // Live 3D skeleton + pelvis/ankle summary floating over VST passthrough
            BodySkeletonCanvas(
                joints = state.body.joints,
                projection = state.body.projection,
                orbitYawDeg = state.body.orbitYawDeg,
                driftSeverity = state.body.drift.severity,
            )

            val pelvis = state.body.joints[BodyJointId.PELVIS]
            Text(
                text = "Ctrl(L=${state.controllers.left.connected}, R=${state.controllers.right.connected}) · " +
                    "Body=${state.body.bodyStatus}/${state.body.bodySupportState} · " +
                    "Trackers=${state.body.trackers.count { it.connected }}/3 · " +
                    "Pelvis=${if (pelvis != null) "(%.2f, %.2f, %.2f)".format(pelvis.position.x, pelvis.position.y, pelvis.position.z) else "—"}",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
                fontFamily = FontFamily.Monospace,
                color = SpatialTokens.TextPrimary,
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = controller::triggerFiveSecondCalibration,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = if (state.body.calibrationStatus == CalibrationStatus.COUNTDOWN) {
                            "${state.body.calibrationCountdownSec}s · ${copy.calibrate5sButton}"
                        } else {
                            copy.calibrate5sButton
                        },
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = {
                        scope.launch {
                            runCatching { navigator.closeStage() }
                            controller.stopFullSpaceFlag()
                        }
                    },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.stageReturnShared,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }
    }
}

@Composable
private fun HarnessLeadingRail(
    activeTab: HarnessTab,
    copy: HarnessCopy,
    onSelect: (HarnessTab) -> Unit,
) {
    Column(
        modifier = Modifier
            .width(SpatialTokens.RailWidth)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                fill = SpatialTokens.GlassPill,
            )
            .padding(12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        HarnessTab.entries.forEach { tab ->
            val selected = tab == activeTab
            Button(
                onClick = { onSelect(tab) },
                modifier = Modifier
                    .fillMaxWidth()
                    .spatialHitTarget(),
            ) {
                Text(
                    text = if (selected) "● ${copy.tabShort[tab]}" else copy.tabShort[tab].orEmpty(),
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = if (selected) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                )
            }
        }
    }
}

@Composable
private fun HarnessBottomOrnament(
    state: HarnessUiState,
    copy: HarnessCopy,
    onToggleFullSpace: () -> Unit,
    onTogglePreview: () -> Unit,
    onOpenInspector: () -> Unit,
    onToggleLanguage: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusPill),
                fill = SpatialTokens.GlassPill,
            )
            .padding(horizontal = 20.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        TelemetryBadge(
            label = if (state.fullSpaceStageOpen) copy.fullSpaceActiveBadge else copy.sharedSpaceBadge,
            accent = if (state.fullSpaceStageOpen) SpatialTokens.EmeraldAccent else SpatialTokens.CyanAccent,
            fill = if (state.fullSpaceStageOpen) SpatialTokens.EmeraldTint else SpatialTokens.CyanTint,
        )
        Button(onClick = onToggleFullSpace, modifier = Modifier.spatialHitTarget()) {
            Text(
                text = if (state.fullSpaceStageOpen) copy.exitFullSpace else copy.enterFullSpace,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
        Button(onClick = onTogglePreview, modifier = Modifier.spatialHitTarget()) {
            Text(
                text = if (state.signalPreviewMode) copy.togglePreviewOff else copy.togglePreviewOn,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
            )
        }
        Button(onClick = onOpenInspector, modifier = Modifier.spatialHitTarget()) {
            Text(
                text = copy.inspectorButton,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.BodyWeight,
            )
        }
        Button(onClick = onToggleLanguage, modifier = Modifier.spatialHitTarget()) {
            Text(
                text = copy.langToggleButton,
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
    }
}

@Composable
private fun BackVerificationModal(
    copy: HarnessCopy,
    onDismissRequest: () -> Unit,
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                fill = SpatialTokens.GlassElevated,
                border = SpatialTokens.CyanAccent,
                borderWidth = 1.5.dp,
            )
            .padding(SpatialTokens.WindowPadding),
        contentAlignment = Alignment.Center,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(0.72f),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            Text(
                text = copy.testModalTitle,
                fontSize = SpatialTokens.DisplaySize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.CyanAccent,
            )
            Text(
                text = copy.testModalBody,
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextPrimary,
            )
            Button(
                onClick = onDismissRequest,
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = copy.closeButton,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
        }
    }
}

@Composable
private fun DayOneInspectorModal(
    state: HarnessUiState,
    copy: HarnessCopy,
    onRefresh: () -> Unit,
    onDismissRequest: () -> Unit,
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                fill = SpatialTokens.GlassElevated,
                border = SpatialTokens.GlassBorderFocus,
                borderWidth = 1.5.dp,
            )
            .padding(SpatialTokens.WindowPadding),
        contentAlignment = Alignment.Center,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(0.78f),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            Text(
                text = copy.inspectorTitle,
                fontSize = SpatialTokens.DisplaySize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            Text(
                text = copy.inspectorBody,
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextSecondary,
            )
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .spatialGlassSurface(
                        shape = RoundedCornerShape(SpatialTokens.RadiusControl),
                        fill = SpatialTokens.GlassCanvasWell,
                    )
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                Text(
                    text = "ControllerTrackingProvider: ${state.controllers.supportState} / ${state.controllers.providerState}",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = "BodyTrackingProvider: ${state.body.bodySupportState} / ${state.body.bodyProviderState} (${state.body.bodyStatus})",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = "MotionTrackingProvider: ${state.body.motionSupportState} / ${state.body.motionProviderState} (${state.body.trackers.size} nodes)",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = "HyperSense Policy: Zero Hover Buzz = TRUE · Pulses = ${state.haptics.pulseCount} · Back Guard = ${state.backGuard.guardArmed} (${state.backGuard.interceptedCount})",
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    fontFamily = FontFamily.Monospace,
                    color = SpatialTokens.EmeraldAccent,
                )
            }
            Row(
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = onRefresh,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.refreshButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = onDismissRequest,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.closeButton,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }
    }
}

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
}

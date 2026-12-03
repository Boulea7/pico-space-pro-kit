package com.example.spacepro

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import com.example.spacepro.i18n.StarterCopy
import com.example.spacepro.spatial.ZeroHoverBuzzHapticConfiguration
import com.example.spacepro.spatial.rememberSpatialAudioCuePlayer
import com.example.spacepro.spatial.rememberSpatialHapticFeedback
import com.example.spacepro.state.SpatialRoute
import com.example.spacepro.state.SpatialStarterController
import com.example.spacepro.tokens.SpatialTokens
import com.example.spacepro.tokens.spatialGlassSurface
import com.example.spacepro.tokens.spatialHitTarget
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.ButtonDefaults
import com.pico.spatial.ui.design.Icon
import com.pico.spatial.ui.design.LocalContentColor
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.design.Text
import com.pico.spatial.ui.design.icons.PicoIcons
import com.pico.spatial.ui.design.icons.filled.Cube
import com.pico.spatial.ui.design.icons.filled.Gear
import com.pico.spatial.ui.design.icons.filled.Grid
import com.pico.spatial.ui.design.windows.Subwindow
import com.pico.spatial.ui.design.windows.SubwindowPlacement
import com.pico.spatial.ui.design.windows.TabBar
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.Form
import com.pico.spatial.ui.foundation.dsl.SpatialAppScope
import com.pico.spatial.ui.foundation.dsl.WindowContainer
import com.pico.spatial.ui.foundation.dsl.WindowContainerSize
import com.pico.spatial.ui.foundation.dsl.WorldScale
import com.pico.spatial.ui.foundation.geometry.DpOffset3D
import com.pico.spatial.ui.foundation.geometry.NormalizedPoint3D
import com.pico.spatial.ui.foundation.window.Augment
import com.pico.spatial.ui.foundation.window.AugmentContentAlignment
import com.pico.spatial.ui.platform.LocalControllerHapticConfiguration
import com.pico.spatial.ui.platform.ViewPoint
import com.pico.spatial.ui.platform.resize.ContainerResizeType

const val VOLUMETRIC_BOX_ID = "SpaceProVolumetricDemo"

fun mainApp(scope: SpatialAppScope) =
    with(scope) {
        DefaultWindowContainer {
            PicoTheme {
                CompositionLocalProvider(
                    LocalControllerHapticConfiguration provides ZeroHoverBuzzHapticConfiguration,
                ) {
                    SpatialWorkspaceRoot(controller = SpatialStarterController.shared)
                }
            }
        }

        // Secondary volumetric WindowContainer opened via spatial scene routing for side-by-side multi-window.
        WindowContainer(
            id = VOLUMETRIC_BOX_ID,
            resizeType = ContainerResizeType.ContentSize,
            defaultSize = WindowContainerSize(width = 640.dp, height = 480.dp, depth = 480.dp),
            form = Form.Volumetric,
            worldScale = WorldScale.Fixed,
            enableMaterialBackground = false,
        ) {
            PicoTheme {
                val copy = SpatialStarterController.shared.copy
                // CE-001: 2D content inside a transparent Volume always sits on a calibrated translucent backdrop.
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(SpatialTokens.WindowPadding)
                        .spatialGlassSurface(
                            shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                            fill = SpatialTokens.GlassWindow,
                        )
                        .padding(SpatialTokens.CardPadding),
                    verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                ) {
                    Text(
                        text = copy.volumetricTitle,
                        fontSize = SpatialTokens.TitleSize,
                        fontWeight = SpatialTokens.StrongWeight,
                        color = SpatialTokens.TextPrimary,
                    )
                    Text(
                        text = copy.volumetricBody,
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.BodyWeight,
                        color = SpatialTokens.TextSecondary,
                    )
                }
            }
        }
    }

@Composable
private fun SpatialWorkspaceRoot(
    controller: SpatialStarterController,
) {
    val copy = controller.copy
    val haptic = rememberSpatialHapticFeedback()
    val audioCue = rememberSpatialAudioCuePlayer()

    val isRtl = LocalLayoutDirection.current == LayoutDirection.Rtl
    val followPoints = remember(isRtl) {
        setOf(ViewPoint.Front, if (isRtl) ViewPoint.Right else ViewPoint.Left)
    }

    Box(modifier = Modifier.fillMaxSize()) {
        // 1. Primary Cloud Crystal Content Surface (single page header per CE-004)
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(SpatialTokens.WindowPadding)
                .spatialGlassSurface(
                    shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                    fill = SpatialTokens.GlassWindow,
                )
                .padding(SpatialTokens.WindowPadding),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(
                    text = copy.headings[controller.activeRoute].orEmpty(),
                    fontSize = SpatialTokens.DisplaySize,
                    fontWeight = SpatialTokens.StrongWeight,
                    color = SpatialTokens.TextPrimary,
                )
                Text(
                    text = copy.subtitleSpec,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
            }

            AnimatedContent(
                targetState = controller.activeRoute,
                modifier = Modifier
                    .weight(1f)
                    .fillMaxWidth(),
                transitionSpec = {
                    fadeIn(SpatialTokens.contentSpring()) togetherWith
                        fadeOut(SpatialTokens.contentSpring())
                },
                label = "spatialRouteTransition",
            ) { route ->
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                ) {
                    when (route) {
                        SpatialRoute.WORKSPACE -> WorkspaceCards(
                            copy = copy,
                            commitCount = controller.commitCount,
                            audioCueCount = controller.audioCueCount,
                            statusText = controller.statusText,
                            onCommit = {
                                haptic.commitPinch()
                                audioCue.playCommitCue()
                                controller.recordCommit()
                            },
                            onPlayAudioCue = {
                                haptic.confirmSelection()
                                audioCue.playCommitCue()
                                controller.recordAudioCue(audioCue.isAudioResourceLoaded)
                            },
                            onOpenInspector = {
                                haptic.confirmSelection()
                                audioCue.playClickCue()
                                controller.openInspector()
                            },
                        )

                        SpatialRoute.TOKENS -> TokenSummaryCard(copy = copy)

                        SpatialRoute.MULTIWIN -> MultiWindowGuidanceCard(
                            copy = copy,
                            onOpenInspector = {
                                haptic.confirmSelection()
                                audioCue.playClickCue()
                                controller.openInspector()
                            },
                        )
                    }
                }
            }
        }

        // 2. Native PICO Spatial Compose 6.3.4 Leading Vertical TabBar (single navigation authority per CE-012)
        TabBar(followViewpoints = followPoints) {
            item(
                selected = controller.activeRoute == SpatialRoute.WORKSPACE,
                onClick = {
                    haptic.confirmSelection()
                    audioCue.playSelectionCue()
                    controller.selectRoute(SpatialRoute.WORKSPACE)
                },
                mainContent = {
                    Icon(
                        imageVector = PicoIcons.Filled.Grid,
                        contentDescription = copy.tabLabels[SpatialRoute.WORKSPACE].orEmpty(),
                        tint = LocalContentColor.current,
                    )
                },
                supportContent = {
                    Text(text = copy.tabLabels[SpatialRoute.WORKSPACE].orEmpty())
                },
            )
            item(
                selected = controller.activeRoute == SpatialRoute.TOKENS,
                onClick = {
                    haptic.confirmSelection()
                    audioCue.playSelectionCue()
                    controller.selectRoute(SpatialRoute.TOKENS)
                },
                mainContent = {
                    Icon(
                        imageVector = PicoIcons.Filled.Gear,
                        contentDescription = copy.tabLabels[SpatialRoute.TOKENS].orEmpty(),
                        tint = LocalContentColor.current,
                    )
                },
                supportContent = {
                    Text(text = copy.tabLabels[SpatialRoute.TOKENS].orEmpty())
                },
            )
            item(
                selected = controller.activeRoute == SpatialRoute.MULTIWIN,
                onClick = {
                    haptic.confirmSelection()
                    audioCue.playSelectionCue()
                    controller.selectRoute(SpatialRoute.MULTIWIN)
                },
                mainContent = {
                    Icon(
                        imageVector = PicoIcons.Filled.Cube,
                        contentDescription = copy.tabLabels[SpatialRoute.MULTIWIN].orEmpty(),
                        tint = LocalContentColor.current,
                    )
                },
                supportContent = {
                    Text(text = copy.tabLabels[SpatialRoute.MULTIWIN].orEmpty())
                },
            )
        }

        // 3. Native PICO 6.3.4 Bottom Augment Pill Ornament (never top-anchored!)
        Augment(
            anchor = NormalizedPoint3D.Bottom,
            alignment = AugmentContentAlignment.TopCenter,
            offset = DpOffset3D(x = 0.dp, y = (-24).dp, z = 24.dp),
            followViewpoints = followPoints,
            cornerRadius = SpatialTokens.RadiusPill,
            enableMaterialBackground = true,
        ) {
            Row(
                modifier = Modifier
                    .spatialGlassSurface(
                        shape = RoundedCornerShape(SpatialTokens.RadiusPill),
                        fill = SpatialTokens.GlassPill,
                    )
                    .padding(horizontal = 20.dp, vertical = 10.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
            ) {
                Text(
                    text = controller.statusText,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.BodyWeight,
                    color = SpatialTokens.TextSecondary,
                )
                Button(
                    onClick = {
                        haptic.confirmSelection()
                        audioCue.playCommitCue()
                        controller.recordAudioCue(audioCue.isAudioResourceLoaded)
                    },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.ornamentAudioCue,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = {
                        haptic.confirmSelection()
                        audioCue.playClickCue()
                        controller.toggleInspector()
                    },
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = copy.ornamentInspector,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Button(
                    onClick = {
                        haptic.confirmSelection()
                        audioCue.playSelectionCue()
                        controller.toggleLocale()
                    },
                    modifier = Modifier.spatialHitTarget(),
                    colors = ButtonDefaults.buttonColors(
                        containerColor = SpatialTokens.AccentSurface,
                        contentColor = SpatialTokens.AccentInk,
                    ),
                ) {
                    Text(
                        text = copy.ornamentLangToggle,
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }

        // 4. Native PICO 6.3.4 Right Subwindow Inspector (complete CE-011 lifecycle + OnBackInvokedCallback dismiss)
        if (controller.inspectorOpen) {
            Subwindow(
                followViewpoints = followPoints,
                placement = SubwindowPlacement.Right,
                focusable = true,
            ) {
                SpatialInspectorSubwindowContent(
                    copy = copy,
                    commitCount = controller.commitCount,
                    audioCueCount = controller.audioCueCount,
                    audioResourceLoaded = audioCue.isAudioResourceLoaded,
                    onReset = {
                        haptic.destructiveConfirm()
                        audioCue.playCloseCue()
                        controller.resetSession()
                    },
                    onDismissRequest = {
                        haptic.confirmSelection()
                        audioCue.playCloseCue()
                        controller.closeInspector()
                    },
                )
            }
        }
    }
}

@Composable
private fun WorkspaceCards(
    copy: StarterCopy,
    commitCount: Int,
    audioCueCount: Int,
    statusText: String,
    onCommit: () -> Unit,
    onPlayAudioCue: () -> Unit,
    onOpenInspector: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = copy.workspaceTitle,
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.workspaceBody(commitCount, audioCueCount, statusText),
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Row(horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin)) {
            Button(
                onClick = onCommit,
                modifier = Modifier.spatialHitTarget(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = SpatialTokens.AccentSurface,
                    contentColor = SpatialTokens.AccentInk,
                ),
            ) {
                Text(
                    text = copy.commitButton(commitCount),
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
            Button(
                onClick = onPlayAudioCue,
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = copy.audioCueButton,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                )
            }
            Button(
                onClick = onOpenInspector,
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = copy.openInspectorButton,
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                )
            }
        }
    }
}

@Composable
private fun TokenSummaryCard(copy: StarterCopy) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = copy.tokensTitle,
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.tokensBody,
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Text(
            text = copy.tokensHapticAudioNote,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextMuted,
        )
    }
}

@Composable
private fun MultiWindowGuidanceCard(
    copy: StarterCopy,
    onOpenInspector: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = copy.multiWinTitle,
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.multiWinBody(VOLUMETRIC_BOX_ID),
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Button(
            onClick = onOpenInspector,
            modifier = Modifier.spatialHitTarget(),
            colors = ButtonDefaults.buttonColors(
                containerColor = SpatialTokens.AccentSurface,
                contentColor = SpatialTokens.AccentInk,
            ),
        ) {
            Text(
                text = copy.reviewLifecycleButton,
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
    }
}

@Composable
private fun SpatialInspectorSubwindowContent(
    copy: StarterCopy,
    commitCount: Int,
    audioCueCount: Int,
    audioResourceLoaded: Boolean,
    onReset: () -> Unit,
    onDismissRequest: () -> Unit,
) {
    Column(
        modifier = Modifier
            .width(SpatialTokens.SubwindowWidth)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                fill = SpatialTokens.GlassElevated,
                border = SpatialTokens.GlassBorderFocus,
            )
            .padding(SpatialTokens.WindowPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = copy.inspectorTitle,
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.inspectorSubtitle,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Text(
            text = copy.inspectorMetrics(commitCount, audioCueCount, audioResourceLoaded),
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = copy.inspectorBackHint,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextMuted,
        )
        Row(
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.DestructiveGap),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Button(
                onClick = onReset,
                modifier = Modifier.spatialHitTarget(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = SpatialTokens.DangerSurface,
                    contentColor = SpatialTokens.DangerInk,
                ),
            ) {
                Text(
                    text = copy.resetCounter,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
            Spacer(modifier = Modifier.width(SpatialTokens.GapMin))
            Button(
                onClick = onDismissRequest,
                modifier = Modifier.spatialHitTarget(),
                colors = ButtonDefaults.buttonColors(
                    containerColor = SpatialTokens.AccentSurface,
                    contentColor = SpatialTokens.AccentInk,
                ),
            ) {
                Text(
                    text = copy.closeInspector,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
        }
    }
}

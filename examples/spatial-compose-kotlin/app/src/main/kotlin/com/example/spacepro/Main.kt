package com.example.spacepro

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
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.example.spacepro.tokens.SpatialTokens
import com.example.spacepro.tokens.spatialGlassSurface
import com.example.spacepro.tokens.spatialHitTarget
import com.pico.spatial.ui.design.Button
import com.pico.spatial.ui.design.PicoTheme
import com.pico.spatial.ui.design.Text
import com.pico.spatial.ui.foundation.dsl.DefaultWindowContainer
import com.pico.spatial.ui.foundation.dsl.Form
import com.pico.spatial.ui.foundation.dsl.SpatialAppScope
import com.pico.spatial.ui.foundation.dsl.WindowContainer
import com.pico.spatial.ui.foundation.dsl.WindowContainerSize
import com.pico.spatial.ui.foundation.dsl.WorldScale
import com.pico.spatial.ui.platform.resize.ContainerResizeType

const val VOLUMETRIC_BOX_ID = "SpaceProVolumetricDemo"

private enum class SpatialRoute(val shortLabel: String, val heading: String) {
    WORKSPACE("Home", "Cloud Crystal Spatial Workspace"),
    TOKENS("Tokens", "Spatial Ergonomics Tokens"),
    MULTIWIN("3D", "Planar + Volumetric Multi-Window"),
}

fun mainApp(scope: SpatialAppScope) =
    with(scope) {
        DefaultWindowContainer {
            PicoTheme {
                SpatialWorkspaceRoot()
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
                        text = "Volumetric Companion Container",
                        fontSize = SpatialTokens.TitleSize,
                        fontWeight = SpatialTokens.StrongWeight,
                        color = SpatialTokens.TextPrimary,
                    )
                    Text(
                        text = "640 x 480 x 480 dp companion container with calibrated Cloud Crystal backdrop so passthrough stays legible.",
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.BodyWeight,
                        color = SpatialTokens.TextSecondary,
                    )
                }
            }
        }
    }

@Composable
private fun SpatialWorkspaceRoot() {
    var activeRoute by remember { mutableStateOf(SpatialRoute.WORKSPACE) }
    var commitCount by remember { mutableIntStateOf(0) }
    var inspectorOpen by remember { mutableStateOf(false) }
    var statusText by remember { mutableStateOf("Ready in Shared Space") }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .padding(SpatialTokens.WindowPadding),
    ) {
        Row(
            modifier = Modifier
                .fillMaxSize()
                .padding(bottom = 92.dp),
            horizontalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            // 1. Collapsed Leading Vertical Rail (single navigation authority per CE-012)
            SpatialLeadingRail(
                activeRoute = activeRoute,
                onSelect = { route ->
                    activeRoute = route
                    statusText = "Viewing ${route.shortLabel}"
                },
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
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text(
                        text = activeRoute.heading,
                        fontSize = SpatialTokens.DisplaySize,
                        fontWeight = SpatialTokens.StrongWeight,
                        color = SpatialTokens.TextPrimary,
                    )
                    Text(
                        text = "PICO Spatial Compose 6.3.4 · >= 60.dp targets · >= 16.dp gaps · >= 17.sp Medium typography.",
                        fontSize = SpatialTokens.MetaSize,
                        fontWeight = SpatialTokens.BodyWeight,
                        color = SpatialTokens.TextSecondary,
                    )
                }

                Column(
                    modifier = Modifier
                        .weight(1f)
                        .verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
                ) {
                    when (activeRoute) {
                        SpatialRoute.WORKSPACE -> WorkspaceCards(
                            commitCount = commitCount,
                            statusText = statusText,
                            onCommit = {
                                commitCount += 1
                                statusText = "Deliberate spatial commit #$commitCount"
                            },
                            onOpenInspector = { inspectorOpen = true },
                        )

                        SpatialRoute.TOKENS -> TokenSummaryCard()
                        SpatialRoute.MULTIWIN -> MultiWindowGuidanceCard(
                            onOpenInspector = { inspectorOpen = true },
                        )
                    }
                }
            }
        }

        // 3. Single Compact Bottom Pill Ornament
        SpatialBottomOrnament(
            modifier = Modifier.align(Alignment.BottomCenter),
            statusText = statusText,
            onOpenInspector = { inspectorOpen = true },
            onSwitchTokens = {
                activeRoute = SpatialRoute.TOKENS
                statusText = "Inspecting SpatialTokens"
            },
        )

        // 4. Complete CE-011 Modal Inspector Lifecycle (open -> save/reset -> cancel/close)
        if (inspectorOpen) {
            SpatialInspectorModal(
                commitCount = commitCount,
                onReset = {
                    commitCount = 0
                    statusText = "Session counters reset"
                    inspectorOpen = false
                },
                onDismissRequest = { inspectorOpen = false },
            )
        }
    }
}

@Composable
private fun SpatialLeadingRail(
    activeRoute: SpatialRoute,
    onSelect: (SpatialRoute) -> Unit,
) {
    Column(
        modifier = Modifier
            .width(SpatialTokens.RailWidth)
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusPill),
                fill = SpatialTokens.GlassPill,
            )
            .padding(12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        SpatialRoute.entries.forEach { route ->
            val selected = route == activeRoute
            Button(
                onClick = { onSelect(route) },
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = route.shortLabel,
                    fontSize = SpatialTokens.MetaSize,
                    fontWeight = if (selected) SpatialTokens.StrongWeight else SpatialTokens.BodyWeight,
                )
            }
        }
    }
}

@Composable
private fun WorkspaceCards(
    commitCount: Int,
    statusText: String,
    onCommit: () -> Unit,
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
            text = "Calm Gaze-Pinch Interaction",
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = "All interactive controls enforce SpatialTokens.HitMin (60.dp) and SpatialTokens.GapMin (16.dp). Current commits: $commitCount · $statusText.",
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Row(horizontalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin)) {
            Button(
                onClick = onCommit,
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = "Commit Pinch ($commitCount)",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.StrongWeight,
                )
            }
            Button(
                onClick = onOpenInspector,
                modifier = Modifier.spatialHitTarget(),
            ) {
                Text(
                    text = "Open Inspector",
                    fontSize = SpatialTokens.BodySize,
                    fontWeight = SpatialTokens.BodyWeight,
                )
            }
        }
    }
}

@Composable
private fun TokenSummaryCard() {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = "Reusable SpatialTokens.kt",
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = "HitMin = 60.dp · GapMin = 16.dp · DestructiveGap = 24.dp · Radii = 32/22/16.dp · Body = 17.sp Medium · Metadata = 14.sp Medium.",
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
    }
}

@Composable
private fun MultiWindowGuidanceCard(onOpenInspector: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .spatialGlassSurface()
            .padding(SpatialTokens.CardPadding),
        verticalArrangement = Arrangement.spacedBy(SpatialTokens.GapMin),
    ) {
        Text(
            text = "Shared Space Planar + Volumetric Containers",
            fontSize = SpatialTokens.TitleSize,
            fontWeight = SpatialTokens.StrongWeight,
            color = SpatialTokens.TextPrimary,
        )
        Text(
            text = "Route secondary 3D companions to WindowContainer(id = \"$VOLUMETRIC_BOX_ID\") and add a Stage container when enabling SensePack or Eye/Hand tracking.",
            fontSize = SpatialTokens.BodySize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Button(
            onClick = onOpenInspector,
            modifier = Modifier.spatialHitTarget(),
        ) {
            Text(
                text = "Review Lifecycle Controls",
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
    }
}

@Composable
private fun SpatialBottomOrnament(
    modifier: Modifier = Modifier,
    statusText: String,
    onOpenInspector: () -> Unit,
    onSwitchTokens: () -> Unit,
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
        Text(
            text = statusText,
            fontSize = SpatialTokens.MetaSize,
            fontWeight = SpatialTokens.BodyWeight,
            color = SpatialTokens.TextSecondary,
        )
        Button(
            onClick = onSwitchTokens,
            modifier = Modifier.spatialHitTarget(),
        ) {
            Text(
                text = "Tokens",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
        Button(
            onClick = onOpenInspector,
            modifier = Modifier.spatialHitTarget(),
        ) {
            Text(
                text = "Inspector",
                fontSize = SpatialTokens.MetaSize,
                fontWeight = SpatialTokens.StrongWeight,
            )
        }
    }
}

@Composable
private fun SpatialInspectorModal(
    commitCount: Int,
    onReset: () -> Unit,
    onDismissRequest: () -> Unit,
) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .spatialGlassSurface(
                shape = RoundedCornerShape(SpatialTokens.RadiusWindow),
                fill = SpatialTokens.GlassElevated,
                border = SpatialTokens.GlassBorderFocus,
            )
            .padding(SpatialTokens.WindowPadding),
        contentAlignment = Alignment.Center,
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(0.76f),
            verticalArrangement = Arrangement.spacedBy(SpatialTokens.SectionGap),
        ) {
            Text(
                text = "Session Inspector",
                fontSize = SpatialTokens.TitleSize,
                fontWeight = SpatialTokens.StrongWeight,
                color = SpatialTokens.TextPrimary,
            )
            Text(
                text = "Recorded spatial commits: $commitCount. Destructive reset is separated by SpatialTokens.DestructiveGap (24.dp).",
                fontSize = SpatialTokens.BodySize,
                fontWeight = SpatialTokens.BodyWeight,
                color = SpatialTokens.TextSecondary,
            )
            Row(
                horizontalArrangement = Arrangement.spacedBy(SpatialTokens.DestructiveGap),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Button(
                    onClick = onReset,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = "Reset Counter",
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
                Spacer(modifier = Modifier.width(SpatialTokens.GapMin))
                Button(
                    onClick = onDismissRequest,
                    modifier = Modifier.spatialHitTarget(),
                ) {
                    Text(
                        text = "Close",
                        fontSize = SpatialTokens.BodySize,
                        fontWeight = SpatialTokens.StrongWeight,
                    )
                }
            }
        }
    }
}

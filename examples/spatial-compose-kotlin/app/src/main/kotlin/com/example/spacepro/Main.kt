package com.example.spacepro

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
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

fun mainApp(scope: SpatialAppScope) =
    with(scope) {
        DefaultWindowContainer {
            PicoTheme {
                Column(
                    modifier = Modifier.fillMaxSize().padding(24.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Text("PICO Space Pro · Spatial Compose 6.3.4")
                    Text("Running inside Shared Space planar WindowContainer.")
                    Text(
                        "Add a Stage container (Full Space) when enabling SensePack " +
                            "(WorldTrackingManager / MeshTrackingManager) or Eye/Hand tracking."
                    )
                }
            }
        }

        // Secondary volumetric WindowContainer opened via spatial scene routing when requested.
        WindowContainer(
            id = VOLUMETRIC_BOX_ID,
            resizeType = ContainerResizeType.ContentSize,
            defaultSize = WindowContainerSize(width = 640.dp, height = 480.dp, depth = 480.dp),
            form = Form.Volumetric,
            worldScale = WorldScale.Fixed,
            enableMaterialBackground = false,
        ) {
            PicoTheme {
                Column(modifier = Modifier.padding(16.dp)) {
                    Text("Volumetric Container (640x480x480 dp)")
                }
            }
        }
    }

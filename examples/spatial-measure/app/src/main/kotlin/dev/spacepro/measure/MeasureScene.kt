package dev.spacepro.measure

import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Modifier
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import com.pico.spatial.core.container.SpatialViewContent
import com.pico.spatial.core.ecs.AnchorComponent
import com.pico.spatial.core.ecs.AnchorEntity
import com.pico.spatial.core.ecs.Entity
import com.pico.spatial.core.ecs.ModelEntity
import com.pico.spatial.core.ecs.TransformComponent
import com.pico.spatial.core.ecs.anchor.AnchorTarget
import com.pico.spatial.core.ecs.resource.MeshResource
import com.pico.spatial.core.ecs.resource.Resource
import com.pico.spatial.core.ecs.resource.UnlitMaterial
import com.pico.spatial.core.math.Color4
import com.pico.spatial.core.math.Quat
import com.pico.spatial.core.math.Transform
import com.pico.spatial.core.math.Vector3
import com.pico.spatial.tracking.controller.ControllerTrackingProvider
import com.pico.spatial.ui.foundation.content.SpatialView
import com.pico.spatial.ui.foundation.content.SpatialViewAttachments
import java.util.concurrent.atomic.AtomicInteger
import kotlin.math.atan2
import kotlin.math.cos
import kotlin.math.hypot
import kotlin.math.sin
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.launch

private const val ControlsId = "point-ruler-controls"

@Composable
fun MeasureScene(
    first: V3?,
    second: V3?,
    aim: V3?,
    onMark: () -> Unit,
    enabled: Boolean,
    closeStage: () -> Unit,
    onSceneUnavailable: () -> Unit = {},
    hud: @Composable (onClose: () -> Unit) -> Unit,
) {
    val scene = remember { RulerScene() }
    val firstPoint by rememberUpdatedState(first)
    val secondPoint by rememberUpdatedState(second)
    val aimPoint by rememberUpdatedState(aim)
    val onUnavailable by rememberUpdatedState(onSceneUnavailable)
    val onClose by rememberUpdatedState(closeStage)
    val panel by rememberUpdatedState(hud)
    ControllerMarkInput(enabled, onMark)

    DisposableEffect(scene) { onDispose { scene.close() } }
    SpatialView(
        modifier = Modifier.fillMaxSize(),
        attachments = { AttachmentPanel(id = ControlsId) { panel(onClose) } },
        initial = { content, attachments ->
            scene.attach(content, attachments, onUnavailable)
        },
        update = { _, attachments ->
            scene.attachPanel(attachments, onUnavailable)
            scene.draw(firstPoint, secondPoint, aimPoint, onUnavailable)
        },
    )
}

@Composable
private fun ControllerMarkInput(enabled: Boolean, onMark: () -> Unit) {
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    val latestMark by rememberUpdatedState(onMark)
    val markEnabled by rememberUpdatedState(enabled)
    LaunchedEffect(lifecycle, enabled) {
        if (!enabled) return@LaunchedEffect
        lifecycle.repeatOnLifecycle(Lifecycle.State.RESUMED) {
            val provider = try {
                ControllerTrackingProvider()
            } catch (_: RuntimeException) {
                return@repeatOnLifecycle
            } catch (_: LinkageError) {
                return@repeatOnLifecycle
            }
            val buttons = AtomicInteger(0)
            val listener = ControllerTrackingProvider.ControllerActionListener { action ->
                val a = if (action.right.aButtonPressed) 1 else 0
                val x = if (action.left.xButtonPressed) 2 else 0
                val pressed = a or x
                val previous = buttons.getAndSet(pressed)
                if (pressed and previous.inv() != 0) launch(Dispatchers.Main.immediate) {
                    if (markEnabled && lifecycle.currentState.isAtLeast(Lifecycle.State.RESUMED)) latestMark()
                }
            }
            try {
                provider.addControllerActionListener(listener)
                provider.start()
                awaitCancellation()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: RuntimeException) {
                // A controller is optional; the panel also offers timed head aiming.
            } catch (_: LinkageError) {
                // Hosts without the tracking extension can still use the timer.
            } finally {
                runCatching { provider.removeControllerActionListener(listener) }
                runCatching { provider.stop() }
            }
        }
    }
}

private class RulerScene : AutoCloseable {
    private var content: SpatialViewContent? = null
    private var camera: AnchorEntity? = null
    private var panel: Entity? = null
    private var root: Entity? = null
    private var markers: Markers? = null
    private val resources = mutableListOf<Resource>()
    private var drawingFailed = false
    private var panelFailed = false

    fun attach(content: SpatialViewContent, attachments: SpatialViewAttachments, onFailure: () -> Unit) {
        close()
        this.content = content
        attachPanel(attachments, onFailure)
    }

    fun attachPanel(attachments: SpatialViewAttachments, onFailure: () -> Unit) {
        val content = content ?: return
        if (panelFailed) return
        val next = attachments.entity(ControlsId) ?: return
        if (panel?.id == next.id) return
        val offset = Vector3(0f, -0.34f, -1.35f)
        try {
            val target = camera ?: AnchorEntity(AnchorTarget.createCameraTarget()).also { anchor ->
                camera = anchor
                requireNotNull(anchor.components[AnchorComponent::class.java]).positionOffset = offset
                content.addEntity(anchor)
            }
            check(target.addChild(next))
            panel = next
        } catch (_: Exception) {
            panelFailed = true
            // If the camera anchor is unavailable, keep the exit action at the initial facing direction.
            runCatching {
                content.addEntity(next)
                next.components[TransformComponent::class.java]?.position = offset
                panel = next
            }
            onFailure()
        }
    }

    fun draw(first: V3?, second: V3?, aim: V3?, onFailure: () -> Unit) {
        val content = content ?: return
        if (drawingFailed || (markers == null && first == null && second == null && aim == null)) return
        try {
            val models = markers ?: createMarkers(content).also { markers = it }
            val live = aim.takeIf { second == null }
            models.placeDot(models.start, first, 0.012f)
            models.placeDot(models.end, second, 0.012f)
            models.placeDot(models.cursor, live, 0.008f)
            models.placeLine(first, second ?: live, if (second == null) 0.0025f else 0.004f)
        } catch (_: Exception) {
            drawingFailed = true
            releaseMarkers()
            onFailure()
        }
    }

    private fun createMarkers(content: SpatialViewContent): Markers {
        val parent = Entity().also {
            root = it
            content.addEntity(it)
        }
        val sphere = MeshResource.createSphere(1f).also(resources::add)
        val bar = MeshResource.createBox(Vector3(1f), 0f).also(resources::add)
        val frost = material(Color4(0.88f, 1f, 0.98f, 1f))
        val jade = material(Color4(0.08f, 0.83f, 0.71f, 1f))
        val gold = material(Color4(1f, 0.72f, 0.26f, 1f))
        val thread = material(Color4(0.71f, 0.84f, 0.81f, 1f))
        fun model(mesh: MeshResource, material: UnlitMaterial) = ModelEntity(mesh, material).apply {
            enabled = false
            check(parent.addChild(this))
        }
        return Markers(parent, model(sphere, jade), model(sphere, gold), model(sphere, frost), model(bar, thread))
    }

    private fun material(color: Color4) = UnlitMaterial.create().also {
        resources.add(it)
        it.setBaseColor(color)
    }

    private fun releaseMarkers() {
        root?.let { entity ->
            runCatching { content?.removeEntity(entity) }
            runCatching { entity.destroy(recursively = true) }
        }
        root = null
        markers = null
        resources.asReversed().forEach { resource -> runCatching { resource.close() } }
        resources.clear()
    }

    override fun close() {
        releaseMarkers()
        if (panelFailed) panel?.let { fixed -> runCatching { content?.removeEntity(fixed) } }
        camera?.let { anchor ->
            // The attachment and its composition are owned by SpatialView.
            panel?.let { child -> runCatching { anchor.removeChild(child) } }
            runCatching { content?.removeEntity(anchor) }
            runCatching { anchor.destroy(recursively = false) }
        }
        camera = null
        panel = null
        content = null
        drawingFailed = false
        panelFailed = false
    }
}

private class Markers(
    private val root: Entity,
    val start: Entity,
    val end: Entity,
    val cursor: Entity,
    private val line: Entity,
) {
    fun placeDot(model: Entity, point: V3?, radius: Float) {
        if (point == null) {
            model.enabled = false
            return
        }
        place(model, Vector3(point.x, point.y, point.z), Quat.identity(), Vector3(radius))
    }

    fun placeLine(a: V3?, b: V3?, width: Float) {
        if (a == null || b == null) {
            line.enabled = false
            return
        }
        val start = Vector3(a.x, a.y, a.z)
        val end = Vector3(b.x, b.y, b.z)
        val delta = end - start
        val length = delta.length()
        if (!length.isFinite() || length < 0.001f) {
            line.enabled = false
            return
        }
        // The unit box runs along local +Y. This also handles directly downward measurements.
        val horizontal = hypot(delta.x, delta.z)
        val rotation = if (horizontal == 0f) {
            if (delta.y < 0f) Quat(1f, 0f, 0f, 0f) else Quat.identity()
        } else {
            val halfAngle = atan2(horizontal, delta.y) * 0.5f
            val sine = sin(halfAngle)
            Quat(delta.z / horizontal * sine, 0f, -delta.x / horizontal * sine, cos(halfAngle))
        }
        place(line, (start + end) * 0.5f, rotation, Vector3(width, length, width))
    }

    private fun place(model: Entity, world: Vector3, rotation: Quat, scale: Vector3) {
        // In a Full Space Stage, null selects the Stage space. Each model is a child of the SpatialView root.
        val local = root.convertTransformFrom(Transform(world, rotation, scale), null)
        model.components[TransformComponent::class.java]?.apply {
            position = local.position
            quaternion = local.quaternion
            scaleVector = local.scale
        }
        model.enabled = true
    }
}

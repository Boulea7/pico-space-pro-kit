package com.example.spacepro.spatialml

import android.content.Context
import android.os.SharedMemory
import com.pico.spatial.ml.readback.readbackContentSuspend
import com.pico.spatial.ml.securemr.GlobalTensor
import java.nio.ByteOrder

/**
 * Verified SpatialML LiteRT model loading & GlobalTensor readback helpers
 * aligned with Pico-Developer/PICO-Spatial-SDK-Sample-SpatialML (com.pico.spatial.ml).
 */
fun withLiteRtModelAsset(context: Context, assetPath: String, block: (SharedMemory) -> Unit) {
    val bytes = context.assets.open(assetPath).use { it.readBytes() }
    require(bytes.isNotEmpty()) { "Empty LiteRT model asset: $assetPath" }
    SharedMemory.create("spatialml-litert-model", bytes.size).use { memory ->
        val mapped = memory.mapReadWrite()
        try {
            mapped.put(bytes)
        } finally {
            SharedMemory.unmap(mapped)
        }
        block(memory)
    }
}

/** Reads FLOAT32 results from a published GlobalTensor (requires readback permission/mode). */
suspend fun readFloatTensor(output: GlobalTensor, elementCount: Int): FloatArray {
    require(elementCount > 0 && elementCount <= Int.MAX_VALUE / Float.SIZE_BYTES)
    return output.readbackContentSuspend().use { content ->
        val buffer = content.buffer.duplicate().order(ByteOrder.nativeOrder())
        buffer.rewind()
        require(buffer.remaining() == elementCount * Float.SIZE_BYTES) {
            "Expected ${elementCount * Float.SIZE_BYTES} bytes, got ${buffer.remaining()}"
        }
        FloatArray(elementCount) { buffer.float }
    }
}

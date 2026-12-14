package dev.spacepro.stereoviewer

import android.media.AudioAttributes
import android.media.SoundPool
import android.provider.Settings
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.platform.LocalContext

internal val LocalSelectCue = staticCompositionLocalOf<() -> Unit> { {} }

@Composable
internal fun SelectionSound(content: @Composable () -> Unit) {
    val context = LocalContext.current.applicationContext
    val pool = remember(context) {
        SoundPool.Builder().setMaxStreams(1).setAudioAttributes(
            AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_ASSISTANCE_SONIFICATION)
                .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build()
        ).build()
    }
    val sample = remember(pool) { pool.load(context, R.raw.select_cue, 1) }
    DisposableEffect(pool) { onDispose { pool.release() } }
    val play = remember(pool, sample) {
        {
            if (Settings.System.getInt(context.contentResolver, Settings.System.SOUND_EFFECTS_ENABLED, 1) != 0)
                pool.play(sample, .38f, .38f, 1, 0, 1f)
            Unit
        }
    }
    CompositionLocalProvider(LocalSelectCue provides play, content = content)
}

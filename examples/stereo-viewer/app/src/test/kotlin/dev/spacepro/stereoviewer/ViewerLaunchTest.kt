package dev.spacepro.stereoviewer

import android.content.ContentResolver
import android.content.Intent
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ViewerLaunchTest {
    private val view = Intent.ACTION_VIEW
    private val document = ContentResolver.SCHEME_CONTENT

    @Test fun newExternalDocumentOverridesTheCurrentSelection() {
        assertTrue(shouldOpenViewIntent(view, document, restoring = false, hasSelection = true))
        assertTrue(shouldOpenViewIntent(view, document, restoring = false, hasSelection = false))
    }

    @Test fun restoredExternalIntentReopensTheDocumentAfterProcessDeath() {
        assertTrue(shouldOpenViewIntent(view, document, restoring = true, hasSelection = false))
    }

    @Test fun configurationRecreationKeepsTheLiveSelectionAndPosition() {
        assertFalse(shouldOpenViewIntent(view, document, restoring = true, hasSelection = true))
    }

    @Test fun launcherAndUnsupportedSchemesLeaveSelectionToTheViewer() {
        assertFalse(shouldOpenViewIntent(Intent.ACTION_MAIN, null, restoring = false, hasSelection = false))
        assertFalse(shouldOpenViewIntent(Intent.ACTION_MAIN, document, restoring = true, hasSelection = false))
        assertFalse(shouldOpenViewIntent(view, "file", restoring = false, hasSelection = false))
        assertFalse(shouldOpenViewIntent(view, "https", restoring = true, hasSelection = false))
        assertFalse(shouldOpenViewIntent(view, null, restoring = true, hasSelection = false))
    }
}

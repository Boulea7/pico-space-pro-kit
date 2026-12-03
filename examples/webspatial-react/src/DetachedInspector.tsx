import { Ornament } from './components/Ornament'
import { MESSAGES, type Locale } from './i18n/messages'
import { SPATIAL_TOKENS, spatialSurfaceStyle } from './tokens/spatialTokens'

interface DetachedInspectorProps {
  spatialReady: boolean
  locale: Locale
  onToggleLocale: () => void
}

/**
 * Secondary PICO OS 6 Shared Space window opened via initScene()
 * so primary workspace and telemetry live side by side.
 */
export function DetachedInspector({
  spatialReady,
  locale,
  onToggleLocale,
}: DetachedInspectorProps) {
  const t = MESSAGES[locale]

  return (
    <main className="sp-detached-shell">
      <section
        className="sp-window"
        enable-xr
        style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.window, 'transparent')}
      >
        <header className="sp-header">
          <div>
            <h1>{t.detached.title}</h1>
            <p className="sp-subtitle">{t.detached.subtitle}</p>
          </div>
          <span className={spatialReady ? 'sp-badge ok' : 'sp-badge'}>
            {spatialReady ? t.badge.shortActive : t.badge.shortPreview}
          </span>
        </header>

        <div className="sp-body">
          <div
            className="sp-card"
            enable-xr
            style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card, 'transparent')}
          >
            <h2>{t.detached.cardTitle}</h2>
            <p>
              {t.detached.cardBody(
                SPATIAL_TOKENS.ergonomics.hitMinPx,
                SPATIAL_TOKENS.ergonomics.gapMinPx,
                SPATIAL_TOKENS.ergonomics.destructiveGapPx,
                SPATIAL_TOKENS.typography.bodyPx,
              )}
            </p>
            <p className="sp-meta">{t.detached.ornamentNote}</p>
            <div className="sp-actions">
              <button
                type="button"
                className="sp-btn primary"
                onClick={() => window.close()}
              >
                {t.detached.closeWindow}
              </button>
            </div>
          </div>
        </div>
      </section>

      <Ornament
        attachmentAnchor="bottom"
        contentAlignment="back"
        aria-label={t.ornamentAriaLabel}
      >
        <button
          type="button"
          className="sp-pill-btn accent"
          aria-label={t.ornament.langAria}
          onClick={onToggleLocale}
        >
          {t.ornament.langToggle}
        </button>
        <button
          type="button"
          className="sp-pill-btn"
          onClick={() => window.close()}
        >
          {t.detached.closeWindow}
        </button>
      </Ornament>
    </main>
  )
}

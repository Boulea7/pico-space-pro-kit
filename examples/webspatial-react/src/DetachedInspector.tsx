import { SPATIAL_TOKENS } from './tokens/spatialTokens'

interface DetachedInspectorProps {
  spatialReady: boolean
}

/**
 * Secondary PICO OS 6 Shared Space window opened via initScene()
 * so primary workspace and telemetry live side by side.
 */
export function DetachedInspector({ spatialReady }: DetachedInspectorProps) {
  return (
    <main className="sp-detached-shell">
      <section className="sp-window" enable-xr>
        <header className="sp-header">
          <div>
            <h1>Detached Spatial Inspector</h1>
            <p className="sp-subtitle">
              Secondary PICO OS 6 Shared Space window opened via <code>initScene()</code> so primary
              workspace and telemetry live side by side.
            </p>
          </div>
          <span className={spatialReady ? 'sp-badge ok' : 'sp-badge'}>
            {spatialReady ? 'WebSpatial Active' : '2D Preview'}
          </span>
        </header>

        <div className="sp-body">
          <div className="sp-card" enable-xr>
            <h2>Ergonomics Baseline</h2>
            <p>
              Hit target floor: {SPATIAL_TOKENS.ergonomics.hitMinPx}px · Control gap:{' '}
              {SPATIAL_TOKENS.ergonomics.gapMinPx}px · Destructive gap:{' '}
              {SPATIAL_TOKENS.ergonomics.destructiveGapPx}px · Body:{' '}
              {SPATIAL_TOKENS.typography.bodyPx}px Medium.
            </p>
            <div className="sp-actions">
              <button
                type="button"
                className="sp-btn primary"
                onClick={() => window.close()}
              >
                Close Window
              </button>
            </div>
          </div>
        </div>
      </section>
    </main>
  )
}

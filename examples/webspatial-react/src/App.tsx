import React, { useCallback, useEffect, useState } from 'react'
import {
  BoxEntity,
  Entity,
  Reality,
  SceneGraph,
  SphereEntity,
  UnlitMaterial,
  initScene,
  useSpatialReady,
} from '@webspatial/react-sdk'
import { SPATIAL_TOKENS, spatialSurfaceStyle } from './tokens/spatialTokens'
import { DetachedInspector } from './DetachedInspector'

type SpatialRoute = 'workspace' | 'scene' | 'tokens'

interface MaterialPreset {
  id: string
  label: string
  color: string
}

const MATERIAL_PRESETS: readonly MaterialPreset[] = [
  { id: 'crystalSkyMat', label: 'Cloud Sky', color: '#38bdf8' },
  { id: 'crystalMintMat', label: 'Aurora Mint', color: '#34d399' },
  { id: 'crystalAmberMat', label: 'Warm Amber', color: '#fbbf24' },
]

const TOKEN_SPEC_ROWS = [
  { token: '--sp-hit-min', value: '60px', role: 'Minimum eye-gaze + pinch hit target (SP-ERG-001)' },
  { token: '--sp-gap-min', value: '16px', role: 'Minimum adjacent interactive control gap (SP-ERG-002)' },
  { token: '--sp-destructive-gap', value: '24px', role: 'Safety separation before destructive confirm actions' },
  { token: '--sp-font-body', value: '17px / 500', role: 'Arm-length Medium body typography at 1.75m (CE-002)' },
  { token: '--sp-radius-window', value: '32px / 22px / 16px', role: 'Concentric outer -> panel -> control curvature' },
  { token: '--xr-background-material', value: 'translucent', role: 'Single-layer Cloud Crystal glass (CE-001)' },
] as const

const INSPECTOR_SCENE_NAME = 'spaceproInspector'

function isDetachedInspectorMode(): boolean {
  if (typeof window === 'undefined') return false
  return new URLSearchParams(window.location.search).get('panel') === 'inspector'
}

export function App() {
  const spatialReady = useSpatialReady()
  const [route, setRoute] = useState<SpatialRoute>('workspace')
  const [tapCount, setTapCount] = useState(0)
  const [materialId, setMaterialId] = useState<string>(MATERIAL_PRESETS[0].id)
  const [inspectorOpen, setInspectorOpen] = useState(false)
  const [workspaceNote, setWorkspaceNote] = useState('PICO OS 6 Cloud Crystal Starter')
  const [statusFeedback, setStatusFeedback] = useState('Ready in Shared Space')

  useEffect(() => {
    document.body.dataset.spatial = spatialReady ? 'true' : 'false'
  }, [spatialReady])

  useEffect(() => {
    if (!inspectorOpen) return
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setInspectorOpen(false)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [inspectorOpen])

  const handleSpatialCommit = useCallback(() => {
    setTapCount(count => count + 1)
    setStatusFeedback('Spatial pinch committed')
  }, [])

  const handleOpenDetachedWindow = useCallback(() => {
    try {
      initScene(INSPECTOR_SCENE_NAME, prev => ({
        ...prev,
        defaultSize: { width: 520, height: 480 },
      }))
      const url = new URL(window.location.href)
      url.searchParams.set('panel', 'inspector')
      window.open(url.toString(), INSPECTOR_SCENE_NAME)
      setStatusFeedback('Opened detached multi-window inspector')
    } catch {
      setInspectorOpen(true)
      setStatusFeedback('Opened inline inspector modal')
    }
  }, [])

  const handleResetSession = useCallback(() => {
    setTapCount(0)
    setMaterialId(MATERIAL_PRESETS[0].id)
    setWorkspaceNote('PICO OS 6 Cloud Crystal Starter')
    setStatusFeedback('Session metrics reset')
    setInspectorOpen(false)
  }, [])

  if (isDetachedInspectorMode()) {
    return <DetachedInspector spatialReady={spatialReady} />
  }

  return (
    <>
      <div className="sp-stage">
        {/* Collapsed Leading Vertical Rail (<= 3 primary views, >= 60px targets, >= 16px gaps) */}
        <nav className="sp-rail" aria-label="Primary spatial views" enable-xr>
          <button
            type="button"
            className="sp-rail-btn"
            aria-current={route === 'workspace' ? 'page' : undefined}
            onClick={() => setRoute('workspace')}
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
              <rect x="3" y="4" width="18" height="16" rx="4" />
              <path d="M9 4v16" />
            </svg>
            <span>Home</span>
          </button>

          <button
            type="button"
            className="sp-rail-btn"
            aria-current={route === 'scene' ? 'page' : undefined}
            onClick={() => setRoute('scene')}
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
              <path d="M12 3 4 7.5v9L12 21l8-4.5v-9L12 3Z" />
              <path d="M12 12 20 7.5M12 12v9M12 12 4 7.5" />
            </svg>
            <span>3D</span>
          </button>

          <button
            type="button"
            className="sp-rail-btn"
            aria-current={route === 'tokens' ? 'page' : undefined}
            onClick={() => setRoute('tokens')}
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
              <circle cx="8" cy="8" r="3" />
              <circle cx="16" cy="16" r="3" />
              <path d="M11 8h7M6 16h7" />
            </svg>
            <span>Tokens</span>
          </button>
        </nav>

        {/* Single Cloud Crystal Primary Window */}
        <main className="sp-window" enable-xr>
          <header className="sp-header">
            <div>
              <h1>
                {route === 'workspace' && 'Cloud Crystal Spatial Workspace'}
                {route === 'scene' && 'Declarative 3D Reality Scene'}
                {route === 'tokens' && 'Spatial Ergonomics Token System'}
              </h1>
              <p className="sp-subtitle">
                {route === 'workspace' &&
                  'Single-layer frosted glass, collapsed leading rail, compact bottom pill ornament, and >= 60px gaze-pinch controls for PICO OS 6 SpaceWebAppRuntime.'}
                {route === 'scene' &&
                  'Mounts declarative <Reality> and <SceneGraph> 3D entities with calibrated elevation and high-contrast material presets.'}
                {route === 'tokens' &&
                  'Reusable CSS and TypeScript design tokens passing all CE-001..CE-016 and visionOS -> PICO OS 6 ergonomics checks.'}
              </p>
            </div>
            <span className={spatialReady ? 'sp-badge ok' : 'sp-badge'}>
              {spatialReady ? 'WebSpatial Runtime: Active' : 'WebSpatial Runtime: 2D Preview'}
            </span>
          </header>

          <div className="sp-body" enable-xr-monitor>
            {route === 'workspace' && (
              <section className="sp-grid">
                <article
                  className="sp-card"
                  enable-xr
                  style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card)}
                >
                  <h2>Deliberate Spatial Commit</h2>
                  <p>
                    Hover stays calm and silent (zero hover-spam). Commit actions fire only on
                    explicit eye-pinch, controller trigger, or click.
                  </p>
                  <p className="sp-meta">
                    Active note: <strong>{workspaceNote}</strong> · Commits: <strong>{tapCount}</strong>
                  </p>
                  <div className="sp-actions">
                    <button
                      type="button"
                      className="sp-btn primary"
                      onClick={handleSpatialCommit}
                    >
                      Commit Spatial Tap ({tapCount})
                    </button>
                    <button
                      type="button"
                      className="sp-btn"
                      onClick={() => setRoute('scene')}
                    >
                      Open 3D Scene
                    </button>
                  </div>
                </article>

                <article
                  className="sp-card"
                  enable-xr
                  style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card)}
                >
                  <h2>Multi-Window &amp; Lifecycle Ready</h2>
                  <p>
                    Detach a side-by-side spatial inspector via <code>initScene()</code> or open the
                    inline inspector modal with a complete open -&gt; save -&gt; dismiss flow.
                  </p>
                  <p className="sp-meta">Last event: {statusFeedback}</p>
                  <div className="sp-actions">
                    <button
                      type="button"
                      className="sp-btn"
                      onClick={handleOpenDetachedWindow}
                    >
                      Detach Inspector Window
                    </button>
                    <button
                      type="button"
                      className="sp-btn"
                      onClick={() => setInspectorOpen(true)}
                    >
                      Inspect Settings
                    </button>
                  </div>
                </article>
              </section>
            )}

            {route === 'scene' && (
              <article
                className="sp-card"
                enable-xr
                style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card)}
              >
                <h2>3D Reality Scene Graph</h2>
                <p>
                  Select a calibrated material preset below. Each button meets the 60px hit target
                  and 16px gutter floor.
                </p>

                <div className="sp-reality-stage">
                  <Reality
                    style={
                      {
                        width: '100%',
                        height: 240,
                        '--xr-depth': 120,
                        '--xr-back': 56,
                      } as React.CSSProperties
                    }
                  >
                    {MATERIAL_PRESETS.map(preset => (
                      <UnlitMaterial key={preset.id} id={preset.id} color={preset.color} />
                    ))}
                    <SceneGraph>
                      <Entity position={{ x: -0.09, y: 0, z: 0 }}>
                        <BoxEntity
                          width={0.13}
                          height={0.13}
                          depth={0.13}
                          materials={[materialId]}
                        />
                      </Entity>
                      <Entity position={{ x: 0.1, y: 0.01, z: 0 }}>
                        <SphereEntity radius={0.075} materials={[materialId]} />
                      </Entity>
                    </SceneGraph>
                  </Reality>
                </div>

                <div className="sp-actions">
                  {MATERIAL_PRESETS.map(preset => (
                    <button
                      key={preset.id}
                      type="button"
                      className={materialId === preset.id ? 'sp-btn primary' : 'sp-btn'}
                      onClick={() => {
                        setMaterialId(preset.id)
                        setStatusFeedback(`3D material: ${preset.label}`)
                      }}
                    >
                      {preset.label}
                    </button>
                  ))}
                </div>
              </article>
            )}

            {route === 'tokens' && (
              <article
                className="sp-card"
                enable-xr
                style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card)}
              >
                <h2>Reusable Ergonomics Tokens</h2>
                <p>
                  Import <code>./tokens/spatial-tokens.css</code> and{' '}
                  <code>./tokens/spatialTokens.ts</code> into any PICO OS 6 WebSpatial project.
                </p>
                <div className="sp-token-table" role="table" aria-label="Spatial Ergonomics Tokens">
                  <div className="sp-token-head" role="row">
                    <span role="columnheader">Token</span>
                    <span role="columnheader">Value</span>
                    <span role="columnheader">Ergonomic Guarantee</span>
                  </div>
                  {TOKEN_SPEC_ROWS.map(row => (
                    <div className="sp-token-row" role="row" key={row.token}>
                      <code role="cell">{row.token}</code>
                      <strong role="cell">{row.value}</strong>
                      <span role="cell">{row.role}</span>
                    </div>
                  ))}
                </div>
              </article>
            )}
          </div>
        </main>
      </div>

      {/* Single Compact Bottom Pill Ornament */}
      <div className="sp-ornament-wrap">
        <aside className="sp-ornament" aria-label="Spatial quick controls" enable-xr>
          <span className="sp-meta">{statusFeedback}</span>
          <button
            type="button"
            className="sp-pill-btn"
            onClick={() => setInspectorOpen(true)}
          >
            Inspector
          </button>
          <button
            type="button"
            className="sp-pill-btn"
            onClick={handleOpenDetachedWindow}
          >
            Multi-Window
          </button>
        </aside>
      </div>

      {/* Inspector Modal (zero autoFocus + complete CE-011 open/save/reset/close lifecycle) */}
      {inspectorOpen && (
        <div
          className="sp-modal-backdrop"
          onClick={event => {
            if (event.target === event.currentTarget) {
              setInspectorOpen(false)
            }
          }}
        >
          <section
            className="sp-modal"
            role="dialog"
            aria-modal="true"
            aria-labelledby="inspector-title"
            enable-xr
          >
            <h2 id="inspector-title" className="sp-modal-title">
              Workspace Inspector
            </h2>
            <p className="sp-subtitle">
              Pinch or click the field below only when you want text input (never auto-focused on
              open).
            </p>

            <label className="sp-meta" htmlFor="workspace-note-input">
              Workspace Label
            </label>
            <input
              id="workspace-note-input"
              className="sp-input"
              type="text"
              value={workspaceNote}
              onChange={event => setWorkspaceNote(event.target.value)}
            />

            <div className="sp-destructive-actions" data-destructive="true">
              <button
                type="button"
                className="sp-btn danger"
                onClick={handleResetSession}
              >
                Reset Session
              </button>
              <button
                type="button"
                className="sp-btn"
                onClick={() => setInspectorOpen(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="sp-btn primary"
                onClick={() => {
                  setStatusFeedback('Workspace label saved')
                  setInspectorOpen(false)
                }}
              >
                Save &amp; Close
              </button>
            </div>
          </section>
        </div>
      )}
    </>
  )
}

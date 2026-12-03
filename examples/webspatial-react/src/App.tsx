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
import { Ornament } from './components/Ornament'
import { DetachedInspector } from './DetachedInspector'
import { MESSAGES, persistLocale, resolveInitialLocale, type Locale } from './i18n/messages'
import { SPATIAL_TOKENS, spatialSurfaceStyle } from './tokens/spatialTokens'

type SpatialRoute = 'workspace' | 'scene' | 'tokens'

const INSPECTOR_SCENE_NAME = 'spaceproInspector'

function isDetachedInspectorMode(): boolean {
  if (typeof window === 'undefined') return false
  return new URLSearchParams(window.location.search).get('panel') === 'inspector'
}

export function App() {
  const spatialReady = useSpatialReady()
  const [locale, setLocale] = useState<Locale>(resolveInitialLocale)
  const t = MESSAGES[locale]

  const [route, setRoute] = useState<SpatialRoute>('workspace')
  const [tapCount, setTapCount] = useState(0)
  const [materialId, setMaterialId] = useState<string>(t.scene.materials[0].id)
  const [inspectorOpen, setInspectorOpen] = useState(false)
  const [workspaceNote, setWorkspaceNote] = useState<string>(() => MESSAGES[resolveInitialLocale()].workspace.defaultNote)
  const [statusFeedback, setStatusFeedback] = useState<string>(() => MESSAGES[resolveInitialLocale()].workspace.defaultStatus)

  useEffect(() => {
    document.body.dataset.spatial = spatialReady ? 'true' : 'false'
  }, [spatialReady])

  useEffect(() => {
    document.documentElement.lang = locale
    document.title = t.documentTitle
    persistLocale(locale)
  }, [locale, t.documentTitle])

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

  const handleToggleLocale = useCallback(() => {
    setLocale(prev => {
      const next: Locale = prev === 'zh-CN' ? 'en-US' : 'zh-CN'
      const prevDefaults = MESSAGES[prev].workspace
      const nextMessages = MESSAGES[next]
      setWorkspaceNote(curr => (curr === prevDefaults.defaultNote ? nextMessages.workspace.defaultNote : curr))
      setStatusFeedback(nextMessages.feedback.localeSwitched)
      return next
    })
  }, [])

  const handleSpatialCommit = useCallback(() => {
    setTapCount(count => {
      const next = count + 1
      setStatusFeedback(MESSAGES[locale].feedback.pinchCommitted(next))
      return next
    })
  }, [locale])

  const handleOpenDetachedWindow = useCallback(() => {
    try {
      initScene(INSPECTOR_SCENE_NAME, prev => ({
        ...prev,
        defaultSize: { width: 540, height: 500 },
      }))
      const url = new URL(window.location.href)
      url.searchParams.set('panel', 'inspector')
      url.searchParams.set('lang', locale)
      window.open(url.toString(), INSPECTOR_SCENE_NAME)
      setStatusFeedback(t.feedback.detachedOpened)
    } catch {
      setInspectorOpen(true)
      setStatusFeedback(t.feedback.inlineOpened)
    }
  }, [locale, t.feedback.detachedOpened, t.feedback.inlineOpened])

  const handleResetSession = useCallback(() => {
    setTapCount(0)
    setMaterialId(t.scene.materials[0].id)
    setWorkspaceNote(t.workspace.defaultNote)
    setStatusFeedback(t.feedback.sessionReset)
    setInspectorOpen(false)
  }, [t])

  if (isDetachedInspectorMode()) {
    return (
      <DetachedInspector
        spatialReady={spatialReady}
        locale={locale}
        onToggleLocale={handleToggleLocale}
      />
    )
  }

  return (
    <>
      <div className="sp-stage">
        {/* Collapsed Leading Vertical Rail (<= 3 primary views, >= 60px targets, >= 16px gaps) */}
        <nav className="sp-rail" aria-label={t.navAriaLabel} enable-xr>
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
            <span>{t.rail.workspace}</span>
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
            <span>{t.rail.scene}</span>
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
            <span>{t.rail.tokens}</span>
          </button>
        </nav>

        {/* Single Cloud Crystal Primary Window */}
        <main className="sp-window" enable-xr style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.window, 'transparent')}>
          <header className="sp-header">
            <div>
              <h1>{t.headings[route]}</h1>
              <p className="sp-subtitle">{t.subtitles[route]}</p>
            </div>
            <span className={spatialReady ? 'sp-badge ok' : 'sp-badge'}>
              {spatialReady ? t.badge.active : t.badge.preview}
            </span>
          </header>

          <div className="sp-body" enable-xr-monitor>
            <div key={`${route}-${locale}`} className="sp-view-panel">
              {route === 'workspace' && (
                <section className="sp-grid">
                  <article
                    className="sp-card"
                    enable-xr
                    style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card, 'transparent')}
                  >
                    <h2>{t.workspace.commitTitle}</h2>
                    <p>{t.workspace.commitBody}</p>
                    <p className="sp-meta">
                      {t.workspace.activeNoteLabel}：<strong>{workspaceNote}</strong> ·{' '}
                      {t.workspace.commitCountLabel}：<strong>{tapCount}</strong>
                    </p>
                    <div className="sp-actions">
                      <button
                        type="button"
                        className="sp-btn primary"
                        onClick={handleSpatialCommit}
                      >
                        {t.workspace.commitButton(tapCount)}
                      </button>
                      <button
                        type="button"
                        className="sp-btn"
                        onClick={() => setRoute('scene')}
                      >
                        {t.workspace.open3dButton}
                      </button>
                    </div>
                  </article>

                  <article
                    className="sp-card"
                    enable-xr
                    style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card, 'transparent')}
                  >
                    <h2>{t.workspace.multiWinTitle}</h2>
                    <p>{t.workspace.multiWinBody}</p>
                    <p className="sp-meta">
                      {t.workspace.lastEventLabel}：{statusFeedback}
                    </p>
                    <div className="sp-actions">
                      <button
                        type="button"
                        className="sp-btn"
                        onClick={handleOpenDetachedWindow}
                      >
                        {t.workspace.detachButton}
                      </button>
                      <button
                        type="button"
                        className="sp-btn"
                        onClick={() => setInspectorOpen(true)}
                      >
                        {t.workspace.inspectButton}
                      </button>
                    </div>
                  </article>
                </section>
              )}

              {route === 'scene' && (
                <article
                  className="sp-card"
                  enable-xr
                  style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card, 'transparent')}
                >
                  <h2>{t.scene.title}</h2>
                  <p>{t.scene.body}</p>

                  <div className="sp-reality-stage">
                    <Reality
                      style={
                        {
                          width: '100%',
                          height: 248,
                          '--xr-depth': 124,
                          '--xr-back': 56,
                          '--xr-background-material': 'transparent',
                        } as React.CSSProperties
                      }
                    >
                      {t.scene.materials.map(preset => (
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
                    {t.scene.materials.map(preset => (
                      <button
                        key={preset.id}
                        type="button"
                        className={materialId === preset.id ? 'sp-btn primary' : 'sp-btn'}
                        onClick={() => {
                          setMaterialId(preset.id)
                          setStatusFeedback(t.scene.materialApplied(preset.label))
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
                  style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.card, 'transparent')}
                >
                  <h2>{t.tokens.title}</h2>
                  <p>
                    {t.tokens.bodyPrefix}
                    <code>./tokens/spatial-tokens.css</code>
                    {t.tokens.bodyConnector}
                    <code>./tokens/spatialTokens.ts</code>
                    {t.tokens.bodySuffix}
                  </p>
                  <div className="sp-token-table" role="table" aria-label={t.tokens.tableAria}>
                    <div className="sp-token-head" role="row">
                      <span role="columnheader">{t.tokens.colToken}</span>
                      <span role="columnheader">{t.tokens.colValue}</span>
                      <span role="columnheader">{t.tokens.colGuarantee}</span>
                    </div>
                    {t.tokens.rows.map(row => (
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
          </div>
        </main>
      </div>

      {/* Native WebSpatial 2.0 Bottom Pill Ornament (strictly bottom/back; zero banned top anchors) */}
      <Ornament
        attachmentAnchor="bottom"
        contentAlignment="back"
        aria-label={t.ornamentAriaLabel}
      >
        <span className="sp-meta sp-ornament-status">{statusFeedback}</span>
        <button
          type="button"
          className="sp-pill-btn"
          onClick={() => setInspectorOpen(true)}
        >
          {t.ornament.inspector}
        </button>
        <button
          type="button"
          className="sp-pill-btn"
          onClick={handleOpenDetachedWindow}
        >
          {t.ornament.multiWindow}
        </button>
        <button
          type="button"
          className="sp-pill-btn accent"
          aria-label={t.ornament.langAria}
          onClick={handleToggleLocale}
        >
          {t.ornament.langToggle}
        </button>
      </Ornament>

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
            style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.modal, 'transparent')}
          >
            <h2 id="inspector-title" className="sp-modal-title">
              {t.modal.title}
            </h2>
            <p className="sp-subtitle">{t.modal.subtitle}</p>

            <label className="sp-meta" htmlFor="workspace-note-input">
              {t.modal.inputLabel}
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
                {t.modal.reset}
              </button>
              <button
                type="button"
                className="sp-btn"
                onClick={() => setInspectorOpen(false)}
              >
                {t.modal.cancel}
              </button>
              <button
                type="button"
                className="sp-btn primary"
                onClick={() => {
                  setStatusFeedback(t.feedback.noteSaved)
                  setInspectorOpen(false)
                }}
              >
                {t.modal.save}
              </button>
            </div>
          </section>
        </div>
      )}
    </>
  )
}

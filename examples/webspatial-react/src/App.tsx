import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent } from 'react'
import { Reality, SceneGraph, BoxEntity, SphereEntity, UnlitMaterial, initScene, useSpatialReady } from '@webspatial/react-sdk'
import { CounterReading, DetachedInspector } from './DetachedInspector'
import { Glyph } from './components/Glyph'
import { Ornament } from './components/Ornament'
import { reflectedSurface } from './components/reflectLight'
import { MESSAGES, persistLocale, resolveInitialLocale, type Locale } from './i18n/messages'
import { SPATIAL_TOKENS, spatialSurfaceStyle } from './tokens/spatialTokens'
import { useCounter } from './useCounter'

const presets = [
  { id: 'slate', color: '#67727a' },
  { id: 'ocean', color: '#407c90' },
  { id: 'clay', color: '#a45c45' },
]
const measures = [
  SPATIAL_TOKENS.ergonomics.hitMinPx, SPATIAL_TOKENS.ergonomics.gapMinPx,
  SPATIAL_TOKENS.ergonomics.destructiveGapPx, SPATIAL_TOKENS.typography.bodyPx,
]
const environments = ['dunes', 'softbox', 'rim', 'white', 'black'] as const
const opaquePreference = '(prefers-reduced-transparency: reduce), (forced-colors: active)'
type Environment = typeof environments[number]
const environmentImages: Partial<Record<Environment, { src: string; width: number; height: number }>> = {
  dunes: { src: '/mesquite-dunes.webp', width: 1024, height: 768 },
  softbox: { src: '/studio-environment.webp', width: 1600, height: 900 },
  rim: { src: '/studio-environment-rim.webp', width: 1600, height: 900 },
}
type Panel = 'edit' | 'reset' | 'display'

export function App() {
  const spatialReady = useSpatialReady()
  const [locale, setLocale] = useState<Locale>(resolveInitialLocale)
  const t = MESSAGES[locale]
  const [view, setView] = useState(() => {
    const requested = new URLSearchParams(location.search).get('view')
    return requested === 'materials' ? 1 : requested === 'layout' ? 2 : 0
  })
  const { counter, mode, writeFailed, changeCounter } = useCounter()
  const [material, setMaterial] = useState(0)
  const [environment, setEnvironment] = useState<Environment>(() => {
    const requested = new URLSearchParams(location.search).get('environment')
    return environments.find(item => item === requested) ?? 'dunes'
  })
  const environmentImage = environmentImages[environment]
  const [surface, setSurface] = useState<'frosted' | 'solid'>(() => {
    try {
      return localStorage.getItem('spacepro.webspatial.surface') === 'solid' ? 'solid' : 'frosted'
    } catch {
      return 'frosted'
    }
  })
  const [reducedTransparency, setReducedTransparency] = useState(() => matchMedia(opaquePreference).matches)
  const glassAvailable = !reducedTransparency && (CSS.supports('backdrop-filter: blur(8px)') || CSS.supports('-webkit-backdrop-filter: blur(8px)'))
  const shownSurface = glassAvailable ? surface : 'solid'
  const [panel, setPanel] = useState<Panel | null>(null)
  const [draft, setDraft] = useState('')
  const dialog = useRef<HTMLDialogElement>(null)
  const panelTitle = useRef<HTMLHeadingElement>(null)
  const detached = new URLSearchParams(location.search).get('panel') === 'inspector'

  useEffect(() => {
    if (detached) return
    const url = new URL(location.href)
    if (view === 0) url.searchParams.delete('view')
    else url.searchParams.set('view', view === 1 ? 'materials' : 'layout')
    if (view === 1) url.searchParams.set('environment', environment)
    else url.searchParams.delete('environment')
    if (url.search !== location.search) history.replaceState(history.state, '', url)
  }, [view, environment, detached])

  useEffect(() => {
    document.documentElement.lang = locale
    document.title = detached ? t.detached : t.title
    document.body.dataset.spatial = String(spatialReady)
  }, [locale, t, spatialReady, detached])

  useEffect(() => {
    if (!panel || !dialog.current) return
    // A deliberate panel change announces its heading without opening an input keyboard.
    panelTitle.current?.setAttribute('autofocus', '')
    if (!dialog.current.open) dialog.current.showModal()
    panelTitle.current?.focus({ preventScroll: true })
  }, [panel])

  useEffect(() => {
    const preference = matchMedia(opaquePreference)
    const changed = () => setReducedTransparency(preference.matches)
    preference.addEventListener('change', changed)
    return () => preference.removeEventListener('change', changed)
  }, [])

  function chooseSurface(next: 'frosted' | 'solid') {
    setSurface(next)
    try {
      localStorage.setItem('spacepro.webspatial.surface', next)
    } catch {
      // The selection still applies for the life of this window.
    }
  }

  function navigateTabs(event: KeyboardEvent<HTMLDivElement>) {
    const destinations: Partial<Record<string, number>> = { ArrowRight: (view + 1) % 3, ArrowLeft: (view + 2) % 3, Home: 0, End: 2 }
    const next = destinations[event.key]
    if (next === undefined) return
    event.preventDefault()
    setView(next)
    event.currentTarget.querySelector<HTMLButtonElement>('#view-tab-' + next)?.focus()
  }

  function openDisplay() {
    if (mode !== 'shared') { setPanel('display'); return }
    try {
      if (spatialReady) {
        initScene('spaceproInspector', previous => ({ ...previous, defaultSize: { width: 480, height: 420 } }))
      }
      const url = new URL(location.href)
      url.searchParams.set('panel', 'inspector')
      url.searchParams.set('lang', locale)
      if (window.open(url, 'spaceproInspector')) return
    } catch {
      // Some embedded runtimes only support a single window.
    }
    setPanel('display')
  }

  if (detached) return <DetachedInspector {...counter} locale={locale} localOnly={mode === 'local'} />

  return (
    <div className="sp-stage" data-surface={shownSurface} data-light={environment === 'rim' && view === 1 ? 'rim' : 'softbox'}>
      <main className="sp-window" enable-xr style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.window)}>
        <header className="sp-header">
          <span className="sp-brand"><img src="/icon-spatial.svg" width="25" height="25" alt="" />{t.title}</span>
          <button type="button" className="sp-quiet" aria-label={t.langAria} onClick={() => {
            const next = locale === 'zh-CN' ? 'en-US' : 'zh-CN'
            persistLocale(next)
            setLocale(next)
          }}><Glyph name="globe" />{t.language}</button>
        </header>
        <div className="sp-body" enable-xr-monitor>
          <section className="sp-view-panel" id="active-view" role="tabpanel" aria-labelledby={'view-tab-' + view} key={view}>
            <div className={view === 1 ? 'sp-material-heading' : undefined}>
              <h1>{[t.counter, t.glass, t.sizes][view]}</h1>
              {view === 1 && <label className="sp-environment">
                <select aria-label={t.environment} value={environment} onChange={event => setEnvironment(event.target.value as Environment)}>
                  {environments.map(option => <option value={option} key={option}>{t.environments[option]}</option>)}
                </select>
                <Glyph name="chevron-down" />
              </label>}
            </div>
            {view === 0 && <>
              <CounterReading {...counter} locale={locale} actions={{
                ready: mode !== 'loading',
                increment: () => changeCounter(current => ({ ...current, count: Math.min(Number.MAX_SAFE_INTEGER, current.count + 1) })),
                decrement: () => changeCounter(current => ({ ...current, count: Math.max(0, current.count - 1) })),
                rename: () => { setDraft(counter.name); setPanel('edit') },
              }} />
              {mode === 'local' && <p role="status">{t.localOnly}</p>}
              {writeFailed && !panel && <p role="alert">{t.writeFailed}</p>}
              <button type="button" className="sp-link" disabled={mode === 'loading'} onClick={openDisplay}><Glyph name="external-link" />{t.detach}</button>
            </>}
            {view === 1 && <>
              <p className="sp-intro">{glassAvailable ? t.surfaceHelp : t.reduce}</p>
              <figure className="sp-swatch-stage" data-environment={environment} aria-describedby="environment-caption">
                {environmentImage && <img className="sp-landscape" {...environmentImage}
                  alt={environment === 'dunes' ? t.pictureAlt : t.studioAlt} />}
                <div className="sp-surface-options" role="group" aria-label={t.surfaceLabel}>
                  {(['frosted', 'solid'] as const).map(kind => (
                    <button key={kind} type="button" className={'sp-sample sp-sample-' + kind}
                      {...(kind === 'frosted' && glassAvailable ? reflectedSurface : {})}
                      aria-pressed={shownSurface === kind} disabled={kind === 'frosted' && !glassAvailable}
                      onClick={() => chooseSurface(kind)}>
                      <Glyph name={kind === 'frosted' ? 'droplet' : 'square'} />
                      <span className="sp-sample-label"><strong>{t[kind]}</strong><span>{kind === 'frosted' ? t.frostedNote : t.solidNote}</span></span>
                      {shownSurface === kind && <span className="sp-chosen"><Glyph name="check" /></span>}
                    </button>
                  ))}
                </div>
              </figure>
              <p id="environment-caption" className="sp-credit">{t.environmentCaptions[environment]}</p>
              <details className="sp-geometry">
                <summary><Glyph name="box" />{t.geometry}</summary>
                <p>{t.sceneHint}</p>
                <div className="sp-preview" style={{ '--swatch': presets[material].color } as CSSProperties}>
                  {spatialReady ? (
                    <Reality style={{ width: '100%', height: 220, '--xr-depth': 124, '--xr-back': 56 } as CSSProperties}>
                      {presets.map(item => <UnlitMaterial key={item.id} id={item.id} color={item.color} />)}
                      <SceneGraph>
                        <BoxEntity position={{ x: -0.09, y: 0, z: 0 }} width={0.13} height={0.13} depth={0.13} materials={[presets[material].id]} />
                        <SphereEntity position={{ x: 0.1, y: 0, z: 0 }} radius={0.075} materials={[presets[material].id]} />
                      </SceneGraph>
                    </Reality>
                  ) : <div className="sp-shapes" aria-hidden="true"><i /><i /></div>}
                  <span className="sp-preview-mode">{spatialReady ? t.spatial : t.flat}</span>
                </div>
                <div className="sp-actions">
                  {presets.map((item, index) => (
                    <button type="button" key={item.id} aria-pressed={material === index} onClick={() => setMaterial(index)}>
                      <span className="sp-swatch" style={{ backgroundColor: item.color }} />{t.colors[index]}
                      <span className="sp-color-check">{material === index && <Glyph name="check" />}</span>
                    </button>
                  ))}
                </div>
              </details>
            </>}
            {view === 2 && <>
              <dl className="sp-measures">
                {measures.map((value, index) => <div key={index}><dt>{t.sizeLabels[index]}</dt><dd>{value} px</dd></div>)}
              </dl>
            </>}
          </section>
        </div>
      </main>

      <Ornament attachmentAnchor="bottom" contentAlignment="back" aria-label={t.tools}>
        <div className="sp-segments" role="tablist" aria-label={t.nav} onKeyDown={navigateTabs} style={{ '--view': view } as CSSProperties}>
          {t.tabs.map((label, index) => (
            <button key={index} id={'view-tab-' + index} type="button" role="tab" aria-controls="active-view"
              aria-selected={view === index} tabIndex={view === index ? 0 : -1} onClick={() => setView(index)}>
              <Glyph name={(['hash', 'layers', 'sliders'] as const)[index]} />{label}
            </button>
          ))}
        </div>
      </Ornament>

      <dialog ref={dialog} className="sp-dialog" aria-labelledby="panel-title" onClose={() => setPanel(null)}>
        {panel && <>
          <h2 id="panel-title" ref={panelTitle} tabIndex={-1}>{panel === 'edit' ? t.edit : panel === 'reset' ? t.resetTitle : t.detached}</h2>
          {writeFailed && <p role="alert">{t.writeFailed}</p>}
          {panel === 'display' ? <>
            <p>{t.inline}</p>
            <CounterReading {...counter} locale={locale} />
            <button type="button" onClick={() => dialog.current?.close()}>{t.close}</button>
          </> : panel === 'reset' ? <>
            <p>{t.resetHint}</p>
            <div className="sp-actions sp-confirm">
              <button type="button" onClick={() => setPanel('edit')}>{t.cancel}</button>
              <button type="button" className="sp-danger" onClick={async event => {
                const button = event.currentTarget
                if (await changeCounter(current => ({ ...current, count: 0 })) && button.isConnected) dialog.current?.close()
              }}>{t.reset}</button>
            </div>
          </> : <form onSubmit={async event => {
            event.preventDefault()
            const form = event.currentTarget
            const name = draft.trim()
            if (await changeCounter(current => ({ ...current, name })) && form.isConnected) dialog.current?.close()
          }}>
            <label htmlFor="counter-name">{t.name}</label>
            <input id="counter-name" value={draft} placeholder={t.unnamed} maxLength={48} onChange={event => setDraft(event.target.value)} />
            <div className="sp-actions">
              <button type="button" onClick={() => dialog.current?.close()}>{t.cancel}</button>
              <button type="submit" className="sp-primary">{t.save}</button>
            </div>
            <button type="button" className="sp-link sp-danger" disabled={counter.count === 0} onClick={() => setPanel('reset')}>{t.reset}</button>
          </form>}
        </>}
      </dialog>
    </div>
  )
}

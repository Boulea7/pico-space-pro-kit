import { useEffect, useRef, useState, type CSSProperties, type KeyboardEvent } from 'react'
import { Reality, SceneGraph, BoxEntity, SphereEntity, UnlitMaterial, initScene, useSpatialReady } from '@webspatial/react-sdk'
import { CounterReading, DetachedInspector } from './DetachedInspector'
import { Glyph } from './components/Glyph'
import { Ornament } from './components/Ornament'
import { MESSAGES, persistLocale, resolveInitialLocale, type Locale } from './i18n/messages'
import { SPATIAL_TOKENS, spatialSurfaceStyle } from './tokens/spatialTokens'

const storeKey = 'spacepro.webspatial.counter'
const presets = [
  { id: 'slate', color: '#67727a' },
  { id: 'ocean', color: '#407c90' },
  { id: 'clay', color: '#a45c45' },
]
const measures = [
  SPATIAL_TOKENS.ergonomics.hitMinPx, SPATIAL_TOKENS.ergonomics.gapMinPx,
  SPATIAL_TOKENS.ergonomics.destructiveGapPx, SPATIAL_TOKENS.typography.bodyPx,
]
type Counter = { name: string; count: number }
type Panel = 'edit' | 'reset' | 'display'

function readCounter(): Counter {
  try {
    const data = JSON.parse(localStorage.getItem(storeKey) || 'null')
    if (data && typeof data.name === 'string' && Number.isSafeInteger(data.count) && data.count >= 0) {
      return { name: data.name, count: data.count }
    }
  } catch {
    // Storage can be unavailable in a private window, or belong to an older sample.
  }
  return { name: '', count: 0 }
}

export function App() {
  const spatialReady = useSpatialReady()
  const [locale, setLocale] = useState<Locale>(resolveInitialLocale)
  const t = MESSAGES[locale]
  const [view, setView] = useState(0)
  const [counter, setCounter] = useState(readCounter)
  const [material, setMaterial] = useState(0)
  const [surface, setSurface] = useState<'frosted' | 'solid'>(() => {
    try {
      return localStorage.getItem('spacepro.webspatial.surface') === 'solid' ? 'solid' : 'frosted'
    } catch {
      return 'frosted'
    }
  })
  const [reducedTransparency, setReducedTransparency] = useState(() => matchMedia('(prefers-reduced-transparency: reduce)').matches)
  const glassAvailable = !reducedTransparency && (CSS.supports('backdrop-filter: blur(8px)') || CSS.supports('-webkit-backdrop-filter: blur(8px)'))
  const shownSurface = glassAvailable ? surface : 'solid'
  const [panel, setPanel] = useState<Panel | null>(null)
  const [draft, setDraft] = useState('')
  const dialog = useRef<HTMLDialogElement>(null)
  const detached = new URLSearchParams(location.search).get('panel') === 'inspector'

  useEffect(() => {
    document.documentElement.lang = locale
    document.title = detached ? t.detached : t.title
    document.body.dataset.spatial = String(spatialReady)
  }, [locale, t, spatialReady, detached])

  useEffect(() => {
    const sync = (event: StorageEvent) => {
      if (event.key === storeKey || event.key === null) setCounter(readCounter())
    }
    window.addEventListener('storage', sync)
    return () => window.removeEventListener('storage', sync)
  }, [])

  useEffect(() => {
    if (!panel || !dialog.current) return
    const element = dialog.current
    if (!element.open) element.showModal()
  }, [panel])

  useEffect(() => {
    const preference = matchMedia('(prefers-reduced-transparency: reduce)')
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

  function saveCounter(next: Counter) {
    setCounter(next)
    try {
      localStorage.setItem(storeKey, JSON.stringify(next))
    } catch {
      // Edits remain available in this window.
    }
  }

  function openDisplay() {
    try {
      // Both windows read this value. With storage disabled, keep the live display inline.
      localStorage.setItem(storeKey, JSON.stringify(counter))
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

  if (detached) return <DetachedInspector {...counter} locale={locale} />

  return (
    <div className="sp-stage" data-surface={shownSurface}>
      <main className="sp-window" enable-xr style={spatialSurfaceStyle(SPATIAL_TOKENS.elevation.window)}>
        <header className="sp-header">
          <span className="sp-brand"><Glyph name="layers" />{t.title}</span>
          <button type="button" className="sp-quiet" aria-label={t.langAria} onClick={() => {
            const next = locale === 'zh-CN' ? 'en-US' : 'zh-CN'
            persistLocale(next)
            setLocale(next)
          }}><Glyph name="globe" />{t.language}</button>
        </header>
        <div className="sp-body" enable-xr-monitor>
          <section className="sp-view-panel" id="active-view" role="tabpanel" aria-labelledby={'view-tab-' + view} key={view}>
            <h1>{[t.counter, t.glass, t.sizes][view]}</h1>
            {view === 0 && <>
              <CounterReading {...counter} locale={locale} actions={{
                increment: () => saveCounter({ ...counter, count: counter.count + 1 }),
                decrement: () => saveCounter({ ...counter, count: counter.count - 1 }),
                rename: () => { setDraft(counter.name); setPanel('edit') },
              }} />
              <button type="button" className="sp-link" onClick={openDisplay}><Glyph name="external-link" />{t.detach}</button>
            </>}
            {view === 1 && <>
              <p className="sp-intro">{glassAvailable ? t.surfaceHelp : t.reduce}</p>
              <figure className="sp-swatch-stage">
                <img className="sp-landscape" src="/mesquite-dunes.webp" width="1024" height="768" alt={t.pictureAlt} />
                <div className="sp-surface-options" role="group" aria-label={t.surfaceLabel}>
                  {(['frosted', 'solid'] as const).map(kind => (
                    <button key={kind} type="button" className={'sp-sample sp-sample-' + kind}
                      aria-pressed={shownSurface === kind} disabled={kind === 'frosted' && !glassAvailable}
                      onClick={() => chooseSurface(kind)}>
                      <Glyph name={kind === 'frosted' ? 'droplet' : 'square'} />
                      <span className="sp-sample-label"><strong>{t[kind]}</strong><span>{kind === 'frosted' ? t.frostedNote : t.solidNote}</span></span>
                      {shownSurface === kind && <span className="sp-chosen"><Glyph name="check" /></span>}
                    </button>
                  ))}
                </div>
              </figure>
              <p className="sp-credit">{t.picture} · NPS</p>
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
          <h2 id="panel-title" tabIndex={-1}>{panel === 'edit' ? t.edit : panel === 'reset' ? t.resetTitle : t.detached}</h2>
          {panel === 'display' ? <>
            <p>{t.inline}</p>
            <CounterReading {...counter} locale={locale} />
            <button type="button" onClick={() => dialog.current?.close()}>{t.close}</button>
          </> : panel === 'reset' ? <>
            <p>{t.resetHint}</p>
            <div className="sp-actions sp-confirm">
              <button type="button" onClick={() => setPanel('edit')}>{t.cancel}</button>
              <button type="button" className="sp-danger" onClick={() => { saveCounter({ ...counter, count: 0 }); dialog.current?.close() }}>{t.reset}</button>
            </div>
          </> : <form onSubmit={event => {
            event.preventDefault()
            saveCounter({ ...counter, name: draft.trim() })
            dialog.current?.close()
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

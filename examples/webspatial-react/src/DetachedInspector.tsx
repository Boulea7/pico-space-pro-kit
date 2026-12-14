import { Glyph } from './components/Glyph'
import { MESSAGES, type Locale } from './i18n/messages'

interface DisplayProps {
  count: number
  name: string
  locale: Locale
}

interface CounterActions {
  ready: boolean
  increment: () => void
  decrement: () => void
  rename: () => void
}

export function CounterReading({ count, name, locale, actions }: DisplayProps & { actions?: CounterActions }) {
  const t = MESSAGES[locale]
  return (
    <div className={actions ? 'sp-reading sp-meter' : 'sp-reading'}>
      <div className="sp-meter-heading">
        <p className="sp-label">{name || t.unnamed}</p>
        {actions && (
          <button type="button" className="sp-edit" disabled={!actions.ready} onClick={actions.rename} title={t.edit}>
            <Glyph name="edit-3" /><span>{t.edit}</span>
          </button>
        )}
      </div>
      <div className={actions ? 'sp-stepper' : undefined}>
        {actions && <button type="button" className="sp-step" onClick={actions.decrement}
          disabled={!actions.ready || count === 0} aria-label={t.subtract} title={t.subtract}><Glyph name="minus" /></button>}
        <output aria-label={t.counter} className="sp-number">{count.toLocaleString(locale)}</output>
        {actions && <button type="button" className="sp-step sp-increment" onClick={actions.increment}
          disabled={!actions.ready || count === Number.MAX_SAFE_INTEGER} aria-label={t.add} title={t.add}><Glyph name="plus" /></button>}
      </div>
      {actions && <p className="sp-meter-hint">{t.hint}</p>}
    </div>
  )
}

export function DetachedInspector(props: DisplayProps & { localOnly: boolean }) {
  const t = MESSAGES[props.locale]
  return (
    <main className="sp-window sp-detached" enable-xr>
      <h1>{t.detached}</h1>
      <CounterReading {...props} />
      {props.localOnly && <p role="status">{t.localOnly}</p>}
      <button type="button" onClick={() => {
        if (window.opener) {
          window.close()
        } else {
          const url = new URL(location.href)
          url.searchParams.delete('panel')
          location.replace(url)
        }
      }}>{window.opener ? t.close : t.returnMain}</button>
    </main>
  )
}

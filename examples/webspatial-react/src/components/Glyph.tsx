type Name = 'layers' | 'hash' | 'sliders' | 'globe' | 'edit-3' | 'external-link' | 'minus' | 'plus' | 'check' | 'droplet' | 'square' | 'box' | 'chevron-down'

export function Glyph({ name }: { name: Name }) {
  return (
    <svg className="sp-glyph" viewBox="0 0 24 24" fill="none" stroke="currentColor"
      strokeWidth={1.7} strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <use href={'/feather.svg#' + name} />
    </svg>
  )
}

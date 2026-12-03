import type { PointerEvent } from 'react'

// A cursor moves the softbox reflection a little; the surface and its hit target stay still.
export const reflectedSurface = {
  onPointerMove(event: PointerEvent<HTMLElement>) {
    if (event.pointerType === 'touch' || matchMedia('(prefers-reduced-motion: reduce)').matches) return
    const surface = event.currentTarget
    const bounds = surface.getBoundingClientRect()
    const x = Math.max(-1, Math.min(1, (event.clientX - bounds.left) / bounds.width * 2 - 1))
    const y = Math.max(-1, Math.min(1, (event.clientY - bounds.top) / bounds.height * 2 - 1))
    surface.style.setProperty('--sp-ray-tilt', (x * 8 - y * 3).toFixed(1) + 'deg')
    surface.style.setProperty('--sp-ray-x', (x * 9).toFixed(1) + '%')
    surface.style.setProperty('--sp-ray-y', (y * 7).toFixed(1) + '%')
  },
  onPointerLeave(event: PointerEvent<HTMLElement>) {
    for (const variable of ['--sp-ray-tilt', '--sp-ray-x', '--sp-ray-y']) {
      event.currentTarget.style.removeProperty(variable)
    }
  },
}

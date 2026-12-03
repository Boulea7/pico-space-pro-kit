import type React from 'react'

/**
 * Allowed WebSpatial 2.0 <Ornament> attachment anchors on PICO OS 6.
 * Explicitly excludes banned `top` / `topFront` / `topBack` system-chrome edges (SP-WEBSPATIAL-001).
 */
export type OrnamentAttachmentAnchor =
  | 'bottom'
  | 'bottomLeading'
  | 'bottomTrailing'
  | 'leading'
  | 'trailing'

export type OrnamentContentAlignment = 'back' | 'center' | 'front'

/**
 * Typed Spatial Ergonomics Tokens for PICO OS 6 WebSpatial React 2.0.
 * Mirrors `./spatial-tokens.css` so TypeScript components, <Ornament> bars,
 * and <Reality> scenes share one calibrated source of truth.
 */
export const SPATIAL_TOKENS = Object.freeze({
  ergonomics: {
    hitMinPx: 60,
    gapMinPx: 16,
    destructiveGapPx: 24,
    sectionGapPx: 24,
    railWidthPx: 88,
    maxPrimaryRailItems: 5,
  },
  radii: {
    windowPx: 32,
    panelPx: 22,
    controlPx: 16,
    pillPx: 999,
  },
  typography: {
    displayPx: 26,
    titlePx: 20,
    bodyPx: 17,
    metaPx: 14,
    bodyWeight: 500,
    strongWeight: 600,
  },
  elevation: {
    window: 8,
    card: 22,
    rail: 28,
    ornament: 38,
    modal: 56,
  },
  spring: {
    enter: '340ms cubic-bezier(0.22, 1.18, 0.36, 1)',
    snappy: '240ms cubic-bezier(0.2, 1.12, 0.32, 1)',
    settle: '280ms cubic-bezier(0.16, 1, 0.3, 1)',
  },
  cssVars: {
    hitMin: 'var(--sp-hit-min)',
    gapMin: 'var(--sp-gap-min)',
    destructiveGap: 'var(--sp-destructive-gap)',
    glassWindow: 'var(--sp-glass-window)',
    glassSurface: 'var(--sp-glass-surface)',
    glassPill: 'var(--sp-glass-pill)',
  },
} as const)

export interface SpatialStyle extends React.CSSProperties {
  '--xr-back'?: number | string
  '--xr-depth'?: number | string
  '--xr-background-material'?: 'none' | 'transparent' | 'thin' | 'translucent' | 'regular' | 'thick'
}

export function spatialSurfaceStyle(
  back: number,
  material: SpatialStyle['--xr-background-material'] = 'transparent',
  extra?: React.CSSProperties,
): SpatialStyle {
  return {
    ...extra,
    '--xr-back': back,
    '--xr-background-material': material,
  }
}

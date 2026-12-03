import React from 'react'
import { reflectedSurface } from './reflectLight'
import {
  SPATIAL_TOKENS,
  spatialSurfaceStyle,
  type OrnamentAttachmentAnchor,
  type OrnamentContentAlignment,
  type SpatialStyle,
} from '../tokens/spatialTokens'

export interface OrnamentProps {
  /**
   * Window-edge anchor for the floating ornament.
   * PICO OS 6 reserves the top edge for system chrome, so top anchors are disallowed at compile time (SP-WEBSPATIAL-001).
   */
  attachmentAnchor: OrnamentAttachmentAnchor
  /**
   * Alignment of the ornament plane along depth/content axis (`back` keeps the pill cleanly seated behind interactive press depth).
   */
  contentAlignment?: OrnamentContentAlignment
  /** Positive WebSpatial Z-axis elevation (`--xr-back`, avoids #1340 z=0 clipping). */
  zOffset?: number
  /** Spatial host material (defaults to `transparent` so Cloud Crystal pill glass composites over passthrough). */
  material?: SpatialStyle['--xr-background-material']
  /** Optional visibility toggle driving smooth spring enter/exit transitions. */
  visible?: boolean
  'aria-label': string
  className?: string
  children: React.ReactNode
}

/**
 * WebSpatial 2.0 native floating <Ornament> surface calibrated for PICO OS 6 SpaceWebAppRuntime.
 * Uses `--xr-background-material: transparent` + `enable-xr` + positive `--xr-back` elevation.
 */
export function Ornament({
  attachmentAnchor,
  contentAlignment = 'back',
  zOffset = SPATIAL_TOKENS.elevation.ornament,
  material = 'transparent',
  visible = true,
  'aria-label': ariaLabel,
  className,
  children,
}: OrnamentProps) {
  const depthBias =
    contentAlignment === 'front' ? zOffset + 10 : contentAlignment === 'center' ? zOffset + 4 : zOffset

  return (
    <div
      className={`sp-ornament-anchor sp-ornament-anchor--${attachmentAnchor}${visible ? ' is-visible' : ' is-hidden'}`}
      data-attachment-anchor={attachmentAnchor}
      data-content-alignment={contentAlignment}
      enable-xr
      style={spatialSurfaceStyle(depthBias, 'transparent')}
    >
      <aside
        {...reflectedSurface}
        className={className ? `sp-ornament ${className}` : 'sp-ornament'}
        aria-label={ariaLabel}
        data-attachment-anchor={attachmentAnchor}
        data-content-alignment={contentAlignment}
        enable-xr
        style={spatialSurfaceStyle(depthBias, material)}
      >
        {children}
      </aside>
    </div>
  )
}

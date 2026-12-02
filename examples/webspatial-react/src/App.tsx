import React, { useCallback, useState } from 'react'
import {
  BoxEntity,
  Entity,
  Reality,
  SceneGraph,
  UnlitMaterial,
  useSpatialReady,
} from '@webspatial/react-sdk'

const DEMO_MAT_ID = 'spaceproAccentMat'

export function App() {
  const spatialReady = useSpatialReady()
  const [tapCount, setTapCount] = useState(0)

  const handleSpatialTap = useCallback(() => {
    setTapCount(c => c + 1)
  }, [])

  return (
    <main className="shell">
      <header className="hero" enable-xr>
        <h1>PICO Space Pro · WebSpatial + React 2.0</h1>
        <p>
          Runs as a normal 2D React app in desktop browsers and upgrades tagged
          panels and the <code>&lt;Reality&gt;</code> scene graph inside
          PICO OS 6 <code>SpaceWebAppRuntime</code> (Chromium M138).
        </p>
        <div className="status-row">
          <span className={spatialReady ? 'badge ok' : 'badge'}>
            WebSpatial Runtime: {spatialReady ? 'Active' : '2D Fallback'}
          </span>
          <span className="badge">SDK: @webspatial/react-sdk@2.0.0</span>
        </div>
      </header>

      <section className="cards" enable-xr-monitor>
        <div
          className="card interactive"
          enable-xr
          onSpatialTap={handleSpatialTap}
          onClick={handleSpatialTap}
        >
          <h2>Elevated Spatial Card</h2>
          <p>
            Uses <code>enable-xr</code> + <code>--xr-back</code> +{' '}
            <code>--xr-background-material: translucent</code>.
          </p>
          <strong>Tap / SpatialTap count: {tapCount}</strong>
        </div>

        <div className="card" enable-xr>
          <h2>3D Reality Scene Graph</h2>
          <p>
            Mounts declarative <code>&lt;SceneGraph&gt;</code> entities inside{' '}
            <code>&lt;Reality&gt;</code> when booted in WebSpatial runtime.
          </p>
          <Reality
            style={
              {
                width: '100%',
                height: 200,
                borderRadius: 12,
                '--xr-depth': 120,
                '--xr-back': 60,
              } as React.CSSProperties
            }
          >
            <UnlitMaterial id={DEMO_MAT_ID} color="#4c93ff" />
            <SceneGraph>
              <Entity>
                <BoxEntity
                  width={0.14}
                  height={0.14}
                  depth={0.14}
                  materials={[DEMO_MAT_ID]}
                />
              </Entity>
            </SceneGraph>
          </Reality>
        </div>
      </section>
    </main>
  )
}

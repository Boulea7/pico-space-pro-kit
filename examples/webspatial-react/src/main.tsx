import React from 'react'
import { createRoot } from 'react-dom/client'
import { SpatialBoot, type WebSpatialBootError } from '@webspatial/react-sdk'
import { App } from './App'
import './styles.css'

const rootEl = document.getElementById('root')
if (!rootEl) {
  throw new Error('#root element not found')
}

createRoot(rootEl).render(
  <React.StrictMode>
    <SpatialBoot
      onError={(err: WebSpatialBootError) => {
        console.error('[spacepro-webspatial-react] SpatialBoot error:', err)
      }}
    >
      <App />
    </SpatialBoot>
  </React.StrictMode>,
)

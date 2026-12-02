import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// @webspatial/react-sdk 2.0.0 uses runtime detection + tsconfig jsxImportSource,
// so @webspatial/vite-plugin is no longer required.
export default defineConfig({
  plugins: [react()],
  optimizeDeps: {
    include: ['react', 'react-dom'],
  },
})

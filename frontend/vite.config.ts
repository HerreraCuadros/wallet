import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The browser calls /api/... and Vite forwards it to the Go service,
// stripping the /api prefix. This avoids CORS without touching the backend.
export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
})

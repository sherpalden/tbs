import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Proxy API calls to the Go backend during development so the app uses clean,
// same-origin relative URLs (/api/...) and avoids CORS. In production the app
// would be served behind the same origin as the API.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
      '/healthz': 'http://localhost:8080',
    },
  },
})

import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const { BACKEND_PORT } = loadEnv(mode, '..', 'BACKEND_PORT')
  const target = process.env.API_PROXY_TARGET || `http://127.0.0.1:${BACKEND_PORT || '8080'}`

  return {
    plugins: [react(), tailwindcss()],
    server: {
      proxy: {
        '/api/': target,
        '/healthz': target,
      },
    },
  }
})

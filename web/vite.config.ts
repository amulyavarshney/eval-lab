import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const pages = process.env.VITE_PAGES === 'true'

export default defineConfig({
  plugins: [react()],
  base: pages ? '/eval-lab/' : '/',
  build: {
    outDir: pages ? '../../eval-lab' : '../internal/server/dist',
    emptyOutDir: true,
    sourcemap: !pages,
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://127.0.0.1:8080',
    },
  },
})

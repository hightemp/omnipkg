import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Dev proxy: фронт ходит на /api, Vite проксирует в omnipkgd.
// Можно переопределить через VITE_OMNIPKGD_URL.
const target = process.env.VITE_OMNIPKGD_URL ?? 'http://127.0.0.1:9761'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target,
        changeOrigin: true
      }
    }
  },
  build: {
    outDir: '../backend/internal/static/dist',
    emptyOutDir: true
  }
})

/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Ținta proxy-ului se poate suprascrie: API_PROXY_TARGET=http://localhost:9000 npm run dev
const apiTarget = process.env.API_PROXY_TARGET ?? 'http://localhost:8080'

// Build-ul este servit de backend la /admin (ADMIN_DIR); în dev /api → backend :8080.
export default defineConfig({
  base: '/admin/',
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': { target: apiTarget, changeOrigin: true },
      '/uploads': { target: apiTarget, changeOrigin: true },
    },
  },
  build: {
    chunkSizeWarningLimit: 900,
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    css: false,
  },
})

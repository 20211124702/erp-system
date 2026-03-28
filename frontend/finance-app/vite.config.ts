import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import qiankun from 'vite-plugin-qiankun'

export default defineConfig({
  plugins: [
    react(),
    qiankun('finance-app', {
      useDevMode: true
    })
  ],
  server: {
    port: 5174,
    cors: true,
    strictPort: true,
    origin: '//localhost:5174'
  },
  base: '/',
})

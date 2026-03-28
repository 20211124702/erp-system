import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import qiankun from 'vite-plugin-qiankun'

export default defineConfig({
  plugins: [
    react(),
    qiankun('hr-app', {
      useDevMode: true
    })
  ],
  server: {
    port: 5175,
    cors: true,
    strictPort: true,
    origin: '//localhost:5175'
  },
  base: '/',
})

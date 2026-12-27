import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Khi DEV: frontend chạy cổng 5173, backend Go chạy cổng 8081.
// Proxy /api về backend để code chỉ gọi axios.get('/api/notes') — không hardcode domain.
// Khi lên PRODUCTION: Nginx cũng proxy /api y hệt → cùng 1 code chạy cả 2 nơi.
const target = process.env.VITE_API_TARGET || 'http://localhost:8081'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': target,
    },
  },
})

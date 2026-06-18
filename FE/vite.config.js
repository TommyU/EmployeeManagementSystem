import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 后端地址：开发期通过代理转发，避免 Cookie 跨域问题
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
})

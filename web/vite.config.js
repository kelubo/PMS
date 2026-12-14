import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  base: '/pms/',
  plugins: [vue()],
  server: {
    port: 5176,
    proxy: {
      '/pms/api': {
        target: 'http://127.0.0.1:8088',
        changeOrigin: true
      }
    }
  },
  build: {
    outDir: 'dist',
    assetsDir: '',          // 产物扁平化，服务器复制到 /opt/pms/web/
    sourcemap: false
  }
})

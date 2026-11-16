import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { resolve } from 'path'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

const apiProxyTarget = process.env.CAMPUSOS_API_PROXY_TARGET || 'http://localhost:8080'

export default defineConfig({
  // main.ts already imports the full Element Plus stylesheet. Injecting
  // per-component style modules makes lazy routes trigger dep re-optimization
  // and repeated full-page reloads on the first development visit.
  plugins: [vue(), Components({ resolvers: [ElementPlusResolver({ importStyle: false })], dts: false })],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  server: {
    watch: { ignored: ['**/dist/**', '**/.vitepress/dist/**', '**/.cache/**', '**/.campusos/**'] },
    fs: { allow: [resolve(__dirname, '.'), resolve(__dirname, '../sdk/typescript/src')] },
    port: 3000,
    proxy: {
      '/api': {
        target: apiProxyTarget,
        // Keep the browser's Host header. The API uses it only to form the
        // separate plugin-UI origin (same host, port 3003); rewriting it to
        // Docker's internal `api:8080` leaks an unresolvable name to users.
        changeOrigin: false,
      },
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          framework: ['vue', 'vue-router', 'pinia'],
        },
      },
    },
  },
})

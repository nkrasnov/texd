import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  base: '/cms/',
  build: {
    outDir: '../../internal/cmsui/dist',
    emptyOutDir: true,
  },
})

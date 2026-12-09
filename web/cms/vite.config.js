import { defineConfig } from 'vite'

export default defineConfig({
  base: '/cms/',
  build: {
    outDir: '../../internal/cmsui/dist',
    emptyOutDir: true,
  },
})

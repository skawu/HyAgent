import {defineConfig} from 'vite'
import vue from '@vitejs/plugin-vue'

// Wails serves the built assets from the embedded filesystem, so relative asset paths and a known output
// directory are required.
export default defineConfig({
  plugins: [vue()],
  base: './',
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    target: 'esnext',
    chunkSizeWarningLimit: 1500,
  },
})

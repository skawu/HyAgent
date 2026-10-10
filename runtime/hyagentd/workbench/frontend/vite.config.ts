import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  base: './',
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    target: 'es2022',
    cssCodeSplit: true,
    // Do not eagerly bundle every Element Plus primitive into one shared chunk.
    // Only explicitly imported controls and their CSS enter the frontend.
  },
})

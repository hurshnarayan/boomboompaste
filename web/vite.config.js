import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const webRoot = fileURLToPath(new URL('.', import.meta.url))

export default defineConfig({
  plugins: [react()],
  build: {
    rollupOptions: {
      input: {
        main: resolve(webRoot, 'index.html'),
        pricing: resolve(webRoot, 'pricing/index.html'),
        terms: resolve(webRoot, 'terms/index.html'),
        privacy: resolve(webRoot, 'privacy/index.html'),
        refunds: resolve(webRoot, 'refunds/index.html'),
        contact: resolve(webRoot, 'contact/index.html'),
      },
    },
  },
})

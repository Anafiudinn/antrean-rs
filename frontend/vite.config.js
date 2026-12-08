import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  server: {
    host: true,
    port: 3000 // Port frontend Vue (akses via Wi-Fi/LAN)
  },
  preview: {
    host: true,
    port: 4173
  },
  build: {
    chunkSizeWarningLimit: 600,
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            {
              name: 'vendor-vue',
              test: /[\\/]node_modules[\\/](vue|@vue|pinia)[\\/]/,
              priority: 20,
            },
            {
              name: 'vendor-http',
              test: /[\\/]node_modules[\\/]axios[\\/]/,
              priority: 15,
            },
            {
              name: 'vendor-charts',
              test: /[\\/]node_modules[\\/](apexcharts|vue3-apexcharts)[\\/]/,
              priority: 10,
            },
          ],
        },
      },
    },
  },
})
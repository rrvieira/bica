import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // Run bica on :7883 alongside `npm run dev`.
    proxy: { '/api': 'http://localhost:7883' },
  },
})

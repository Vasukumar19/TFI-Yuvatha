import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    port: 5173,
    proxy: {
      '/healthz': { target: 'http://localhost:8080', changeOrigin: false },
      '/readyz': { target: 'http://localhost:8080', changeOrigin: false },
      '/api': { target: 'http://localhost:8080', changeOrigin: false },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
        changeOrigin: false,
      },
    },
  },
});
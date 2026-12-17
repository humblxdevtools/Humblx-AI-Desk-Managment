import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// The browser bundle is served same-origin by the Go service (see docs/STACK.md).
// `npm run dev` proxies API and health calls to the local Go process.
export default defineConfig({
  plugins: [react()],
  build: {
    outDir: 'dist',
    emptyOutDir: true
  },
  server: {
    port: 15173,
    proxy: {
      '/api': 'http://127.0.0.1:18080',
      '/healthz': 'http://127.0.0.1:18080'
    }
  }
});

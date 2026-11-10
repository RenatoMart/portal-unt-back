import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// El panel se sirve desde /panel/ (Go lo embebe). En desarrollo, /api y /media van al back.
export default defineConfig({
  base: '/panel/',
  plugins: [react()],
  server: {
    port: 5174,
    proxy: { '/api': { target: 'http://localhost:8080', ws: true }, '/media': 'http://localhost:8080' },
  },
  build: { outDir: 'dist', emptyOutDir: true },
});

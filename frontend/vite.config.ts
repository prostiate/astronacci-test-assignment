import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

// The API base URL is proxied in dev so the browser can call /api/* without
// CORS friction. In production nginx forwards /api to the backend service.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '');
  const apiTarget = env.VITE_API_PROXY_TARGET ?? 'http://localhost:8080';

  return {
    plugins: [react()],
    server: {
      port: 5173,
      proxy: {
        '/api': {
          target: apiTarget,
          changeOrigin: true,
        },
      },
    },
  };
});

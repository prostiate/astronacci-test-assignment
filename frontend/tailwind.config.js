/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  // Disable preflight: MUI's CssBaseline owns the global reset, so we avoid
  // two competing resets fighting over element defaults.
  corePlugins: { preflight: false },
  theme: {
    extend: {
      colors: {
        aviation: {
          navy: '#0f2a43',
          navyDark: '#0a1e30',
          sky: '#2f6f9f',
          gold: '#d4a24e',
          goldDark: '#b3822f',
          paper: '#f6efdf',
          paperEdge: '#e6dcc4',
        },
      },
      fontFamily: {
        mono: ['"Roboto Mono"', 'monospace'],
      },
      boxShadow: {
        // Raised, tactile surfaces for the skeuomorphic look.
        emboss: 'inset 0 1px 0 rgba(255,255,255,0.5), 0 2px 6px rgba(0,0,0,0.18)',
        pass: '0 12px 30px rgba(10,30,48,0.28), 0 2px 6px rgba(10,30,48,0.2)',
        seat: 'inset 0 2px 4px rgba(0,0,0,0.25), 0 1px 0 rgba(255,255,255,0.4)',
      },
    },
  },
  plugins: [],
};

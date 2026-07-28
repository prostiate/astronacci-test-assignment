import { createTheme } from '@mui/material/styles';

// Vintage-aviation palette: deep navy cabin, warm gold accents, and cream
// "boarding pass" paper. Skeuomorphic surfaces are built with layered shadows.
const NAVY = '#0f2a43';
const GOLD = '#d4a24e';

export const theme = createTheme({
  palette: {
    mode: 'light',
    primary: { main: NAVY, dark: '#0a1e30', contrastText: '#f6efdf' },
    secondary: { main: GOLD, dark: '#b3822f', contrastText: '#0f2a43' },
    background: { default: '#e9eef2', paper: '#f6efdf' },
    text: { primary: '#152b3f', secondary: '#4a5b6b' },
  },
  typography: {
    fontFamily: '"Inter", "Roboto", "Helvetica", "Arial", sans-serif',
    button: { textTransform: 'none', fontWeight: 700, letterSpacing: 0.2 },
  },
  shape: { borderRadius: 10 },
  components: {
    MuiButton: {
      styleOverrides: {
        // Tactile, raised button with an inset highlight and drop shadow.
        containedSecondary: {
          backgroundImage: 'linear-gradient(180deg, #e2b463 0%, #d4a24e 55%, #c1913f 100%)',
          boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.55), 0 4px 10px rgba(15,42,67,0.3)',
          '&:hover': {
            backgroundImage: 'linear-gradient(180deg, #e7bc70 0%, #d9a854 55%, #c69745 100%)',
          },
          '&:active': {
            boxShadow: 'inset 0 2px 5px rgba(0,0,0,0.3)',
          },
        },
      },
    },
    MuiTextField: { defaultProps: { fullWidth: true, variant: 'outlined' } },
  },
});

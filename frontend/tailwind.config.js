/** Tailwind configuration for the rebuilt staff workspace.
 *
 * The token values are the measured ones from docs/DESIGN-TOKENS.md, expressed in the shadcn convention
 * (HSL channel triplets in CSS variables) so the app can use the New York neutral primitives directly.
 */
/** @type {import('tailwindcss').Config} */
export default {
  darkMode: ['class'],
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    extend: {
      colors: {
        border: 'hsl(var(--border))',
        input: 'hsl(var(--input))',
        ring: 'hsl(var(--ring))',
        background: 'hsl(var(--background))',
        foreground: 'hsl(var(--foreground))',
        primary: {
          DEFAULT: 'hsl(var(--primary))',
          foreground: 'hsl(var(--primary-foreground))'
        },
        secondary: {
          DEFAULT: 'hsl(var(--secondary))',
          foreground: 'hsl(var(--secondary-foreground))'
        },
        destructive: {
          DEFAULT: 'hsl(var(--destructive))',
          foreground: 'hsl(var(--destructive-foreground))'
        },
        muted: {
          DEFAULT: 'hsl(var(--muted))',
          foreground: 'hsl(var(--muted-foreground))'
        },
        accent: {
          DEFAULT: 'hsl(var(--accent))',
          foreground: 'hsl(var(--accent-foreground))'
        },
        popover: {
          DEFAULT: 'hsl(var(--popover))',
          foreground: 'hsl(var(--popover-foreground))'
        },
        card: {
          DEFAULT: 'hsl(var(--card))',
          foreground: 'hsl(var(--card-foreground))'
        },
        // ElevenLabs palette: off-white surfaces (#fdfcfc), black ink, warm stone neutrals, blue accent.
        caller: {
          canvas: '#fdfcfc',
          chrome: '#ffffff',
          strip: '#f5f3f1',
          surface: '#ebe8e4',
          band: '#1c1917',
          topbar: '#fdfcfc',
          border: '#e7e4e0',
          heading: '#1c1917',
          secondary: '#777169',
          avatar: '#ebe8e4',
          accent: '#087f68',
          accentHover: '#066b58',
          callerBubble: '#1c1917',
          assistantBubble: '#ffffff',
          text: '#1c1917',
          timestamp: '#777169',
          focus: '#2b7fff',
          dot: '#e7e4e0'
        },
        call: {
          from: '#1c1917',
          to: '#0c0a09',
          text: '#fafaf9',
          muted: '#a8a29e',
          wave: '#2b7fff',
          ring: '#292524',
          'ring-fill': '#1c1917',
          panel: '#292524',
          end: '#ef4444',
          endHover: '#dc2626'
        }
      },
      borderRadius: {
        lg: 'var(--radius)',
        md: 'calc(var(--radius) - 4px)',
        sm: 'calc(var(--radius) - 6px)'
      },
      fontFamily: {
        sans: ['"Geist Variable"', 'Geist', 'Inter', 'ui-sans-serif', 'system-ui', 'Segoe UI', 'sans-serif'],
        mono: ['"Geist Mono Variable"', 'ui-monospace', 'SFMono-Regular', 'Consolas', 'monospace']
      },
      fontSize: {
        // Vercel/Geist-like compact scale: tight tracking, crisp 14px body, 12px captions.
        body: ['14px', { lineHeight: '1.5', letterSpacing: '-0.006em' }],
        h1: ['28px', { lineHeight: '1.15', letterSpacing: '-0.03em' }],
        h2: ['18px', { lineHeight: '1.25', letterSpacing: '-0.018em' }],
        h3: ['14px', { lineHeight: '1.4', letterSpacing: '-0.01em' }],
        caption: ['12px', { lineHeight: '1.4', letterSpacing: '-0.002em' }],
        table: ['13px', { lineHeight: '1.45' }]
      },
      boxShadow: {
        xs: '0 1px 2px 0 rgba(28, 25, 23, 0.05)',
        sm: '0 0 0 1px rgba(28, 25, 23, 0.04), 0 1px 2px rgba(28, 25, 23, 0.04)',
        md: '0 0 0 1px rgba(28, 25, 23, 0.05), 0 6px 16px rgba(28, 25, 23, 0.08), 0 2px 4px rgba(28, 25, 23, 0.04)',
        popover: '0 0 0 1px rgba(28, 25, 23, 0.06), 0 12px 32px rgba(28, 25, 23, 0.12)'
      },
      maxWidth: {
        workspace: '1600px',
        demo: '1240px',
        chat: '920px',
        login: '420px'
      },
      keyframes: {
        'dot-pulse': {
          '0%, 80%, 100%': { opacity: '0.25' },
          '40%': { opacity: '1' }
        }
      },
      animation: {
        'dot-pulse': 'dot-pulse 1.2s infinite'
      }
    }
  },
  plugins: []
};

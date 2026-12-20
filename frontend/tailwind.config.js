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
        // Caller chat palette measured from the reference caller surface.
        caller: {
          canvas: '#efeae2',
          chrome: '#f0f2f5',
          strip: '#e8f3ed',
          surface: '#e3e9e5',
          band: '#168c72',
          topbar: '#edede7',
          border: '#dfe6e2',
          heading: '#17332c',
          secondary: '#5d716b',
          avatar: '#d3eee3',
          accent: '#087f68',
          accentHover: '#066b58',
          callerBubble: '#d9fdd3',
          assistantBubble: '#ffffff',
          text: '#22332d',
          timestamp: '#7d8c86',
          focus: '#64ad93',
          dot: '#d6d0c6'
        },
        call: {
          from: '#173f37',
          to: '#0d2a26',
          text: '#f4fff9',
          muted: '#9fc4b8',
          wave: '#3ddc97',
          ring: '#2f5b51',
          'ring-fill': '#1c443c',
          panel: '#1b423a',
          end: '#ef5350',
          endHover: '#d94543'
        }
      },
      borderRadius: {
        lg: 'var(--radius)',
        md: 'calc(var(--radius) - 4px)',
        sm: 'calc(var(--radius) - 6px)'
      },
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'SFMono-Regular', 'Consolas', 'monospace']
      },
      fontSize: {
        // Staff typography scale from the design system.
        body: ['14px', { lineHeight: '1.55' }],
        h1: ['30px', { lineHeight: '1.2', letterSpacing: '-1.1px' }],
        h2: ['19px', { lineHeight: '1.3' }],
        h3: ['15px', { lineHeight: '1.4' }],
        caption: ['12px', { lineHeight: '1.45' }],
        table: ['13px', { lineHeight: '1.45' }]
      },
      boxShadow: {
        sm: '0 2px 8px #1717130a, 0 1px 2px #17171308',
        md: '0 6px 20px #17171312, 0 2px 5px #17171308'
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

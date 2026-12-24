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
        // WhatsApp palette for the caller chat, recorder and voice call surfaces. Staff pages keep the
        // ElevenLabs palette above; these tokens restore WhatsApp colours only on the caller side.
        wa: {
          header: '#008069',
          headerDark: '#075e54',
          teal: '#128c7e',
          accent: '#00a884',
          accentHover: '#02907a',
          green: '#25d366',
          chat: '#efeae2',
          chatPattern: '#ddd5ca',
          bar: '#f0f2f5',
          bubbleIn: '#ffffff',
          bubbleOut: '#d9fdd3',
          text: '#111b21',
          muted: '#667781',
          divider: '#e9edef',
          tick: '#53bdeb',
          callFrom: '#075e54',
          callMid: '#0b3d36',
          callTo: '#0b141a',
          callBubbleIn: '#202c33',
          callBubbleOut: '#005c4b',
          callText: '#e9edef',
          callMuted: '#a6b4bc',
          end: '#e53935',
          endHover: '#c62828'
        },
        // Caller chat surface tokens: WhatsApp colours (header teal, wallpaper beige, green outgoing
        // bubble) with the shadcn geometry used across the product.
        caller: {
          canvas: '#efeae2',
          chrome: '#f0f2f5',
          strip: '#ffffff',
          surface: '#e6ebe8',
          band: '#008069',
          topbar: '#f0f2f5',
          border: '#e2ddd5',
          heading: '#111b21',
          secondary: '#667781',
          avatar: '#d9f3ec',
          accent: '#008069',
          accentHover: '#006b59',
          callerBubble: '#d9fdd3',
          assistantBubble: '#ffffff',
          text: '#111b21',
          timestamp: '#667781',
          focus: '#00a884',
          dot: '#ddd5ca'
        },
        call: {
          from: '#075e54',
          to: '#0b141a',
          text: '#e9edef',
          muted: '#a6b4bc',
          wave: '#25d366',
          ring: 'rgba(255, 255, 255, 0.16)',
          'ring-fill': 'rgba(255, 255, 255, 0.10)',
          panel: '#111b21',
          end: '#e53935',
          endHover: '#c62828'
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
        },
        'wa-pulse': {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0.3' }
        }
      },
      animation: {
        'dot-pulse': 'dot-pulse 1.2s infinite',
        'wa-pulse': 'wa-pulse 1.1s ease-in-out infinite'
      }
    }
  },
  plugins: []
};

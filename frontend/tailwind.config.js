// 共享同一组纸色与墨色，旧页面的 gray 和 accent 工具类也能沿用品牌色板。
const neutral = {
  50: '#f8f8f4',
  100: '#eef0eb',
  200: '#dfe4dd',
  300: '#c3ccc5',
  400: '#84938c',
  500: '#596c65',
  600: '#455953',
  700: '#334b46',
  800: '#243d37',
  900: '#142c2a',
  950: '#0e1e1c'
}

/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        gray: neutral,
        accent: neutral,
        primary: {
          50: '#eef8f5',
          100: '#d7eee7',
          200: '#b4ded3',
          300: '#93d1c2',
          400: '#6bc4b3',
          500: '#11796c',
          600: '#08675d',
          700: '#07564e',
          800: '#0b4943',
          900: '#103d38',
          950: '#0d2926'
        },
        // 深色模式背景
        dark: {
          50: '#f7f9f7',
          100: '#e7ede9',
          200: '#dce4de',
          300: '#c6d0ca',
          400: '#a8b8b0',
          500: '#778981',
          600: '#495952',
          700: '#32403b',
          800: '#1d2926',
          900: '#151e1c',
          950: '#0e1513'
        }
      },
      fontFamily: {
        sans: [
          'system-ui',
          '-apple-system',
          'BlinkMacSystemFont',
          'Segoe UI',
          'Roboto',
          'Helvetica Neue',
          'Arial',
          'PingFang SC',
          'Hiragino Sans GB',
          'Microsoft YaHei',
          'sans-serif'
        ],
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Monaco', 'Consolas', 'monospace']
      },
      boxShadow: {
        glass: '0 6px 20px rgb(14 30 28 / 0.08)',
        'glass-sm': '0 2px 8px rgb(14 30 28 / 0.06)',
        card: '0 1px 2px rgb(14 30 28 / 0.04)',
        'card-hover': '0 3px 8px rgb(14 30 28 / 0.06)'
      },
      backgroundImage: {
        'gradient-radial': 'radial-gradient(var(--tw-gradient-stops))'
      },
      animation: {
        'fade-in': 'fadeIn 0.3s ease-out',
        'slide-up': 'slideUp 0.3s ease-out',
        'slide-down': 'slideDown 0.3s ease-out',
        'slide-in-right': 'slideInRight 0.3s ease-out',
        'scale-in': 'scaleIn 0.2s ease-out',
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        shimmer: 'shimmer 2s linear infinite',
        glow: 'glow 2s ease-in-out infinite alternate'
      },
      keyframes: {
        fadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' }
        },
        slideUp: {
          '0%': { opacity: '0', transform: 'translateY(10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideDown: {
          '0%': { opacity: '0', transform: 'translateY(-10px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' }
        },
        slideInRight: {
          '0%': { opacity: '0', transform: 'translateX(20px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' }
        },
        scaleIn: {
          '0%': { opacity: '0', transform: 'scale(0.95)' },
          '100%': { opacity: '1', transform: 'scale(1)' }
        },
        shimmer: {
          '0%': { backgroundPosition: '-200% 0' },
          '100%': { backgroundPosition: '200% 0' }
        },
        glow: {
          '0%': { boxShadow: '0 0 20px rgba(20, 184, 166, 0.25)' },
          '100%': { boxShadow: '0 0 30px rgba(20, 184, 166, 0.4)' }
        }
      },
      backdropBlur: {
        xs: '2px'
      },
      borderRadius: {
        lg: '0.5rem',
        xl: '0.5rem',
        '2xl': '0.5rem',
        '3xl': '0.5rem',
        '4xl': '0.5rem'
      }
    }
  },
  plugins: []
}

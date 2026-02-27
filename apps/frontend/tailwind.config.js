module.exports = {
  content: ['./src/**/*.{tsx,ts}', './index.html'],
  theme: {
    extend: {
      colors: {
        // Cyber theme colors
        'cyber-dark': '#0a0e1a',
        'cyber-bg': '#0f1419',
        'cyber-card': '#151b26',
        
        // Accent colors
        'accent-cyan': '#00ffff',
        'accent-purple': '#9d4edd',
        'accent-blue': '#0096ff',
        'accent-pink': '#ff006e',
        
        // Severity colors
        'severity-critical': '#ff0000',
        'severity-high': '#ff6b00',
        'severity-medium': '#ffb800',
        'severity-low': '#00ff88',
        
        // Border colors
        'border-cyber': '#1e293b',
        
        // Hover states
        'hover-cyan': 'rgba(0, 255, 255, 0.1)',
      },
      backgroundImage: {
        'gradient-cyan': 'linear-gradient(135deg, #00ffff 0%, #00b8d4 100%)',
        'gradient-purple': 'linear-gradient(135deg, #9d4edd 0%, #7209b7 100%)',
        'gradient-danger': 'linear-gradient(135deg, #ff0000 0%, #cc0000 100%)',
      },
      animation: {
        'slide-in-right': 'slideInRight 0.2s ease-out',
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
      },
      keyframes: {
        slideInRight: {
          '0%': { opacity: '0', transform: 'translateX(-10px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' },
        },
      },
    },
  },
  plugins: [],
};
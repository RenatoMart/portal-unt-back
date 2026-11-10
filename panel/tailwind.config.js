/** @type {import('tailwindcss').Config} */
// Paleta institucional UNT: la misma de tailwind.config.js del sitio (informatica-web).
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        primary: '#12377B',       // Azul institucional
        gold: '#E6AD09',          // Dorado institucional (acento)
        'gold-deep': '#C49308',   // Dorado oscuro
        'gold-bright': '#FDF107', // Amarillo vivo
        ink: '#1E1A17',           // Texto base
        graphite: '#373435',      // Gris oscuro institucional
        success: '#0C8F3D',       // Éxito
        danger: '#D82610',        // Error / alerta
      },
      ringColor: { DEFAULT: '#E6AD09' }, // anillo de enfoque = dorado institucional
      fontFamily: {
        sans: ['Arial', 'Helvetica', 'sans-serif'],
        display: ['"Roboto Slab"', 'Georgia', 'serif'],
      },
    },
  },
  plugins: [],
};

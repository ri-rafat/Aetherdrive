/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        canvas: "var(--bg-canvas)",
        surface: "var(--bg-surface)",
        glass: "var(--bg-glass)",
        elevated: "var(--bg-elevated)",
        input: "var(--bg-input)",
        subtle: "var(--border-subtle)",
        primary: "var(--text-primary)",
        secondary: "var(--text-secondary)",
        tertiary: "var(--text-tertiary)",
        // Outer shell tokens — always dark with always-light text.
        shell: "var(--shell-bg)",
        "shell-text": "var(--shell-text)",
        "shell-muted": "var(--shell-text-muted)",
        "shell-hover": "var(--shell-hover)",
        "shell-active": "var(--shell-active-bg)",
        "shell-active-text": "var(--shell-active-text)",
        // Accent colors carry RGB channel triplets so Tailwind can apply
        // opacity modifiers (bg-accent/15, text-danger, …) in both themes.
        accent: "rgb(var(--accent-primary-rgb) / <alpha-value>)",
        sky: "rgb(var(--accent-sky-rgb) / <alpha-value>)",
        success: "rgb(var(--accent-success-rgb) / <alpha-value>)",
        warning: "rgb(var(--accent-warning-rgb) / <alpha-value>)",
        danger: "rgb(var(--accent-danger-rgb) / <alpha-value>)",
        tint: {
          sky: "rgb(var(--tint-sky) / <alpha-value>)",
          violet: "rgb(var(--tint-violet) / <alpha-value>)",
          amber: "rgb(var(--tint-amber) / <alpha-value>)",
          rose: "rgb(var(--tint-rose) / <alpha-value>)",
          orange: "rgb(var(--tint-orange) / <alpha-value>)",
          emerald: "rgb(var(--tint-emerald) / <alpha-value>)",
        },
      },
      fontFamily: {
        sans: ["Plus Jakarta Sans", "-apple-system", "BlinkMacSystemFont", "Segoe UI", "sans-serif"],
      },
      borderRadius: {
        panel: "12px",
      },
      boxShadow: {
        card: "var(--shadow-card)",
        pop: "var(--shadow-pop)",
      },
      width: {
        sidebar: "252px",
        "sidebar-collapsed": "68px",
      },
    },
  },
  plugins: [],
};

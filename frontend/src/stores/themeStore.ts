import { writable } from "svelte/store";

export type Theme = "light" | "dark";

// Check if we're in the browser environment
const isBrowser = typeof window !== "undefined";

// Get the initial theme from localStorage or default to "light"
function getInitialTheme(): Theme {
  if (!isBrowser) return "light";

  const stored = localStorage.getItem("theme");
  if (stored === "light" || stored === "dark") {
    return stored;
  }

  // Check system preference
  if (window.matchMedia("(prefers-color-scheme: dark)").matches) {
    return "dark";
  }

  return "light";
}

// Create the theme store
function createThemeStore() {
  const { subscribe, set, update } = writable<Theme>(getInitialTheme());
  return {
    subscribe,
    set: (value: Theme) => {
      if (isBrowser) {
        localStorage.setItem("theme", value);
        document.documentElement.setAttribute("data-theme", value);
      }
      set(value);
    },
    update: (fn: (current: Theme) => Theme) => {
      update((current) => {
        const newTheme = fn(current);
        if (isBrowser) {
          localStorage.setItem("theme", newTheme);
          document.documentElement.setAttribute("data-theme", newTheme);
        }
        return newTheme;
      });
    },
    toggle: () => {
      update((current) => {
        const newTheme = current === "light" ? "dark" : "light";
        if (isBrowser) {
          localStorage.setItem("theme", newTheme);
          document.documentElement.setAttribute("data-theme", newTheme);
        }
        return newTheme;
      });
    },
    setLight: () => {
      const newTheme = "light";
      if (isBrowser) {
        localStorage.setItem("theme", newTheme);
        document.documentElement.setAttribute("data-theme", newTheme);
      }
      set(newTheme);
    },
    setDark: () => {
      const newTheme = "dark";
      if (isBrowser) {
        localStorage.setItem("theme", newTheme);
        document.documentElement.setAttribute("data-theme", newTheme);
      }
      set(newTheme);
    },
  };
}

export const theme = createThemeStore();

// Initialize theme on app load
if (isBrowser) {
  theme.subscribe((value) => {
    document.documentElement.setAttribute("data-theme", value);
  });
}

import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import path from "path";

export default defineConfig({
  plugins: [svelte()],

  root: ".",
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },

  resolve: {
    alias: {
      // Pastikan path resolusi alias benar-benar tepat dan sesuai dengan struktur folder
      "@": path.resolve(__dirname, "./src"),
      "@views": path.resolve(__dirname, "./src/views"),
      "@components": path.resolve(__dirname, "./src/components"),
      "@routes": path.resolve(__dirname, "./src/routes"),
    },
  },

  server: {
    port: 80,
    host: "localhost",
  },
});

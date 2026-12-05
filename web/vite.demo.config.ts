import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  base: "/app-demo/",
  publicDir: false,
  define: { "import.meta.env.VITE_DEMO_MODE": JSON.stringify("true") },
  build: {
    outDir: "../site/public/app-demo",
    emptyOutDir: true,
    rollupOptions: { input: "demo.html" },
  },
});

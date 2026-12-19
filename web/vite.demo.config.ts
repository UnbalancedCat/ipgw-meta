import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";
import webConfig from "./vite.config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  base: "/app-demo/",
  publicDir: false,
  build: {
    outDir: "../site/public/app-demo",
    emptyOutDir: true,
    rollupOptions: {
      input: "demo.html",
      output: webConfig.build?.rollupOptions?.output,
    },
  },
});

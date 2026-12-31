import { defineConfig } from "vite"

// The page is built into the server's program (backend/web, docs/web-app.md). The names have no hash: git then sees one file change, and the server
// tells the browser by an ETag. What the server's Content-Security-Policy wouldn't let through (scripts and styles within the page) isn't made.
export default defineConfig({
  base: "/",
  build: {
    outDir: "../backend/web", emptyOutDir: true, target: "es2023", assetsInlineLimit: 0, modulePreload: { polyfill: false }, reportCompressedSize: false,
    rollupOptions: { output: { entryFileNames: "app.js", chunkFileNames: "[name].js", assetFileNames: "[name][extname]" } },
  },
})

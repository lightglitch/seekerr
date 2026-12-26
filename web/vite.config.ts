import solid from "@solidjs/vite-plugin"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vite"

export default defineConfig({
  resolve: { tsconfigPaths: true },
  plugins: [solid(), tailwindcss()],
  // The Go program embeds it, see internal/web/page.go.
  build: {
    outDir: "../internal/web/dist",
    emptyOutDir: true,
    license: { fileName: "licenses.md" }
  },
  // "npm run dev" uses the API of a seekerr that is running.
  server: { proxy: { "/api": "http://127.0.0.1:8484" } }
})

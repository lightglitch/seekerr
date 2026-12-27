import solid from "@solidjs/vite-plugin"
import tailwindcss from "@tailwindcss/vite"
import { defineConfig } from "vite"

import { docs } from "./docs.ts"

export default defineConfig({
  resolve: { tsconfigPaths: true },
  plugins: [solid(), tailwindcss(), docs()],
  // The Go program embeds it, see internal/web/page.go.
  build: {
    outDir: "../internal/web/dist",
    emptyOutDir: true,
    license: { fileName: "licenses.md" }
  },
  // "npm run dev" uses the API of a seekerr that is running.
  server: { fs: { allow: [".."] }, proxy: { "/api": "http://127.0.0.1:8484" } }
})

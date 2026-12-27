import { defineConfig } from "@playwright/test"

const address = "127.0.0.1:18487"

// The tests share one seekerr with fake services, see TestDemo in internal/cli.
export default defineConfig({
  testDir: "tests",
  workers: 1,
  timeout: 60_000,
  use: { baseURL: `http://${address}`, channel: "chrome", locale: "en-US" },
  webServer: {
    command: "go test -count=1 -tags web -run TestDemo -timeout 0 ./internal/cli",
    cwd: "..",
    env: { SEEKERR_DEMO: address },
    url: `http://${address}/api/status`,
    timeout: 180_000
  }
})

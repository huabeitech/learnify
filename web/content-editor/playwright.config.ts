import { defineConfig } from "@playwright/test";

const origin = "http://127.0.0.1:4178";

export default defineConfig({
  testDir: "./tests",
  use: { baseURL: origin, viewport: { width: 1200, height: 860 } },
  webServer: {
    command: "pnpm dev --host 127.0.0.1 --port 4178 --strictPort",
    url: origin,
  },
});

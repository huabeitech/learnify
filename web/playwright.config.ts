import { defineConfig } from "@playwright/test"
import { tmpdir } from "node:os"
import { join } from "node:path"

export default defineConfig({
  testDir: "./e2e",
  outputDir: join(tmpdir(), "learnify-tests", String(process.pid)),
  timeout: 90000,
  expect: { timeout: 12000 },
  use: {
    baseURL: process.env.LEARNIFY_WEB_URL ?? "http://localhost:3000",
    serviceWorkers: "block",
    actionTimeout: 15000,
  },
})

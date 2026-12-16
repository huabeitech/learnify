import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"

export default defineConfig({
  plugins: [react()],
  // Preserve Ajv’s draft-2020 registration calls in the production demo.
  build: { rollupOptions: { treeshake: { annotations: false } } },
})

import { cp, mkdir } from "node:fs/promises"
import { createRequire } from "node:module"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

const require = createRequire(import.meta.url)
const packageFile = require.resolve("pdfjs-dist/package.json")
const source = dirname(packageFile)
const { version } = require(packageFile)
const destination = fileURLToPath(
  new URL(`../public/pdfjs/${version}/`, import.meta.url)
)

await mkdir(destination, { recursive: true })
await Promise.all(
  ["cmaps", "iccs", "standard_fonts", "wasm", "LICENSE"].map((name) =>
    cp(join(source, name), join(destination, name), { recursive: true })
  )
)

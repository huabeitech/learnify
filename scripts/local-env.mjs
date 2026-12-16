import { existsSync, readFileSync } from "node:fs"
import { resolve } from "node:path"
import { parseEnv } from "node:util"

export const hasAgent = existsSync("agent/go.mod")

// Match the Go processes' working directories and .env precedence. Keep each
// service's secrets out of process.env and the other child processes.
export function localEnv(service) {
  const paths = process.env.ENV_FILE
    ? [process.env.ENV_FILE]
    : service === "server"
      ? ["config/.env", ".env"]
      : ["config/.env"]
  const values = {}
  let hasFile = false
  for (const path of paths) {
    const file = resolve(service, path)
    if (!existsSync(file)) continue
    try {
      Object.assign(values, parseEnv(readFileSync(file, "utf8")))
    } catch {
      throw new Error(
        `无法读取 ${service} 的本地环境配置，请检查文件权限和格式`
      )
    }
    hasFile = true
  }
  return { env: { ...values, ...process.env }, hasFile }
}

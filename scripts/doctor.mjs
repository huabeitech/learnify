import { accessSync, constants, existsSync } from "node:fs"
import { delimiter, join } from "node:path"
import { hasAgent, localEnv } from "./local-env.mjs"

function check(ok, label, hint) {
  if (!ok) process.exitCode = 1
  console.log(ok ? `  ✓ ${label}` : `  ✗ ${label}  ${hint}`)
}

function tool(name) {
  const found = (process.env.PATH ?? "").split(delimiter).some((dir) => {
    try {
      accessSync(join(dir, name), constants.X_OK)
      return true
    } catch {
      return false
    }
  })
  check(found, name, "请安装并加入 PATH")
}

function config(service) {
  const { env, hasFile } = localEnv(service)
  console.log(
    hasFile
      ? `  ✓ ${service} 本地配置文件`
      : `  - 未找到 ${service}/config/.env，仅检查环境变量`
  )
  return env
}

console.log("开发工具")
const [major, minor] = process.versions.node.split(".").map(Number)
check(
  major > 22 || (major === 22 && minor >= 13),
  `Node.js ${process.version}`,
  "需要 22.13 或更高版本"
)
for (const name of ["go", "pnpm", "golines", "golangci-lint"]) tool(name)
check(
  ["next", "tsc", "prettier", "eslint"].every((name) =>
    existsSync(`web/node_modules/.bin/${name}`)
  ),
  "Web 依赖",
  "请运行 task setup"
)

console.log("\nServer")
const server = config("server")
check(server.DB_DSN?.trim(), "PostgreSQL 连接配置", "请设置 DB_DSN")
const port = Number(server.SERVER_PORT ?? 8080)
check(
  Number.isInteger(port) && port > 0 && port <= 65535,
  "Server 端口",
  "请检查 SERVER_PORT"
)

console.log("\nAgent")
if (hasAgent) {
  check(existsSync("agent/go.work"), "本地 Agent 工作区", "缺少 agent/go.work")
  const agent = config("agent")
  check(
    server.AGENT_TOKEN?.trim() && server.AGENT_TOKEN === agent.AGENT_TOKEN,
    "Server 与 Agent 认证配置一致",
    "请在两端设置相同的非空 AGENT_TOKEN"
  )
  if (agent.AI_ENDPOINT || agent.AI_MODEL || agent.AI_API_KEY) {
    check(
      agent.AI_ENDPOINT?.trim() && agent.AI_MODEL?.trim(),
      "模型配置",
      "请同时设置 AI_ENDPOINT 和 AI_MODEL"
    )
  } else {
    console.log("  - 未配置模型，仅启用文档转换")
  }
  for (const name of ["pdfinfo", "pdftoppm", "soffice"]) tool(name)
  if (process.platform === "linux") {
    for (const name of ["bwrap", "prlimit", "fc-list"]) tool(name)
  }
} else {
  console.log("  - 未检出 Agent 源码，跳过相关检查")
}

console.log("\n仅检查本地环境和配置，不连接数据库、Server 或模型服务。")

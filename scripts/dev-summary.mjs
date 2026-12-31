import { stripVTControlCharacters, styleText } from "node:util"

// Next.js 在默认端口占用时会自动换端口，使用本次进程实际公布的地址。
export function webOrigin(line) {
  const match = stripVTControlCharacters(line).match(
    /^\s*-?\s*Local:\s+(https?:\/\/\S+)/
  )
  return match && new URL(match[1]).origin
}

export function devSummary({
  env,
  web,
  server,
  proxy,
  database,
  agent,
  elapsed,
}) {
  const title = (text) => styleText("bold", text)
  const link = (url) => styleText("cyan", url)
  const muted = (text) => styleText("gray", text)
  const section = (label) =>
    "\n  " + title(label) + "\n  " + muted("─".repeat(54))
  const warning = agent === "Stopped"
  const heading = warning
    ? styleText("yellow", "⚠ Learnify 开发环境已就绪，部分服务不可用")
    : styleText("green", "✓ Learnify 开发环境已就绪")
  const db =
    database === "healthy"
      ? styleText("green", "Healthy")
      : styleText("yellow", "Not configured")
  // 仅展示源地址，排除代理配置中可能携带的凭据、路径和查询参数。
  const upstream = new URL(proxy).origin
  return [
    "",
    `  ${heading}  ${muted((elapsed / 1000).toFixed(2) + "s")}`,
    section("运行环境"),
    `  Environment     ${env}`,
    `  Web             ${link(web)}`,
    `  Server          ${link(server)}`,
    ...(upstream === server ? [] : [`  Web Proxy       ${link(upstream)}`]),
    `  Database        PostgreSQL · ${db}`,
    `  Agent           ${styleText(agent === "Running" ? "green" : "yellow", agent)}`,
    section("快捷访问"),
    `  学员端          ${link(web + "/learn")}`,
    `  管理端          ${link(web + "/dashboard")}`,
    `  平台运营        ${link(web + "/admin")}`,
    `  组织登录        ${link(web + "/login")}`,
    `  平台登录        ${link(web + "/admin/login")}`,
    "",
    "  " + muted("按 Ctrl+C 停止所有服务"),
    "",
  ].join("\n")
}

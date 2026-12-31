import assert from "node:assert/strict"
import test from "node:test"
import { stripVTControlCharacters } from "node:util"
import { devSummary, webOrigin } from "./dev-summary.mjs"

const server = "http://127.0.0.1:18080"
const web = "http://localhost:3001"
function summary(overrides) {
  return stripVTControlCharacters(
    devSummary({
      env: "development",
      web,
      server,
      proxy: server,
      database: "healthy",
      agent: "Running",
      elapsed: 2345,
      ...overrides,
    })
  )
}

test("快捷入口跟随 Next.js 实际端口，忽略局域网地址", () => {
  assert.equal(webOrigin("- Network: http://192.168.1.1:3001"), null)
  assert.equal(webOrigin(`- Local:   \x1b[36m${web}\x1b[39m`), web)
  const output = summary()
  for (const route of ["learn", "dashboard", "admin", "login", "admin/login"]) {
    assert.ok(output.includes(`${web}/${route}\n`))
  }
  assert.ok(output.includes(server + "/api/v1/system/health"))
  assert.doesNotMatch(output, /Web Proxy|部分服务不可用/)
})

test("代理目标不同只展示源地址，隐藏凭据和参数", () => {
  const output = summary({
    proxy: "https://user:secret@example.org/path?key=abc",
  })
  assert.match(output, /Web Proxy\s+https:\/\/example.org\n/)
  assert.doesNotMatch(output, /user|secret|path|key/)
})

test("区分可选 Agent 未安装和启动后退出", () => {
  const absent = summary({ agent: "Not installed", database: "not_configured" })
  assert.match(absent, /Not installed/)
  assert.doesNotMatch(absent, /部分服务不可用|Healthy/)
  const stopped = summary({ agent: "Stopped" })
  assert.match(stopped, /部分服务不可用/)
  assert.match(stopped, /Stopped/)
})

import { spawn } from "node:child_process"
import { createServer } from "node:net"
import { createInterface } from "node:readline"
import { setTimeout as sleep } from "node:timers/promises"
import { devSummary, webOrigin } from "./dev-summary.mjs"
import { hasAgent, localEnv } from "./local-env.mjs"

const started = performance.now()
const { env: serverEnv } = localEnv("server")
const port = Number(serverEnv.SERVER_PORT ?? 8080)
const origin = `http://127.0.0.1:${port}`
const proxy = process.env.LEARNIFY_API_ORIGIN ?? origin
let agent = "Not installed"
const groups = new Set()
const agentGroups = new Set()
const stop = new AbortController()

for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(signal, () => stop.abort())
}

// Each command owns a process group, including go run's binary and Next workers.
function start(
  command,
  args,
  { env = process.env, optional = false, capture = false } = {}
) {
  const child = spawn(command, args, {
    detached: true,
    stdio: capture ? ["inherit", "pipe", "inherit"] : "inherit",
    env,
  })
  const childGroups = optional ? agentGroups : groups
  if (child.pid) childGroups.add(child.pid)
  if (optional) agent = "Running"
  function onFailure(error) {
    if (!optional) return fail(error)
    agent = "Stopped"
    if (!stop.signal.aborted) {
      console.warn(
        "[dev] Agent 已退出，Server 和 Web 继续运行。",
        error.message
      )
    }
  }
  child.once("error", onFailure)
  child.once("exit", (code, signal) => {
    onFailure(new Error(`${command} exited (${signal ?? code})`))
  })
  return child
}

function fail(error) {
  if (stop.signal.aborted) return
  console.error("[dev]", error.message)
  process.exitCode = 1
  stop.abort()
}

function signalGroups(groups, signal) {
  for (const pid of groups) {
    try {
      process.kill(-pid, signal)
    } catch (error) {
      if (error.code !== "ESRCH") throw error
      groups.delete(pid)
    }
  }
}

async function stopGroups(groups) {
  if (!groups.size) return
  signalGroups(groups, "SIGTERM")
  const deadline = Date.now() + 25000
  while (groups.size) {
    await sleep(100)
    signalGroups(groups, Date.now() >= deadline ? "SIGKILL" : 0)
    if (groups.size && Date.now() > deadline + 3000) {
      throw new Error(`Failed to stop process groups: ${[...groups]}`)
    }
  }
}

async function startWeb() {
  const env = { ...process.env, LEARNIFY_API_ORIGIN: proxy }
  // stdout 经管道转发后，保留交互终端原有的彩色日志。
  if (process.stdout.hasColors?.() && !env.NO_COLOR) env.FORCE_COLOR ??= "1"
  const child = start("pnpm", ["--dir", "web", "dev"], {
    env,
    capture: true,
  })
  child.stdout.pipe(process.stdout, { end: false })
  const signal = AbortSignal.any([stop.signal, AbortSignal.timeout(120000)])
  const lines = createInterface({ input: child.stdout, signal })
  try {
    for await (const line of lines) {
      const url = webOrigin(line)
      if (url) return url
    }
  } finally {
    // readline 关闭时会暂停输入流，继续转发后续 Web 日志。
    child.stdout.resume()
  }
  throw new Error("未获取到 Next.js 本地地址，请检查 Web 启动日志")
}

async function waitForHealth(base) {
  const url = base + "/api/v1/system/health"
  const deadline = Date.now() + 120000
  while (!stop.signal.aborted) {
    if (Date.now() >= deadline) throw new Error(`Timed out waiting for ${url}`)
    try {
      const signal = AbortSignal.any([stop.signal, AbortSignal.timeout(1500)])
      const response = await fetch(url, { signal })
      const { code, data } = await response.json()
      if (
        response.ok &&
        code === 0 &&
        data?.status === "ok" &&
        ["healthy", "not_configured"].includes(data.database)
      ) {
        return data.database
      }
    } catch {
      // The server may still be compiling or initializing.
    }
    await sleep(250)
  }
}

try {
  // Don't mistake an existing server for the one we are starting.
  await new Promise((resolve, reject) => {
    const probe = createServer()
    probe.once("error", reject)
    probe.listen(port, "127.0.0.1", () => probe.close(resolve))
  })
  let database
  if (!stop.signal.aborted) {
    start("go", ["-C", "server", "run", "./cmd/server"])
    database = await waitForHealth(origin)
  }
  if (!stop.signal.aborted) {
    if (hasAgent) {
      start("go", ["-C", "agent", "run", "./cmd/agent"], {
        env: {
          ...process.env,
          LEARNIFY_SERVER_URL: process.env.LEARNIFY_SERVER_URL ?? origin,
        },
        optional: true,
      })
    }
    const web = await startWeb()
    await waitForHealth(web)
    if (!stop.signal.aborted) {
      console.log(
        devSummary({
          env: serverEnv.APP_ENV || "development",
          web,
          server: origin,
          proxy,
          database,
          agent,
          elapsed: performance.now() - started,
        })
      )
      await new Promise((resolve) =>
        stop.signal.addEventListener("abort", resolve)
      )
    }
  }
} catch (error) {
  fail(error)
} finally {
  try {
    // Keep the Server available while the Agent reports draining and finishes its work.
    await stopGroups(agentGroups)
  } finally {
    await stopGroups(groups)
  }
}

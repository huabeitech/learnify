import { spawn } from "node:child_process"
import { createServer } from "node:net"
import { setTimeout as sleep } from "node:timers/promises"
import { hasAgent, localEnv } from "./local-env.mjs"

const port = Number(localEnv("server").env.SERVER_PORT ?? 8080)
const origin = `http://127.0.0.1:${port}`
const groups = new Set()
const stop = new AbortController()

for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(signal, () => stop.abort())
}

// Each command owns a process group, including go run's binary and Next workers.
function start(command, args, env = process.env, optional = false) {
  const child = spawn(command, args, { detached: true, stdio: "inherit", env })
  if (child.pid) groups.add(child.pid)
  function onFailure(error) {
    if (!optional) return fail(error)
    if (!stop.signal.aborted) {
      groups.delete(child.pid)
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
}

function fail(error) {
  if (stop.signal.aborted) return
  console.error("[dev]", error.message)
  process.exitCode = 1
  stop.abort()
}

function signalGroups(signal) {
  for (const pid of groups) {
    try {
      process.kill(-pid, signal)
    } catch (error) {
      if (error.code !== "ESRCH") throw error
      groups.delete(pid)
    }
  }
}

async function shutdown() {
  signalGroups("SIGTERM")
  // Allow the worker to drain and return unfinished tasks.
  const deadline = Date.now() + 25000
  while (groups.size) {
    await sleep(100)
    signalGroups(Date.now() >= deadline ? "SIGKILL" : 0)
    if (groups.size && Date.now() > deadline + 3000) {
      throw new Error(`Failed to stop process groups: ${[...groups]}`)
    }
  }
}

async function waitForServer() {
  const url = origin + "/api/v1/system/health"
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
        return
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
  if (!stop.signal.aborted) {
    console.log("[dev] 正在启动 Server，等待健康检查通过", origin)
    start("go", ["-C", "server", "run", "./cmd/server"])
    await waitForServer()
  }
  if (!stop.signal.aborted) {
    console.log("[dev] ✓ Server 已就绪", origin)
    if (hasAgent) {
      console.log("[dev] 正在从本地源码启动 Agent")
      start(
        "go",
        ["-C", "agent", "run", "./cmd/agent"],
        {
          ...process.env,
          LEARNIFY_SERVER_URL: process.env.LEARNIFY_SERVER_URL ?? origin,
        },
        true
      )
    } else {
      console.log("[dev] 未检出 Agent 源码，已跳过")
    }
    console.log(
      "[dev] 正在启动 Web，访问地址见 Next.js 输出。按 Ctrl+C 停止全部服务。"
    )
    start("pnpm", ["--dir", "web", "dev"], {
      ...process.env,
      LEARNIFY_API_ORIGIN: process.env.LEARNIFY_API_ORIGIN ?? origin,
    })
    await new Promise((resolve) =>
      stop.signal.addEventListener("abort", resolve)
    )
  }
} catch (error) {
  fail(error)
} finally {
  await shutdown()
}

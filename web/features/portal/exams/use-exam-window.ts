import { useEffect, useEffectEvent, useRef, useState } from "react"
import type { Switching } from "@/features/exams/integrity"
import { syncWindow, type Absence } from "./window-api"

export function useExamWindow(
  path: string,
  key: string,
  rule: Switching | null,
  initial: number,
  position: number,
  reload: () => void
) {
  const [count, setCount] = useState(initial)
  const [notice, show] = useState("")
  const [revoked, revoke] = useState(false)
  const [blocked, block] = useState(false)
  const [failed, fail] = useState(false)
  const retry = useRef<() => void>(() => {})
  const currentPosition = useEffectEvent(() => position)

  useEffect(() => {
    if (!key) return
    let alive = true,
      busy = false,
      visible = !document.hidden,
      confirmed = initial
    let hidden: { at: number; position: number; eventId: string } | undefined
    const storage = "exam-returns:" + key
    const queue: Absence[] = JSON.parse(sessionStorage.getItem(storage) ?? "[]")
    function persist() {
      if (queue.length) sessionStorage.setItem(storage, JSON.stringify(queue))
      else sessionStorage.removeItem(storage)
      block(
        !!rule &&
          rule.action === "force" &&
          confirmed +
            queue.filter((e) => e.durationMillis >= rule.seconds * 1000)
              .length >=
            rule.limit &&
          queue.length > 0
      )
    }
    async function sync() {
      if (!alive || busy) return
      busy = true
      try {
        do {
          const event = queue[0]
          const result = await syncWindow(
            path,
            key,
            event ? { action: "return", ...event } : { action: "check" }
          )
          if (!alive) return
          if (result.state !== "active") {
            sessionStorage.removeItem(storage)
            alive = false
            if (result.state === "submitted") reload()
            else revoke(true)
            return
          }
          fail(false)
          if (event) {
            queue.shift()
            if (
              rule &&
              result.count > confirmed &&
              result.count <= rule.limit
            ) {
              const left = rule.limit - result.count
              show(
                left === 0
                  ? "已达切屏次数上限，交卷后将提交复核。你可以继续作答。"
                  : `本次离开 ${Math.floor(event.durationMillis / 1000)} 秒，已计 ${result.count} 次。再有 ${left} 次将${rule.action === "force" ? "强制交卷" : "标记待复核"}。`
              )
            }
          }
          confirmed = result.count
          setCount(confirmed)
          persist()
        } while (queue.length && alive)
      } catch {
        if (alive) fail(true)
      } finally {
        busy = false
      }
    }
    function visibility() {
      if (!alive) return
      if (document.hidden) {
        if (rule && visible && !hidden) {
          hidden = {
            eventId: crypto.randomUUID(),
            position: currentPosition(),
            at: Date.now(),
          }
          const { eventId, position } = hidden
          void syncWindow(path, key, {
            action: "hide",
            eventId,
            position,
            durationMillis: 0,
          }).catch(() => {})
        }
        visible = false
      } else {
        visible = true
        if (hidden) {
          const { at, eventId, position } = hidden
          hidden = undefined
          queue.push({
            eventId,
            position,
            durationMillis: Math.max(0, Date.now() - at),
          })
          persist()
        }
        void sync()
      }
    }
    retry.current = () => void sync()
    if (queue.length) {
      persist()
      void sync()
    }
    const check = () => void sync()
    const timer = window.setInterval(check, 5000)
    document.addEventListener("visibilitychange", visibility)
    window.addEventListener("online", check)
    window.addEventListener("pageshow", check)
    return () => {
      alive = false
      clearInterval(timer)
      document.removeEventListener("visibilitychange", visibility)
      window.removeEventListener("online", check)
      window.removeEventListener("pageshow", check)
    }
  }, [path, key, initial, rule, reload])
  return {
    count,
    notice,
    revoked,
    blocked,
    failed,
    retry: () => retry.current(),
    dismiss: () => show(""),
  }
}

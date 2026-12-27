import { useEffect, useState } from "react"
import Link from "next/link"
import { errorMessage, request } from "@/api/client"
import { Button } from "@/components/ui/button"
import { PortalTaskLoading, PortalTaskError } from "../task-access"
import { ActiveExam } from "./active"
import type { LearnerExamDetail } from "./api"
import { syncWindow, windowHeaders } from "./window-api"

// Duplicated tabs can inherit sessionStorage. Only a reload may resume the old key.
const documents = new Map<string, string>()
function windowKey(id: string) {
  const existing = documents.get(id)
  if (existing) return existing
  const storage = "exam-window:" + id
  const nav = performance.getEntriesByType("navigation")[0] as
    PerformanceNavigationTiming | undefined
  const key =
    (nav?.type === "reload" && sessionStorage.getItem(storage)) ||
    crypto.randomUUID()
  documents.set(id, key)
  sessionStorage.setItem(storage, key)
  return key
}

export function GuardedExam({
  path,
  id,
  reload,
}: {
  path: string
  id: string
  reload: () => void
}) {
  const [exam, setExam] = useState<LearnerExamDetail>()
  const [occupied, setOccupied] = useState<number>()
  const [error, setError] = useState("")
  const [action, run] = useState<{ version?: number }>({})
  useEffect(() => {
    let stale = false
    async function enter() {
      const key = windowKey(id)
      const state = await syncWindow(
        path + "/attempts/" + id,
        key,
        action.version == null
          ? { action: "open" }
          : { action: "takeover", version: action.version }
      )
      if (stale) return
      if (state.state === "occupied") {
        setOccupied(state.version)
        return
      }
      if (state.state === "submitted") {
        reload()
        return
      }
      if (state.state === "revoked")
        throw new Error("作答窗口已变更，请重新进入")
      const data = await request<LearnerExamDetail>(path, {
        headers: windowHeaders(key),
      })
      if (stale) return
      if (!data.active || data.active.id !== id) {
        reload()
        return
      }
      if (!data.active.items) throw new Error("作答窗口已变更，请重新进入")
      setExam(data)
    }
    void enter().catch((e) => {
      if (!stale)
        setError(
          errorMessage(e, e instanceof Error ? e.message : "获取答卷失败")
        )
    })
    return () => {
      stale = true
    }
  }, [id, path, action, reload])
  if (error)
    return (
      <PortalTaskError
        error={error}
        retry={() => {
          setError("")
          run({})
        }}
      />
    )
  if (occupied != null)
    return (
      <section className="mx-auto mt-[15vh] grid w-[calc(100%-2rem)] max-w-md gap-3 rounded-md border bg-card p-4 md:gap-4 md:p-6">
        <h1 className="text-lg font-semibold">本次考试正在其他窗口作答</h1>
        <p className="text-sm leading-6 text-muted-foreground">
          在此继续后，原窗口将无法作答或交卷。系统只恢复已保存的答案，计时和切屏记录保持不变。
        </p>
        <div className="flex flex-wrap justify-end gap-2">
          <Button
            className="learner-submit md:h-11"
            variant="outline"
            nativeButton={false}
            render={<Link href={"/learn" + path} />}
          >
            取消
          </Button>
          <Button
            className="learner-submit md:h-11"
            onClick={() => {
              run({ version: occupied })
              setOccupied(undefined)
            }}
          >
            在此继续
          </Button>
        </div>
      </section>
    )
  if (!exam?.active) return <PortalTaskLoading label="考试" />
  return (
    <ActiveExam
      exam={exam}
      paper={exam.active}
      path={path}
      reload={reload}
      windowKey={documents.get(id)!}
    />
  )
}

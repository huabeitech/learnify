"use client"

import { PaperImportStatus } from "@/src/generated/enums"
import { useEffect, useState } from "react"
import { ApiError, request } from "@/api/client"
import { useDashboardAccount } from "@/components/dashboard-account"
import type { PageResult } from "@/hooks/use-dashboard-paged-list"
import { importUrl, type ImportSummary } from "./paper-import-types"

export function statusOf(row: ImportSummary) {
  return row.paperId
    ? PaperImportStatus.Published
    : row.expired
      ? PaperImportStatus.Expired
      : row.status === PaperImportStatus.Queued
        ? PaperImportStatus.Running
        : row.status
}

export const pollInterval = 2000

type Snapshot = {
  id: number
  row?: ImportSummary
  error?: string
  unavailable?: boolean
}

// Each view owns its request and timer. A slow response from another view
// must never update this task, even if the user switches tabs during a retry.
export function useImportTask(id: number | undefined, active: boolean) {
  const [snapshot, setSnapshot] = useState<Snapshot>()
  const [revision, setRevision] = useState(0)
  const current = snapshot?.id === id ? snapshot : undefined
  useEffect(() => {
    if (!id || !active) return
    const controller = new AbortController()
    const { signal } = controller
    let timer: ReturnType<typeof setTimeout>
    async function read(taskId: number) {
      try {
        const data = await request<PageResult<ImportSummary>>(
          importUrl + "?page=1&pageSize=1&id=" + taskId,
          { signal, cache: "no-store" }
        )
        if (signal.aborted) return
        const row = data.items.find((item) => item.id === taskId)
        setSnapshot({ id: taskId, row, unavailable: !row })
        if (!row || statusOf(row) !== PaperImportStatus.Running) return
      } catch (error) {
        if (signal.aborted) return
        if (
          error instanceof ApiError &&
          [401, 403, 404].includes(error.status ?? 0)
        ) {
          setSnapshot({ id: taskId, unavailable: true })
          return
        }
        setSnapshot((previous) => ({
          id: taskId,
          row: previous?.id === taskId ? previous.row : undefined,
          error: "暂时无法更新进度，正在自动重试。无需重新提交。",
        }))
      }
      timer = setTimeout(() => void read(taskId), pollInterval)
    }
    void read(id)
    return () => {
      controller.abort()
      clearTimeout(timer)
    }
  }, [active, id, revision])

  function restarted(row: ImportSummary) {
    setSnapshot({
      id: row.id,
      row: { ...row, status: PaperImportStatus.Queued, error: "" },
    })
    setRevision((v) => v + 1)
  }
  return { ...current, restarted }
}

function restoredId(key: string) {
  try {
    const [navigation] = performance.getEntriesByType("navigation")
    if ((navigation as PerformanceNavigationTiming)?.type !== "reload") return
    const id = Number(sessionStorage.getItem(key))
    if (Number.isSafeInteger(id) && id > 0) return id
  } catch {
    // Storage is optional. The task is still available in import history.
  }
}

export function useCurrentImport(active: boolean) {
  const { profile } = useDashboardAccount()
  const key =
    "learnify.paper-import." +
    JSON.stringify([
      profile?.organizationName,
      profile?.id ?? profile?.username,
    ])
  const [id, setId] = useState(() => restoredId(key))
  const task = useImportTask(id, active)
  const running =
    id &&
    !task.unavailable &&
    (!task.row || statusOf(task.row) === PaperImportStatus.Running)

  // Save only on browser unload. Closing and reopening a dashboard pane
  // in the same document must start with an empty upload form.
  useEffect(() => {
    try {
      sessionStorage.removeItem(key)
    } catch {
      return
    }
    if (!running) return
    function remember() {
      try {
        sessionStorage.setItem(key, String(id))
      } catch {
        // The browser may disable storage.
      }
    }
    window.addEventListener("pagehide", remember)
    return () => window.removeEventListener("pagehide", remember)
  }, [id, key, running])
  return { ...task, id, setId }
}

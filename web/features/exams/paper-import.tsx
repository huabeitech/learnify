"use client"
import { useState } from "react"
import { LoaderCircle } from "lucide-react"
import { request } from "@/api/client"
import { DashboardContent } from "@/components/dashboard-content"
import { Button } from "@/components/ui/button"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { get } from "./api"
import { useAction } from "./shared"
import { PaperDetails } from "./papers"
import { PaperImportReview } from "./paper-import-review"
import { ImportUpload } from "./paper-import-upload"
import { ImportHistory, RecordDetail } from "./paper-import-history"
import { ImportStatus } from "./paper-import-progress"
import { statusOf, useCurrentImport, useImportTask } from "./paper-import-task"
import {
  importUrl,
  type ImportSummary,
  type ImportDetail,
} from "./paper-import-types"

export function PaperImport() {
  const [tab, setTab] = useState("upload")
  const [detail, setDetail] = useState<ImportSummary>(),
    [review, setReview] = useState<ImportDetail>(),
    [paper, setPaper] = useState<number>()
  const { busy, run } = useAction()
  const uploading = tab === "upload" && !detail && !review
  const current = useCurrentImport(uploading)
  const record = useImportTask(detail?.id, !review)
  function open(row: ImportSummary) {
    if (busy) return
    if (row.paperId) {
      setPaper(row.paperId)
    } else if (statusOf(row) === "review") {
      void run(async () => {
        const data = await get<ImportDetail>(importUrl + "/" + row.id)
        if (data.status === "review") setReview(data)
        else setDetail(data)
      })
    } else {
      setDetail(row)
    }
  }
  function back() {
    setDetail(undefined)
    setReview(undefined)
    setTab("history")
  }
  function retry(row: ImportSummary, ignoreUnreadable = false) {
    void run(async () => {
      await request(
        importUrl +
          "/" +
          row.id +
          "/retry" +
          (ignoreUnreadable ? "?ignoreUnreadable=true" : ""),
        { method: "POST" }
      )
      if (row.id === current.id) current.restarted(row)
      if (row.id === detail?.id) record.restarted(row)
    })
  }
  const actions = { open, busy, retry }
  return (
    <DashboardContent
      surface
      className="relative h-full overflow-auto p-0 md:p-0"
    >
      <Tabs
        value={tab}
        onValueChange={setTab}
        className="h-full gap-0"
        hidden={!!detail}
      >
        <div className="shrink-0 border-b px-4 py-3 md:px-6">
          <TabsList variant="line" className="gap-6 px-0">
            {["upload", "history"].map((v, i) => (
              <TabsTrigger
                className="flex-none text-base data-active:text-[var(--nav-selected-text)] data-active:after:bg-[var(--nav-selected-text)]"
                key={v}
                value={v}
              >
                {i ? "导入记录" : "导入"}
              </TabsTrigger>
            ))}
          </TabsList>
        </div>
        <TabsContent
          keepMounted
          value="upload"
          className="space-y-3 overflow-auto p-4 md:space-y-6 md:p-6"
        >
          {!current.id ? (
            <ImportUpload active={uploading} onSubmit={current.setId} />
          ) : current.unavailable ? (
            <div role="alert" className="space-y-3 text-sm">
              <p>无法找到本次导入任务，请在「导入记录」中查看。</p>
              <Button
                variant="outline"
                onClick={() => current.setId(undefined)}
              >
                重新导入
              </Button>
            </div>
          ) : current.row ? (
            <ImportStatus
              row={current.row}
              history={() => setTab("history")}
              reset={() => current.setId(undefined)}
              error={current.error}
              {...actions}
            />
          ) : (
            <div role="status" className="flex items-center gap-2 py-5 text-sm">
              <LoaderCircle className="size-4 motion-safe:animate-spin" />
              {current.error || "正在获取本次导入进度…"}
            </div>
          )}
        </TabsContent>
        <TabsContent
          value="history"
          className="min-h-0 overflow-auto p-4 md:p-6"
        >
          <ImportHistory open={open} active={!detail && !review} />
        </TabsContent>
      </Tabs>
      {detail && record.unavailable ? (
        <div role="alert" className="space-y-3 p-4 text-sm md:p-6">
          <p>这条导入记录已无法查看。</p>
          <Button variant="outline" onClick={back}>
            返回导入记录
          </Button>
        </div>
      ) : (
        detail && (
          <div className="p-4 md:p-6">
            {record.error && (
              <p role="alert" className="mb-4 text-sm">
                {record.error}
              </p>
            )}
            <RecordDetail
              row={record.row ?? detail}
              back={back}
              again={
                current.id && current.id !== detail.id
                  ? undefined
                  : () => {
                      current.setId(undefined)
                      setDetail(undefined)
                      setTab("upload")
                    }
              }
              paper={() => setPaper((record.row ?? detail).paperId)}
              {...actions}
            />
          </div>
        )
      )}
      {review && (
        <PaperImportReview
          initial={review}
          close={back}
          published={(paperId, row) => {
            setReview(undefined)
            setDetail({ ...row, status: "published", paperId })
            setTab("history")
            if (row.id === current.id) current.setId(undefined)
          }}
        />
      )}
      {paper && <PaperDetails id={paper} onClose={() => setPaper(undefined)} />}
    </DashboardContent>
  )
}

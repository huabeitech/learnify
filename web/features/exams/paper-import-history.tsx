"use client"
import { PaperImportStatus } from "@/src/generated/enums"
import { useEffect, useState, useRef } from "react"
import { useIsMobile } from "@/hooks/use-mobile"
import { format } from "date-fns"
import {
  ChevronRight,
  FileText,
  ClipboardPaste,
  RefreshCw,
  CircleCheck,
  FileClock,
  ArrowLeft,
} from "lucide-react"
import { DashboardFields } from "@/components/dashboard-content"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { Pager, ReadError } from "@/components/dashboard/list/list-feedback"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectTrigger,
  SelectContent,
  SelectItem,
  SelectValue,
} from "@/components/ui/select"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"

import { importUrl, type ImportSummary } from "./paper-import-types"
import {
  ImportStatus,
  Badge,
  labels,
  type ImportActions,
} from "./paper-import-progress"
import { statusOf, pollInterval } from "./paper-import-task"

function name(row: ImportSummary) {
  const primary = row.materials[0]
  return row.title || (primary.pasted ? "粘贴文本" : primary.name)
}
function source(row: ImportSummary) {
  if (row.materials.length > 1) return row.materials.length + " 份资料"
  const primary = row.materials[0]
  return primary.pasted
    ? "粘贴文本"
    : primary.name.toLowerCase().endsWith(".pdf")
      ? "PDF"
      : "DOCX"
}
function result(r: ImportSummary) {
  switch (statusOf(r)) {
    case PaperImportStatus.Published:
      return r.itemCount
        ? r.itemCount + " 题 · " + r.totalPoints + " 分"
        : "已发布"
    case PaperImportStatus.Review:
      if (!r.itemCount) return "请核对试卷"
      return (
        r.itemCount +
        " 题 · " +
        (r.pendingCount ? r.pendingCount + " 处待处理" : "可预览")
      )
    case PaperImportStatus.Expired:
      return "草稿已清理"
    case PaperImportStatus.Failed:
      return r.error || "识别失败"
    default:
      return r.progress.activity
  }
}
function action(row: ImportSummary) {
  switch (statusOf(row)) {
    case PaperImportStatus.Running:
      return "查看进度"
    case PaperImportStatus.Review:
      return row.revision > 1 ? "继续校对" : "开始校对"
    case PaperImportStatus.Published:
      return "查看试卷"
    case PaperImportStatus.Failed:
      return "查看原因"
    default:
      return "查看详情"
  }
}
function Result({ row }: { row: ImportSummary }) {
  if (statusOf(row) !== PaperImportStatus.Running) return <>{result(row)}</>
  if (row.progress.waitingForWorker) return <>等待识别服务恢复</>
  if (row.status === PaperImportStatus.Queued) return <>等待处理</>
  const { pagesRead, totalPages, activity } = row.progress
  return (
    <span className="inline-flex max-w-full items-center gap-2">
      <span className="size-1.5 shrink-0 rounded-sm bg-[var(--nav-selected-text)] motion-safe:animate-pulse" />
      <span className="truncate" title={activity}>
        {activity || "整理资料"}
      </span>
      <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
        {row.itemCount && pagesRead === totalPages
          ? `已保存 ${row.itemCount} 题`
          : totalPages
            ? `已读 ${pagesRead}/${totalPages} 页`
            : ""}
      </span>
    </span>
  )
}
function created(row: ImportSummary) {
  return format(new Date(row.createdAt), "yyyy-MM-dd HH:mm")
}
function useProgress(enabled: boolean, reload: () => void) {
  useEffect(() => {
    if (!enabled) return
    const timer = setTimeout(reload, pollInterval)
    return () => clearTimeout(timer)
  }, [enabled, reload])
}
export function ImportHistory({
  open,
  active,
}: {
  open: (r: ImportSummary) => void
  active: boolean
}) {
  const [keyword, setKeyword] = useState(""),
    [status, setStatus] = useState("all"),
    [query, setQuery] = useState("")
  const mobile = useIsMobile()
  const list = useDashboardPagedList<ImportSummary>(importUrl + query)
  const wasActive = useRef(active)
  const reload = list.reload
  useEffect(() => {
    if (active && !wasActive.current) reload()
    wasActive.current = active
  }, [active, reload])
  useProgress(
    active &&
      !list.error &&
      !list.loading &&
      list.rows.some((r) => statusOf(r) === PaperImportStatus.Running),
    list.reload
  )
  const columns: DataGridColumn<ImportSummary>[] = [
    {
      id: "title",
      header: "试卷名称 / 文件名",
      size: 300,
      enableHiding: false,
      accessorFn: name,
      cell: ({ row: { original: r } }) => (
        <div
          className="flex items-center gap-2 font-medium"
          title={r.materials.map((m) => m.name).join("、")}
        >
          {r.materials[0].pasted ? (
            <ClipboardPaste className="size-4 shrink-0 text-[var(--nav-selected-text)]" />
          ) : (
            <FileText className="size-4 shrink-0 text-[var(--nav-selected-text)]" />
          )}
          <span className="truncate">{name(r)}</span>
        </div>
      ),
    },
    { id: "source", header: "来源", size: 95, accessorFn: source },
    { id: "createdAt", header: "提交时间", size: 170, accessorFn: created },
    {
      id: "status",
      header: "状态",
      size: 100,
      accessorFn: (r) => labels[statusOf(r)],
      cell: ({ row }) => <Badge row={row.original} />,
    },
    {
      id: "result",
      header: "进度 / 结果",
      size: 265,
      accessorFn: result,
      cell: ({ row }) => <Result row={row.original} />,
    },
    {
      id: "actions",
      header: "操作",
      size: 124,
      enableHiding: false,
      cell: ({ row }) => (
        <Button
          variant="ghost"
          className="text-[var(--nav-selected-text)]"
          onClick={() => open(row.original)}
        >
          {action(row.original)}
          <ChevronRight />
        </Button>
      ),
    },
  ]
  const filters = (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(e) => {
        e.preventDefault()
        const params = new URLSearchParams()
        if (keyword.trim()) params.set("keyword", keyword.trim())
        if (status !== "all") params.set("status", status)
        setQuery(params.size ? "?" + params : "")
        list.setPage(1)
        list.reload()
      }}
    >
      <Input
        type="search"
        aria-label="搜索试卷名称或文件名"
        placeholder="搜索试卷名称或文件名"
        className="min-w-32 flex-1 max-md:basis-full md:w-64 md:flex-none"
        value={keyword}
        onChange={(e) => setKeyword(e.target.value)}
      />
      <Select value={status} onValueChange={(v) => setStatus(v ?? "all")}>
        <SelectTrigger aria-label="导入状态">
          <SelectValue>{labels[status] ?? "全部状态"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部状态</SelectItem>
          {Object.entries(labels).map(([k, v]) => (
            <SelectItem value={k} key={k}>
              {v}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Button type="submit">查询</Button>
      <Button
        variant="outline"
        onClick={() => {
          setKeyword("")
          setStatus("all")
          setQuery("")
          list.setPage(1)
          list.reload()
        }}
      >
        重置
      </Button>
    </form>
  )
  const emptyText = query ? "没有找到匹配的记录" : "暂无导入记录"
  const refresh = (
    <Button variant="outline" onClick={list.reload} disabled={list.loading}>
      <RefreshCw />
      刷新
    </Button>
  )
  return !mobile ? (
    <DataGrid
      label="导入记录"
      columns={columns}
      rowKey={(r) => String(r.id)}
      list={list}
      onRowClick={open}
      filters={filters}
      emptyText={emptyText}
      actions={refresh}
      initialRowHeight="medium"
    />
  ) : (
    <div className="space-y-3">
      {filters}
      {list.error ? (
        <ReadError error={list.error} retry={list.reload} />
      ) : (
        <>
          {list.rows.map((r) => (
            <button
              key={r.id}
              type="button"
              className="grid w-full grid-cols-[1fr_auto] items-center gap-2 border-b py-3 text-left text-sm"
              onClick={() => open(r)}
            >
              <strong className="wrap-anywhere">{name(r)}</strong>
              <Badge row={r} />
              <span className="col-span-2 wrap-anywhere text-muted-foreground">
                <Result row={r} />
              </span>
              <span className="text-muted-foreground">{created(r)}</span>
              <span className="text-[var(--nav-selected-text)]">
                {action(r)}
              </span>
            </button>
          ))}
          {!list.rows.length ? (
            <p role="status">{list.loading ? "正在读取…" : emptyText}</p>
          ) : (
            <Pager paging={list} compact />
          )}
          {refresh}
        </>
      )}
    </div>
  )
}

export function RecordDetail({
  row,
  back,
  again,
  paper,
  ...actions
}: {
  row: ImportSummary
  back: () => void
  again?: () => void
  paper: () => void
} & ImportActions) {
  const state = statusOf(row)
  const published = state === PaperImportStatus.Published,
    expired = state === PaperImportStatus.Expired
  return (
    <section className="flex min-h-full flex-col gap-5">
      <div className="border-b pb-3">
        <Button variant="ghost" onClick={back}>
          <ArrowLeft />
          导入记录
        </Button>
      </div>
      {!published && !expired ? (
        <ImportStatus
          row={row}
          {...actions}
          reset={state === PaperImportStatus.Failed ? again : undefined}
        />
      ) : (
        <div className="mx-auto flex w-full max-w-2xl flex-col items-center gap-5 py-6 md:py-14">
          {published ? (
            <CircleCheck className="size-12 text-success" />
          ) : (
            <FileClock className="size-12 text-muted-foreground" />
          )}
          <h2 className="text-xl font-semibold">
            {published ? "试卷已发布" : "导入草稿已过期"}
          </h2>
          <p className="text-sm wrap-anywhere text-muted-foreground">
            {published
              ? "可在「试卷管理」中查看这份试卷，创建考试时可直接选用。"
              : "原件和校对稿已清理，请重新导入。"}
          </p>
          <div className="workspace-panel w-full text-left">
            <DashboardFields
              rows={[
                ["试卷名称", name(row)],
                [
                  "导入来源",
                  row.materials.map((m) => <div key={m.key}>{m.name}</div>),
                ],
                ["提交时间", created(row)],
                published
                  ? ["发布结果", result(row)]
                  : [
                      "过期时间",
                      format(new Date(row.expiresAt), "yyyy-MM-dd HH:mm"),
                    ],
              ]}
            />
          </div>
          <div className="flex flex-wrap justify-center gap-3">
            <Button
              variant="outline"
              onClick={published || !again ? back : again}
            >
              {published || !again ? "返回导入记录" : "重新导入"}
            </Button>
            {published && (
              <Button disabled={actions.busy} onClick={paper}>
                查看试卷
              </Button>
            )}
          </div>
        </div>
      )}
    </section>
  )
}

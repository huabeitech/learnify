"use client"

import {
  PaperImportStatus,
  PaperImportStatusLabels,
} from "@/src/generated/enums"
import { format } from "date-fns"
import { useState } from "react"
import styles from "./paper-import-progress.module.css"
import {
  Check,
  ChevronDown,
  ChevronUp,
  Clock3,
  LoaderCircle,
  CircleCheck,
  CircleAlert,
  ChevronRight,
  ClipboardPaste,
  FileText,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import { statusOf } from "./paper-import-task"
import type { ImportSummary } from "./paper-import-types"

export type ImportActions = {
  open: (row: ImportSummary) => void
  retry: (row: ImportSummary, ignoreUnreadable?: boolean) => void
  busy: boolean
}

export const labels: Record<string, string> = {
  [PaperImportStatus.Running]:
    PaperImportStatusLabels[PaperImportStatus.Running],
  [PaperImportStatus.Review]: PaperImportStatusLabels[PaperImportStatus.Review],
  [PaperImportStatus.Published]:
    PaperImportStatusLabels[PaperImportStatus.Published],
  [PaperImportStatus.Failed]: PaperImportStatusLabels[PaperImportStatus.Failed],
  [PaperImportStatus.Expired]:
    PaperImportStatusLabels[PaperImportStatus.Expired],
}
export function Badge({ row }: { row: ImportSummary }) {
  const state = statusOf(row)
  return (
    <span
      className={cn(
        "inline-flex rounded-sm bg-muted px-2 py-1 text-xs font-medium",
        state === PaperImportStatus.Failed &&
          "bg-destructive/10 text-destructive",
        state === PaperImportStatus.Published && "bg-success/10 text-success",
        state === PaperImportStatus.Review &&
          "bg-[var(--warning-background)] text-[var(--warning-foreground)]",
        state === PaperImportStatus.Running &&
          "bg-[var(--nav-selected-bg)] text-[var(--nav-selected-text)]"
      )}
    >
      {state === PaperImportStatus.Running && row.progress.waitingForWorker
        ? "等待恢复"
        : state === PaperImportStatus.Running &&
            row.status === PaperImportStatus.Queued
          ? "排队中"
          : labels[state]}
    </span>
  )
}
function Timeline({ row }: { row: ImportSummary }) {
  const [expanded, setExpanded] = useState(false)
  const events = [...(row.progress.events ?? [])].reverse()
  events.push({
    kind: "submitted",
    at: row.createdAt,
    text: `已接收 ${row.materials.length} 份资料`,
  })
  return (
    <>
      <ol aria-label="处理动态" className="mt-3 text-muted-foreground">
        {(expanded ? events : events.slice(0, 3)).map((event) => (
          <li
            key={event.at + event.kind}
            className="relative flex min-h-9 items-center gap-3 before:absolute before:bottom-[calc(50%+10px)] before:left-[9.5px] before:h-4 before:border-l before:border-border first:before:h-6 motion-safe:animate-in motion-safe:fade-in"
          >
            <Check className="mx-[3px] size-3.5 shrink-0" />
            <time
              className="text-xs tabular-nums"
              dateTime={event.at}
              title={format(new Date(event.at), "yyyy-MM-dd HH:mm:ss")}
            >
              {format(new Date(event.at), "HH:mm:ss")}
            </time>
            {event.text}
          </li>
        ))}
      </ol>
      {events.length > 3 && (
        <Button
          size="sm"
          variant="ghost"
          className="mt-1 ml-5 text-muted-foreground max-md:h-11"
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? <ChevronUp /> : <ChevronDown />}
          {expanded ? "收起" : `查看全部 ${events.length} 条动态`}
        </Button>
      )}
    </>
  )
}
export function ImportStatus({
  row,
  open,
  retry,
  busy,
  reset,
  history,
  error,
}: ImportActions & {
  row: ImportSummary
  reset?: () => void
  history?: () => void
  error?: string
}) {
  const status = statusOf(row),
    failed = status === PaperImportStatus.Failed,
    done =
      status === PaperImportStatus.Review ||
      status === PaperImportStatus.Published,
    waiting =
      status === PaperImportStatus.Running && row.progress.waitingForWorker,
    queued = row.status === PaperImportStatus.Queued
  const { progress, materials } = row,
    primary = materials[0],
    source = primary.pasted ? "粘贴文本" : primary.name
  const activity = progress.activity || "整理资料"
  const titles: Record<string, string> = {
    [PaperImportStatus.Failed]: "识别失败",
    [PaperImportStatus.Expired]: "草稿已过期",
    [PaperImportStatus.Published]: "试卷已发布",
    [PaperImportStatus.Review]: "识别完成",
    [PaperImportStatus.Running]: waiting
      ? "等待识别服务恢复"
      : queued
        ? "已提交，正在排队"
        : activity.startsWith("已")
          ? activity
          : "AI 正在" + activity,
  }
  const title = titles[status]
  const active = status === PaperImportStatus.Running && !queued && !waiting
  const Icon = done
    ? CircleCheck
    : active
      ? LoaderCircle
      : failed
        ? CircleAlert
        : Clock3
  return (
    <section className="text-sm">
      <header className="flex items-center gap-3 border-b pb-5 md:pb-6">
        <div className="rounded-md bg-[var(--nav-selected-bg)] p-2.5 text-[var(--nav-selected-text)]">
          {primary.pasted ? (
            <ClipboardPaste className="size-6" />
          ) : (
            <FileText className="size-6" />
          )}
        </div>
        <div className="min-w-0 space-y-1">
          <div className="flex flex-wrap items-center gap-3">
            <h3 className="font-semibold wrap-anywhere">
              {row.title || source}
            </h3>
            <Badge row={row} />
          </div>
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs wrap-anywhere text-muted-foreground">
            {row.title && row.title !== source && <span>{source}</span>}
            <span title={materials.map((m) => m.name).join("、")}>
              {materials.length} 份资料
            </span>
            <span>
              提交于 {format(new Date(row.createdAt), "yyyy-MM-dd HH:mm")}
            </span>
          </div>
        </div>
      </header>
      <div className="relative mt-6 flex flex-wrap items-center justify-between gap-4 pl-8 before:absolute before:top-6 before:bottom-0 before:left-[9.5px] before:border-l before:border-border">
        <div role="status" className="min-w-0 space-y-1.5">
          <Icon
            className={cn(
              "absolute top-0.5 left-0 size-5",
              done
                ? "text-success"
                : failed
                  ? "text-destructive"
                  : "text-[var(--nav-selected-text)]",
              active && "motion-safe:animate-spin"
            )}
          />
          <h2 className="text-base font-semibold">
            <span key={title} className={active ? styles.active : undefined}>
              {title}
            </span>
          </h2>
          <div className="flex flex-wrap gap-x-5 gap-y-1 wrap-anywhere text-muted-foreground tabular-nums">
            {done ? (
              <span>
                共 {row.itemCount} 题，合计 {row.totalPoints} 分，已匹配{" "}
                {row.matchedCount} 道答案
                {row.pendingCount ? `，${row.pendingCount} 处待处理` : ""}。
              </span>
            ) : failed ? (
              <span>
                {progress.activity && progress.activity + " · "}
                {row.error || "请重试识别或重新导入试卷。"}
              </span>
            ) : status === PaperImportStatus.Expired ? (
              "原件和校对稿已清理，请重新导入。"
            ) : waiting ? (
              "进度已保留，服务恢复后会自动继续。"
            ) : queued ? (
              "任务将在后台自动开始。"
            ) : (
              <>
                {!!(progress.totalPages || progress.pagesRead) && (
                  <span>
                    已读{" "}
                    <b className="font-medium text-foreground">
                      {progress.pagesRead}
                    </b>
                    {progress.totalPages ? " / " + progress.totalPages : ""} 页
                  </span>
                )}
                {row.itemCount > 0 && (
                  <span>
                    已保存{" "}
                    <b className="font-medium text-foreground">
                      {row.itemCount}
                    </b>{" "}
                    题
                  </span>
                )}
              </>
            )}
          </div>
        </div>
        {status !== PaperImportStatus.Running && (
          <div className="flex flex-wrap gap-2 max-md:w-full max-md:[&_button]:h-11 max-md:[&_button]:flex-1">
            {reset && (
              <Button variant="outline" disabled={busy} onClick={reset}>
                {done ? "继续导入" : "重新导入"}
              </Button>
            )}
            {failed && progress.canIgnoreUnreadable && (
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => retry(row, true)}
              >
                忽略失败资料并继续
              </Button>
            )}
            {failed ? (
              <Button disabled={busy} onClick={() => retry(row)}>
                {busy ? "正在重试…" : "重试识别"}
              </Button>
            ) : (
              done && (
                <Button disabled={busy} onClick={() => open(row)}>
                  {status === PaperImportStatus.Published
                    ? "查看试卷"
                    : row.revision > 1
                      ? "继续校对"
                      : "开始校对"}
                  <ChevronRight />
                </Button>
              )
            )}
          </div>
        )}
      </div>
      {status !== PaperImportStatus.Expired && (
        <Timeline key={row.id} row={row} />
      )}
      {error && (
        <p role="alert" className="mt-3 text-[var(--warning-foreground)]">
          {error}
        </p>
      )}
      {status === PaperImportStatus.Running && history && (
        <footer className="mt-5 flex flex-wrap items-center border-t pt-3 text-xs text-muted-foreground">
          {waiting
            ? "可以离开页面，稍后查看进度。"
            : "离开页面后，AI 会继续处理。"}
          <Button
            variant="ghost"
            size="sm"
            className="gap-0 px-1 text-xs text-[var(--nav-selected-text)] max-md:h-11"
            onClick={history}
          >
            查看导入记录
            <ChevronRight />
          </Button>
        </footer>
      )}
    </section>
  )
}

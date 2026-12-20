"use client"

import { Button } from "@/components/ui/button"
import { useRouter } from "next/navigation"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { toast } from "@/components/ui/toast"
import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import type { ExamAttempt } from "../exams/api"
import { examWindowBlocked, openExamWindow } from "../exams/exam-window"

export type ExamRecord = ExamAttempt & {
  examId: string
  title: string
  startedAt: string
  deadlineAt: string
  totalScore: number
  awaitingAutoSubmit: boolean
}

const dateTime = new Intl.DateTimeFormat("zh-CN", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
})

function status(r: ExamRecord) {
  return r.awaitingAutoSubmit
    ? "考试已截止"
    : r.status === "in_progress"
      ? "考试中"
      : r.submitType === "forced"
        ? "切屏强制交卷"
        : r.submitType === "timeout"
          ? "已自动交卷"
          : "已交卷"
}
function result(r: ExamRecord) {
  return r.awaitingAutoSubmit
    ? "等待自动交卷"
    : r.status === "in_progress"
      ? `本次截止 ${dateTime.format(new Date(r.deadlineAt))}`
      : r.pendingReview
        ? "待阅卷"
        : r.score === null && r.gradingState === "done"
          ? "已阅卷"
          : r.score === null
            ? "整场结束后公布成绩"
            : `${r.score} / ${r.totalScore} 分 · ${r.passed ? "已通过" : "未通过"}`
}
export function ExamRecords({
  list,
  grid,
}: {
  grid: boolean
  list: ReturnType<typeof useDashboardPagedList<ExamRecord>>
}) {
  const router = useRouter()
  function actions(r: ExamRecord) {
    const label = `${r.title}，第 ${r.attemptNo} 次考试`
    if (r.awaitingAutoSubmit) return { label, items: [] }
    const active = r.status === "in_progress"
    const href = `/learn/exams/${r.examId}/attempt?attemptId=${r.id}`
    return {
      label,
      items: [
        {
          label: active
            ? "继续考试"
            : r.score === null && r.gradingState === "done"
              ? "已阅卷"
              : r.score === null
                ? "查看详情"
                : "查看成绩",
          onSelect: () => {
            if (active) {
              if (!openExamWindow(href))
                toast.add({ title: examWindowBlocked, type: "error" })
              return
            }
            window.history.replaceState(
              {
                ...window.history.state,
                learnerRecordsScroll: window.scrollY,
              },
              ""
            )
            router.push(href)
          },
        },
      ],
    }
  }

  if (!grid)
    return (
      <ul className="divide-y border-t">
        {list.rows.map((r) => {
          const { label, items } = actions(r)
          const action = items[0]
          return (
            <li key={r.id} className="grid gap-2 py-4">
              <h2 className="font-semibold wrap-anywhere">{r.title}</h2>
              <p className="text-xs text-muted-foreground">
                {dateTime.format(new Date(r.startedAt))} 开考 · 第 {r.attemptNo}{" "}
                次
              </p>
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="grid gap-1 text-sm">
                  <span className="text-muted-foreground">{status(r)}</span>
                  <span>{result(r)}</span>
                </div>
                {action && (
                  <Button
                    variant="outline"
                    className="min-h-11"
                    aria-label={action.label + " · " + label}
                    onClick={action.onSelect}
                  >
                    {action.label}
                  </Button>
                )}
              </div>
            </li>
          )
        })}
      </ul>
    )
  const columns: DataGridColumn<ExamRecord>[] = [
    {
      accessorKey: "title",
      header: "考试名称",
      size: 210,
      enableHiding: false,
      cell: ({ row }) => (
        <span title={row.original.title} className="block truncate font-medium">
          {row.original.title}
        </span>
      ),
    },
    {
      id: "startedAt",
      header: "开考时间",
      size: 155,
      accessorFn: (r) => dateTime.format(new Date(r.startedAt)),
    },
    {
      id: "attemptNo",
      header: "考试次数",
      size: 86,
      accessorFn: (r) => `第 ${r.attemptNo} 次`,
    },
    {
      id: "status",
      header: "状态",
      size: 100,
      accessorFn: status,
    },
    {
      id: "result",
      header: "考试结果",
      size: 220,
      accessorFn: result,
    },
    dataGridActionsColumn<ExamRecord>(actions),
  ]
  return (
    <DataGrid
      columns={columns}
      label="考试记录"
      emptyText="暂无考试记录"
      list={list}
      rowKey={(r) => r.id}
    />
  )
}

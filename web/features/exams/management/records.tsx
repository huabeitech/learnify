"use client"

import { MessageDialog } from "@/components/dialog"
import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { useState } from "react"
import { addDays, format, startOfDay } from "date-fns"
import { zhCN } from "date-fns/locale"
import type { DateRange } from "react-day-picker"
import { CalendarDays } from "lucide-react"
import { ProjectDialog } from "@/components/project-dialog"
import { DashboardContent } from "@/components/dashboard-content"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Calendar } from "@/components/ui/calendar"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import {
  ExamAttemptStatusLabels,
  ExamSubmitTypeLabels,
} from "@/src/generated/enums"
import {
  examPath,
  examDate,
  type ExamAttempt,
  type ExamAttemptDetail,
} from "./api"
import { ExamSelect } from "./controls"
import { GradePaper, type ReviewGuard } from "./grade-paper"
import { ReviewPaper } from "./review-paper"

type RecordRow = ExamAttempt & {
  examId: string
  title: string
  name: string
  departmentName: string | null
}
const statuses = {
  any: "全部作答状态",
  ...ExamAttemptStatusLabels,
  pending_review: "待阅卷",
}
const outcomes = { any: "全部通过结果", true: "通过", false: "未通过" }
function resultText(passed: boolean | null) {
  return passed === null ? "—" : passed ? "通过" : "未通过"
}

function AttemptStatusBadge({ status }: Pick<ExamAttempt, "status">) {
  return (
    <Badge variant={status === "in_progress" ? "default" : "secondary"}>
      {ExamAttemptStatusLabels[status]}
    </Badge>
  )
}

function PassResultBadge({ passed }: Pick<ExamAttempt, "passed">) {
  if (passed === null) return <span className="text-muted-foreground">—</span>
  return (
    <Badge
      variant={passed ? "secondary" : "destructive"}
      className={passed ? "bg-success/10 text-success" : undefined}
    >
      {resultText(passed)}
    </Badge>
  )
}

export function ManagedExamRecords({ canGrade }: { canGrade: boolean }) {
  const [expanded, setExpanded] = useState(false)
  const [learner, setLearner] = useState(""),
    [title, setTitle] = useState("")
  const [status, setStatus] = useState<keyof typeof statuses>("any")
  const [passed, setPassed] = useState<keyof typeof outcomes>("any")
  const [range, setRange] = useState<DateRange>()
  const [filter, setFilter] = useState("")
  useWorkbenchAction((action) => {
    if (action === "pending" && canGrade) {
      setLearner("")
      setTitle("")
      setExpanded(true)
      setStatus("pending_review")
      setPassed("any")
      setRange(undefined)
      setFilter("pendingReview=true")
    }
  })
  const [selected, setSelected] = useState<RecordRow>()
  const [guard, setGuard] = useState<ReviewGuard>(null)
  const [discard, setDiscard] = useState(false)
  const list = useDashboardPagedList<RecordRow>(
    `/training/exam-records?${filter}`
  )
  function apply(value: string) {
    if (value !== filter) setFilter(value)
    else if (list.page !== 1) list.setPage(1)
    else list.reload()
  }
  function search() {
    const q = new URLSearchParams()
    if (learner.trim()) q.set("learner", learner.trim())
    if (title.trim()) q.set("title", title.trim())
    if (status === "pending_review") q.set("pendingReview", "true")
    else if (status !== "any") q.set("status", status)
    if (passed !== "any") q.set("passed", passed)
    if (range?.from) {
      q.set("from", startOfDay(range.from).toISOString())
      q.set(
        "until",
        startOfDay(addDays(range.to ?? range.from, 1)).toISOString()
      )
    }
    apply(q.toString())
  }
  function reset() {
    setLearner("")
    setTitle("")
    setStatus("any")
    setPassed("any")
    setRange(undefined)
    apply("")
  }
  const columns: DataGridColumn<RecordRow>[] = [
    {
      id: "learner",
      accessorKey: "name",
      header: "学员姓名",
      size: 155,
      enableHiding: false,
      cell: ({ row }) => (
        <span className="block truncate font-medium" title={row.original.name}>
          {row.original.name}
        </span>
      ),
    },
    {
      accessorKey: "title",
      header: "考试名称",
      size: 220,
      cell: ({ row }) => (
        <span className="truncate" title={row.original.title}>
          {row.original.title}
        </span>
      ),
    },
    {
      id: "attemptNo",
      header: "考试次数",
      size: 90,
      accessorFn: (r) => `第 ${r.attemptNo} 次`,
    },
    {
      id: "status",
      header: "作答状态",
      size: 95,
      accessorFn: (r) => ExamAttemptStatusLabels[r.status],
      cell: ({ row }) => <AttemptStatusBadge status={row.original.status} />,
    },
    {
      id: "score",
      header: "本次得分",
      size: 90,
      accessorFn: (r) => (r.pendingReview ? "待阅卷" : (r.score ?? "—")),
    },
    {
      id: "passed",
      header: "通过结果",
      size: 90,
      accessorFn: (r) => resultText(r.passed),
      cell: ({ row }) => <PassResultBadge passed={row.original.passed} />,
    },
    {
      id: "startedAt",
      header: "开考时间",
      size: 150,
      accessorFn: (r) => examDate(r.startedAt),
    },
    dataGridActionsColumn<RecordRow>(
      (r) => ({
        label: `${r.name}的${r.title}第${r.attemptNo}次考试`,
        items: [
          {
            label: r.pendingReview && canGrade ? "阅卷" : "查看答卷",
            onSelect: () => setSelected(r),
          },
        ],
      }),
      { inline: true }
    ),
  ]
  return (
    <DashboardContent surface className="h-full">
      <DataGrid
        columns={columns}
        label="考试记录"
        rowKey={(r) => r.id}
        list={list}
        initialRowHeight="short"
        emptyText={filter ? "没有符合条件的考试记录" : "暂无考试记录"}
        filters={
          <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              search()
            }}
          >
            <Input
              aria-label="学员姓名或账号"
              placeholder="学员姓名或账号"
              className="w-40 max-sm:w-[calc(50%-0.25rem)]"
              value={learner}
              onChange={(e) => setLearner(e.target.value)}
            />
            <Input
              aria-label="考试名称"
              placeholder="考试名称"
              className="w-40 max-sm:w-[calc(50%-0.25rem)]"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
            <Button
              type="button"
              variant="outline"
              className="sm:hidden"
              aria-expanded={expanded}
              onClick={() => setExpanded(!expanded)}
            >
              {expanded ? "收起筛选" : "更多筛选"}
              {!expanded &&
                (status !== "any" || passed !== "any" || range?.from) &&
                " · 已选"}
            </Button>
            <div className={expanded ? "contents" : "hidden sm:contents"}>
              <ExamSelect
                value={status}
                options={statuses}
                label="作答状态"
                change={setStatus}
              />
              <ExamSelect
                value={passed}
                options={outcomes}
                label="通过结果"
                change={setPassed}
              />
              <Popover>
                <PopoverTrigger
                  render={<Button variant="outline" type="button" />}
                  aria-label="开考日期范围"
                >
                  <CalendarDays />
                  {range?.from
                    ? format(range.from, "yyyy-MM-dd") +
                      (range.to ? " 至 " + format(range.to, "yyyy-MM-dd") : "")
                    : "开考日期范围"}
                </PopoverTrigger>
                <PopoverContent className="w-auto" align="start">
                  <Calendar
                    mode="range"
                    locale={zhCN}
                    selected={range}
                    onSelect={setRange}
                  />
                </PopoverContent>
              </Popover>
            </div>
            <Button type="submit">查询</Button>
            <Button type="button" variant="outline" onClick={reset}>
              重置
            </Button>
          </form>
        }
      />
      {selected && (
        <ProjectDialog
          open
          size="xl"
          defaultFullscreen
          allowFullscreen
          bodyScrollable={false}
          bodyClassName="flex flex-col overflow-hidden border-t"
          contentClassName="h-[calc(100dvh-2rem)]"
          title={selected.title}
          description={`${selected.name} / ${selected.departmentName ?? "—"} / 第 ${selected.attemptNo} 次考试`}
          onOpenChange={(open) => {
            if (open || guard === "busy") return
            if (guard === "dirty") setDiscard(true)
            else setSelected(undefined)
          }}
        >
          <RecordDetail
            key={selected.id}
            record={selected}
            canGrade={canGrade}
            onSaved={list.reload}
            setGuard={setGuard}
          />
          {discard && (
            <MessageDialog
              title="放弃评分修改？"
              type="warning"
              destructive
              content="关闭后，本次尚未暂存的分数和评语将丢失。"
              cancelText="继续阅卷"
              confirmText="放弃修改"
              onCancel={() => setDiscard(false)}
              onConfirm={() => {
                setDiscard(false)
                setSelected(undefined)
              }}
            />
          )}
        </ProjectDialog>
      )}
    </DashboardContent>
  )
}
function RecordDetail({
  record,
  canGrade,
  onSaved,
  setGuard,
}: {
  record: RecordRow
  canGrade: boolean
  onSaved: () => void
  setGuard: (guard: ReviewGuard) => void
}) {
  const { data, loading, error, reload } = useResource<ExamAttemptDetail>(
    `${examPath}/${record.examId}/attempts/${record.id}`
  )
  if (error) return <ReadError error={error} retry={reload} />
  if (!data)
    return (
      <p role="status" className="p-6">
        正在加载试卷…
      </p>
    )
  const submitted = data.status === "submitted"
  const summary = (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 text-xs text-muted-foreground">
      <AttemptStatusBadge status={data.status} />
      <PassResultBadge passed={data.passed} />
      <span>开考 {examDate(data.startedAt)}</span>
      <span>
        {submitted ? "交卷" : "截止"}{" "}
        {examDate(submitted ? data.submittedAt : data.deadlineAt)}
      </span>
      {submitted && data.submitType && (
        <span>{ExamSubmitTypeLabels[data.submitType]}</span>
      )}
    </div>
  )
  if (canGrade && data.pendingReview)
    return (
      <GradePaper
        key={data.reviewRevision}
        detail={data}
        examId={record.examId}
        summary={summary}
        reloading={loading}
        reload={reload}
        onSaved={() => {
          reload()
          onSaved()
        }}
        setGuard={setGuard}
      />
    )
  return <ReviewPaper detail={data} summary={summary} />
}

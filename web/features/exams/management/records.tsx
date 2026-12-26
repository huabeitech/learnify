"use client"

import { MessageDialog } from "@/components/dialog"
import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { PaperProgress, useGradingRefresh } from "@/components/grading-progress"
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

import { IntegrityReview, seconds } from "./integrity-review"
import { integrityLabels, type IntegrityStatus } from "../integrity"
const decisions = { any: "全部复核状态", ...integrityLabels }
const sources = { any: "全部来源", exam: "普通考试", course: "课程考核" }
const submitTypes = { any: "全部交卷方式", ...ExamSubmitTypeLabels }
type RecordRow = ExamAttempt & {
  courseId?: number
  traceCode?: string
  switching?: boolean
  leaveCount?: number
  leaveMillis?: number
  integrityStatus?: IntegrityStatus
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

export function ManagedExamRecords({
  canGrade,
  canResults,
  canDecide,
}: {
  canGrade: boolean
  canResults: boolean
  canDecide: boolean
}) {
  const [trace, setTrace] = useState("")
  const [decision, setDecision] = useState<keyof typeof decisions>("any")
  const [submitType, setSubmitType] = useState<keyof typeof submitTypes>("any")
  const [review, setReview] = useState<RecordRow>()
  const [source, setSource] = useState<keyof typeof sources>("any")
  function clearIntegrity() {
    setSource("any")
    setTrace("")
    setDecision("any")
    setSubmitType("any")
  }
  const [expanded, setExpanded] = useState(false)
  const [learner, setLearner] = useState(""),
    [title, setTitle] = useState("")
  const [status, setStatus] = useState<keyof typeof statuses>("any")
  const [passed, setPassed] = useState<keyof typeof outcomes>("any")
  const [range, setRange] = useState<DateRange>()
  const [filter, setFilter] = useState("")
  useWorkbenchAction((action) => {
    if (action === "pending" && canGrade) {
      clearIntegrity()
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
    if (source !== "any") q.set("source", source)
    if (trace.trim()) q.set("traceCode", trace.trim())
    if (decision !== "any") q.set("integrityStatus", decision)
    if (submitType !== "any") q.set("submitType", submitType)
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
    clearIntegrity()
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
      size: 125,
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
      size: 195,
      cell: ({ row }) => (
        <span className="truncate" title={row.original.title}>
          {row.original.title}
        </span>
      ),
    },
    {
      id: "attemptNo",
      header: "考次",
      size: 83,
      accessorFn: (r) => `第 ${r.attemptNo} 次`,
    },
    {
      id: "status",
      header: "作答状态",
      size: 126,
      accessorFn: (r) =>
        r.submitType
          ? ExamSubmitTypeLabels[r.submitType]
          : ExamAttemptStatusLabels[r.status],
      cell: ({ row }) =>
        row.original.submitType ? (
          ExamSubmitTypeLabels[row.original.submitType]
        ) : (
          <AttemptStatusBadge status={row.original.status} />
        ),
    },
    {
      id: "score",
      header: "得分",
      size: 83,
      accessorFn: (r) =>
        r.gradingState === "running"
          ? "AI 阅卷中"
          : r.pendingReview
            ? "待阅卷"
            : (r.score ?? (r.gradingState === "done" ? "已阅卷" : "—")),
    },
    {
      id: "passed",
      header: "结果",
      size: 83,
      accessorFn: (r) => resultText(r.passed),
      cell: ({ row }) => <PassResultBadge passed={row.original.passed} />,
    },
    {
      id: "startedAt",
      header: "开考时间",
      size: 150,
      accessorFn: (r) => examDate(r.startedAt),
    },
    ...(canResults
      ? [
          {
            id: "leaves",
            header: "切屏 / 时长",
            size: 132,
            accessorFn: (r: RecordRow) =>
              r.switching
                ? `${r.leaveCount ?? 0} 次 / ${seconds(r.leaveMillis ?? 0)}`
                : r.traceCode
                  ? "未启用"
                  : "—",
          },
          {
            id: "integrity",
            header: "异常复核",
            size: 110,
            accessorFn: (r: RecordRow) =>
              r.integrityStatus ? integrityLabels[r.integrityStatus] : "—",
            cell: ({ row }: { row: { original: RecordRow } }) => {
              const r = row.original
              return r.integrityStatus ? (
                <Button
                  variant="link"
                  className="h-auto px-0"
                  onClick={() => setReview(r)}
                >
                  {integrityLabels[r.integrityStatus]}
                </Button>
              ) : (
                "—"
              )
            },
          },
        ]
      : []),
    dataGridActionsColumn<RecordRow>(
      (r) => ({
        label: `${r.name}的${r.title}第${r.attemptNo}次考试`,
        primary: {
          label:
            r.pendingReview && canGrade
              ? r.gradingState === "running"
                ? "查看进度"
                : "阅卷"
              : "查看答卷",
          onSelect: () => setSelected(r),
        },
        items: [
          !!r.traceCode && { label: "作答记录", onSelect: () => setReview(r) },
        ],
      }),
      { inline: true }
    ),
  ]
  return (
    <DashboardContent layout="table">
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
                (source !== "any" ||
                  status !== "any" ||
                  passed !== "any" ||
                  decision !== "any" ||
                  submitType !== "any" ||
                  trace.trim() ||
                  range?.from) &&
                " · 已选"}
            </Button>
            <div className={expanded ? "contents" : "hidden sm:contents"}>
              <ExamSelect
                value={source}
                options={sources}
                label="考试来源"
                change={setSource}
              />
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
              <ExamSelect
                label="交卷方式"
                value={submitType}
                options={submitTypes}
                change={setSubmitType}
              />
              {canResults && (
                <>
                  <ExamSelect
                    label="复核状态"
                    value={decision}
                    options={decisions}
                    change={setDecision}
                  />
                  <Input
                    aria-label="作答编号"
                    className="w-36"
                    placeholder="作答编号"
                    value={trace}
                    onChange={(e) => setTrace(e.target.value)}
                  />
                </>
              )}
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
      {review && (
        <IntegrityReview
          record={review}
          canDecide={canDecide}
          close={() => setReview(undefined)}
          onSaved={list.reload}
        />
      )}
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
  useGradingRefresh(!canGrade && data?.gradingState === "running", reload)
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
  return (
    <ReviewPaper
      detail={data}
      summary={
        <>
          {summary}
          {data.gradingState === "running" && (
            <PaperProgress items={data.items} />
          )}
        </>
      }
      standardAction={
        canGrade
          ? {
              examId: record.examId,
              onSaved: () => {
                reload()
                onSaved()
              },
            }
          : undefined
      }
    />
  )
}

"use client"

import { ScormSuccess, ScormCompletion } from "@/src/generated/enums"
import { useState, type FormEvent } from "react"
import { addDays, format, startOfDay } from "date-fns"
import { zhCN } from "date-fns/locale"
import type { DateRange } from "react-day-picker"
import {
  CalendarDays,
  ChevronDown,
  ChevronRight,
  CheckCircle2,
  Circle,
  CircleDot,
} from "lucide-react"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Input } from "@/components/ui/input"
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
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { cn } from "@/lib/utils"
import { Pager, ReadError } from "@/components/dashboard/list/list-feedback"
import { DashboardPage } from "@/components/dashboard-page"
import { useIsMobile } from "@/hooks/use-mobile"
import { CourseLearnerAvatar } from "./media"
import {
  duration,
  ProgressSummary,
  ProgressMeter,
  LearningStateSelect,
  studyStatus,
} from "./LearningProgress"
import type { Progress, Lesson } from "./api"

type Enrollment = Progress & {
  id: number
  avatar: string
  name: string
  departmentName: string
  title: string
  enrolledAt: string
  lastOpenedChapterTitle?: string
  lastOpenedAt?: string
}

const recordsURL = "/training/course-enrollments"
function formatTime(value?: string) {
  return value ? format(new Date(value), "yyyy-MM-dd HH:mm") : "—"
}

function ProgressDetail({ record }: { record: Enrollment }) {
  const { data, error, reload } = useResource<Lesson[]>(
    recordsURL + "/" + record.id
  )
  return (
    <div className="grid min-w-0 gap-5">
      <div className="flex items-center gap-3">
        <CourseLearnerAvatar source={record.avatar} />
        <div className="min-w-0 text-sm">
          <p className="font-medium wrap-anywhere">
            {record.name}{" "}
            <span className="ml-1 text-xs text-muted-foreground">
              {record.departmentName || "未分配"}
            </span>
          </p>
          <p className="wrap-anywhere text-muted-foreground">{record.title}</p>
        </div>
      </div>
      <ProgressSummary data={record} />
      <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 rounded-md bg-muted/50 p-3 text-xs leading-5 [&_dd]:text-right [&_dd]:wrap-anywhere [&_dt]:text-muted-foreground">
        <dt>报名时间</dt>
        <dd>{formatTime(record.enrolledAt)}</dd>
        <dt>最近打开</dt>
        <dd>
          {record.lastOpenedChapterTitle ||
            (record.lastOpenedAt ? "章节已删除" : "暂无记录")}
          {record.lastOpenedAt && " · " + formatTime(record.lastOpenedAt)}
        </dd>
        {record.completedAt && (
          <>
            <dt>完成时间</dt>
            <dd>{formatTime(record.completedAt)}</dd>
          </>
        )}
      </dl>
      <div>
        <div className="mb-1 flex items-center justify-between gap-3 text-sm font-medium">
          <h3>章节明细</h3>
          <span className="text-xs font-normal text-muted-foreground">
            学习时长
          </span>
        </div>
        {error ? (
          <Button onClick={reload}>加载失败，重试</Button>
        ) : !data ? (
          "正在加载…"
        ) : !data.length ? (
          <p className="py-3 text-muted-foreground">暂无章节</p>
        ) : (
          <ol className="divide-y">
            {data.map((l, index) => {
              const Icon = l.completedAt
                ? CheckCircle2
                : l.startedAt
                  ? CircleDot
                  : Circle
              return (
                <li key={l.id} className="flex items-start gap-3 py-3 text-sm">
                  <Icon
                    aria-hidden
                    className={cn(
                      "mt-0.5 size-4 shrink-0",
                      l.completedAt
                        ? "text-success"
                        : l.startedAt
                          ? "text-primary"
                          : "text-muted-foreground/60"
                    )}
                  />
                  <div className="min-w-0 flex-1">
                    <p className="font-medium wrap-anywhere">
                      {index + 1}. {l.title}
                    </p>
                    <p className="mt-1 text-xs text-muted-foreground">
                      {studyStatus(l)}
                      {l.completedAt && " · " + formatTime(l.completedAt)}
                    </p>
                    {l.scormResults?.map((r, i) => (
                      <p
                        className="mt-1 text-xs leading-5 wrap-anywhere text-muted-foreground"
                        key={i}
                      >
                        {r.previous && "旧课件 · "}
                        {r.title} ·{" "}
                        {r.success === ScormSuccess.Passed
                          ? "已通过"
                          : r.success === ScormSuccess.Failed
                            ? "未通过"
                            : r.completion === ScormCompletion.Completed
                              ? "已完成"
                              : "学习中"}
                        {r.score !== null &&
                          " · " +
                            r.score +
                            (r.max !== null ? "/" + r.max : "") +
                            " 分"}
                      </p>
                    ))}
                  </div>
                  <span className="shrink-0 tabular-nums">
                    {l.startedAt ? duration(l.studySeconds) : "—"}
                  </span>
                </li>
              )
            })}
          </ol>
        )}
      </div>
    </div>
  )
}

export function RecordProgress({
  record,
  mobile = false,
  nested = false,
}: {
  nested?: boolean
  record: Enrollment
  mobile?: boolean
}) {
  const [open, setOpen] = useState(false)
  const value = Math.floor(record.progress ?? 0)
  return (
    <>
      <button
        type="button"
        className="group flex w-full min-w-0 cursor-pointer items-center gap-2 rounded-sm py-1 text-left text-xs tabular-nums hover:text-primary focus-visible:ring-2 focus-visible:ring-ring"
        aria-label={record.name + " · " + record.title + " · 查看学习明细"}
        onClick={() => setOpen(true)}
      >
        <span
          className={cn(
            "grid min-w-0 gap-1.5",
            mobile ? "flex-1 gap-2" : "w-32"
          )}
        >
          {mobile && (
            <>
              <span className="flex items-center gap-2">
                <CourseLearnerAvatar source={record.avatar} />
                <span className="truncate text-sm font-medium">
                  {record.name}
                </span>
                <span className="truncate text-muted-foreground">
                  {record.departmentName || "未分配"}
                </span>
              </span>
              <span className="text-sm font-semibold wrap-anywhere">
                {record.title}
              </span>
            </>
          )}
          <span className="flex items-center justify-between">
            <span>{studyStatus(record)}</span>
            <span className="font-medium">
              {record.completedChapterCount}/{record.chapterCount} 章 · {value}%
            </span>
          </span>
          <ProgressMeter value={value} complete={!!record.completedAt} />
          {record.finalExam?.score != null && (
            <span className="text-muted-foreground">
              考核最高 {record.finalExam.score} 分
            </span>
          )}
          {mobile && (
            <span className="text-muted-foreground">
              {record.startedAt
                ? "累计学习 " + duration(record.studySeconds)
                : "报名于 " + formatTime(record.enrolledAt)}
            </span>
          )}
        </span>
        <ChevronRight className="size-4 shrink-0 text-muted-foreground group-hover:text-primary" />
      </button>
      {open && (
        <ProjectDialog
          open
          backdropProps={nested ? nestedDialogBackdrop : undefined}
          title="学习详情"
          onOpenChange={setOpen}
        >
          <ProgressDetail record={record} />
        </ProjectDialog>
      )}
    </>
  )
}

const columns: DataGridColumn<Enrollment>[] = [
  {
    id: "name",
    header: "学员",
    size: 152,
    enableHiding: false,
    cell: ({ row: { original: r } }) => (
      <div className="flex items-center gap-2">
        <CourseLearnerAvatar source={r.avatar} />
        <span className="truncate">{r.name || "—"}</span>
      </div>
    ),
  },
  {
    id: "departmentName",
    header: "部门",
    size: 120,
    accessorFn: (record) => record.departmentName || "未分配",
  },
  {
    id: "title",
    header: "课程",
    size: 220,
    accessorFn: (record) => record.title || "—",
  },
  {
    id: "progress",
    header: "学习进度",
    size: 182,
    cell: ({ row }) => <RecordProgress record={row.original} />,
  },
  {
    id: "studySeconds",
    header: "学习时长",
    size: 125,
    accessorFn: (r) => duration(r.studySeconds),
  },
  {
    id: "completedAt",
    header: "完成时间",
    size: 175,
    accessorFn: (r) => formatTime(r.completedAt),
  },
  {
    id: "enrolledAt",
    header: "报名时间",
    size: 170,
    accessorFn: (record) => formatTime(record.enrolledAt),
  },
  {
    id: "lastOpenedChapterTitle",
    header: "最近打开章节",
    size: 220,
    accessorFn: (record) =>
      record.lastOpenedChapterTitle ||
      (record.lastOpenedAt ? "章节已删除" : "暂无记录"),
  },
  {
    id: "lastOpenedAt",
    header: "最近打开时间",
    size: 170,
    accessorFn: (record) => formatTime(record.lastOpenedAt),
  },
]

function DateFilter({
  label,
  value,
  onChange,
}: {
  label: string
  value?: DateRange
  onChange: (value?: DateRange) => void
}) {
  return (
    <Popover>
      <PopoverTrigger
        render={
          <Button
            type="button"
            variant="outline"
            className="max-w-full min-w-0 justify-start text-xs sm:text-sm"
          />
        }
        aria-label={label}
      >
        <CalendarDays />
        {label}
        <span className="truncate">
          {value?.from &&
            " · " +
              format(value.from, "yyyy-MM-dd") +
              (value.to ? " 至 " + format(value.to, "yyyy-MM-dd") : "")}
        </span>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-auto">
        <Calendar
          mode="range"
          locale={zhCN}
          selected={value}
          onSelect={onChange}
        />
        <Button
          type="button"
          className="w-full"
          variant="ghost"
          onClick={() => onChange(undefined)}
        >
          清除日期
        </Button>
      </PopoverContent>
    </Popover>
  )
}

export function CourseEnrollmentRecords() {
  const mobile = useIsMobile()
  const [learner, setLearner] = useState("")
  const [department, setDepartment] = useState("")
  const [title, setTitle] = useState("")
  const [state, setState] = useState("")
  const [completed, setCompleted] = useState<DateRange>()
  const [expanded, setExpanded] = useState(false)
  const [range, setRange] = useState<DateRange>()
  const [filter, setFilter] = useState("")
  const list = useDashboardPagedList<Enrollment>(`${recordsURL}?${filter}`)

  function apply(value: string) {
    if (value !== filter) setFilter(value)
    else if (list.page !== 1) list.setPage(1)
    else list.reload()
  }

  function search(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const query = new URLSearchParams()
    for (const [key, value] of Object.entries({
      learner,
      department,
      title,
      state,
    })) {
      if (value.trim()) query.set(key, value.trim())
    }
    function dates(
      selection: DateRange | undefined,
      from: string,
      until: string
    ) {
      if (!selection?.from) return
      query.set(from, startOfDay(selection.from).toISOString())
      query.set(
        until,
        startOfDay(addDays(selection.to ?? selection.from, 1)).toISOString()
      )
    }
    dates(range, "from", "until")
    dates(completed, "completedFrom", "completedUntil")
    apply(query.toString())
  }

  const emptyText = filter ? "没有符合条件的学习记录" : "暂无学习记录"
  const filters = (
    <form
      className="grid w-full min-w-0 grid-cols-2 items-center gap-2 sm:flex sm:flex-wrap max-md:[&_button]:min-h-10 max-md:[&_input]:h-10"
      onSubmit={search}
      onReset={() => {
        setLearner("")
        setDepartment("")
        setTitle("")
        setRange(undefined)
        setCompleted(undefined)
        setState("")
        apply("")
      }}
    >
      <Input
        name="learner"
        value={learner}
        onChange={(e) => setLearner(e.target.value)}
        className="sm:w-36"
        placeholder="学员姓名或账号"
        aria-label="学员姓名或账号"
      />
      <Input
        name="department"
        value={department}
        onChange={(e) => setDepartment(e.target.value)}
        className="sm:w-32"
        placeholder="部门名称"
        aria-label="部门名称"
      />
      <Input
        name="title"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        className="sm:w-40"
        placeholder="课程名称"
        aria-label="课程名称"
      />
      <LearningStateSelect
        value={state}
        onChange={setState}
        className="w-full sm:w-28"
      />
      <div className="col-span-2 flex flex-wrap items-center gap-2">
        <Button type="submit">查询</Button>
        <Button type="reset" variant="outline">
          重置
        </Button>
        <Button
          type="button"
          variant="ghost"
          className="px-2 text-muted-foreground"
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
        >
          日期筛选
          {(range?.from || completed?.from) &&
            " (" + [range?.from, completed?.from].filter(Boolean).length + ")"}
          <ChevronDown className={expanded ? "rotate-180" : ""} />
        </Button>
      </div>
      {expanded && (
        <div className="col-span-2 flex w-full flex-wrap items-center gap-2">
          <DateFilter label="报名日期" value={range} onChange={setRange} />
          <DateFilter
            label="完成日期"
            value={completed}
            onChange={setCompleted}
          />
        </div>
      )}
    </form>
  )
  if (mobile)
    return (
      <DashboardPage className="h-full min-h-0 gap-3 overflow-auto p-3">
        {filters}
        {list.error ? (
          <ReadError error={list.error} retry={list.reload} />
        ) : (
          <>
            <ul className="min-h-40 flex-1 divide-y overflow-auto border-y">
              {!list.rows.length && (
                <li className="py-10 text-center text-sm text-muted-foreground">
                  {list.loading ? "加载中…" : emptyText}
                </li>
              )}
              {list.rows.map((record) => (
                <li className="py-2" key={record.id}>
                  <RecordProgress record={record} mobile />
                </li>
              ))}
            </ul>
            {list.total > list.size && <Pager paging={list} compact />}
          </>
        )}
      </DashboardPage>
    )
  return (
    <DataGrid
      label="学习记录"
      columns={columns}
      rowKey={(record) => String(record.id)}
      list={list}
      emptyText={emptyText}
      filters={filters}
    />
  )
}

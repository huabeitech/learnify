"use client"

import { useState, type FormEvent } from "react"
import { addDays, format, startOfDay } from "date-fns"
import { zhCN } from "date-fns/locale"
import type { DateRange } from "react-day-picker"
import { CalendarDays } from "lucide-react"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Input } from "@/components/ui/input"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { CourseLearnerAvatar } from "./media"

import { ProjectDialog } from "@/components/project-dialog"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { duration, ProgressSummary } from "./CourseStudy"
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
    <div className="grid gap-4">
      <ProgressSummary data={record} />
      {error ? (
        <Button onClick={reload}>加载失败，重试</Button>
      ) : !data ? (
        "正在加载…"
      ) : (
        data.map((l) => (
          <div key={l.id} className="grid gap-1 border-t pt-3 text-sm">
            <strong>{l.title}</strong>
            <span>
              {l.completedAt
                ? "已完成 · " + formatTime(l.completedAt)
                : l.startedAt
                  ? "学习中"
                  : "未开始"}{" "}
              · {duration(l.studySeconds)}
            </span>
          </div>
        ))
      )}
    </div>
  )
}
function RecordProgress({ record }: { record: Enrollment }) {
  const [open, setOpen] = useState(false)
  return (
    <>
      <Button variant="link" className="px-0" onClick={() => setOpen(true)}>
        {record.completedAt ? "已完成" : record.startedAt ? "学习中" : "未开始"}{" "}
        · {record.completedChapterCount}/{record.chapterCount} 章 ·{" "}
        {Math.floor(record.progress ?? 0)}%
      </Button>
      {open && (
        <ProjectDialog
          open
          title={record.name + " · " + record.title}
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
    id: "avatar",
    header: "头像",
    size: 64,
    cell: ({ row: { original } }) => (
      <CourseLearnerAvatar source={original.avatar} />
    ),
  },
  {
    id: "name",
    header: "姓名",
    size: 135,
    enableHiding: false,
    accessorFn: (record) => record.name || "—",
  },
  {
    id: "departmentName",
    header: "组织",
    size: 170,
    accessorFn: (record) => record.departmentName || "未分配",
  },
  {
    id: "title",
    header: "课程",
    size: 280,
    accessorFn: (record) => record.title || "—",
  },
  {
    id: "progress",
    header: "学习进度（查看详情）",
    size: 205,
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

export function CourseEnrollmentRecords() {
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
    for (const [key, value] of new FormData(event.currentTarget)) {
      if (typeof value === "string" && value.trim())
        query.set(key, value.trim())
    }
    if (range?.from) {
      query.set("from", startOfDay(range.from).toISOString())
      query.set(
        "until",
        startOfDay(addDays(range.to ?? range.from, 1)).toISOString()
      )
    }
    const end = query.get("completedUntil")
    const start = query.get("completedFrom")
    if (start)
      query.set("completedFrom", new Date(start + "T00:00:00").toISOString())
    if (end)
      query.set(
        "completedUntil",
        addDays(new Date(end + "T00:00:00"), 1).toISOString()
      )
    apply(query.toString())
  }

  return (
    <DataGrid
      label="学习记录"
      columns={columns}
      rowKey={(record) => String(record.id)}
      list={list}
      emptyText={filter ? "没有符合条件的学习记录" : "暂无学习记录"}
      filters={
        <form
          className="flex flex-wrap items-center gap-2"
          onSubmit={search}
          onReset={() => {
            setRange(undefined)
            apply("")
          }}
        >
          <Input
            name="learner"
            className="w-36"
            placeholder="学员姓名或账号"
            aria-label="学员姓名或账号"
          />
          <Input
            name="department"
            className="w-36"
            placeholder="组织名称"
            aria-label="组织名称"
          />
          <Input
            name="title"
            className="w-40"
            placeholder="课程名称"
            aria-label="课程名称"
          />
          <select
            name="state"
            aria-label="学习状态"
            className="rounded-md border bg-background p-2 text-sm"
          >
            <option value="">全部状态</option>
            <option value="pending">未开始</option>
            <option value="active">学习中</option>
            <option value="done">已完成</option>
          </select>
          <label className="flex items-center gap-2 text-sm">
            完成日期
            <Input
              className="w-36"
              type="date"
              name="completedFrom"
              aria-label="完成开始日期"
            />
            至
            <Input
              className="w-36"
              type="date"
              name="completedUntil"
              aria-label="完成结束日期"
            />
          </label>
          <Popover>
            <PopoverTrigger
              render={<Button type="button" variant="outline" />}
              aria-label="报名日期范围"
            >
              <CalendarDays />
              {range?.from
                ? format(range.from, "yyyy-MM-dd") +
                  (range.to ? " 至 " + format(range.to, "yyyy-MM-dd") : "")
                : "报名日期范围"}
            </PopoverTrigger>
            <PopoverContent align="start" className="w-auto">
              <Calendar
                mode="range"
                locale={zhCN}
                selected={range}
                onSelect={setRange}
              />
            </PopoverContent>
          </Popover>
          <Button type="submit">查询</Button>
          <Button type="reset" variant="outline">
            重置
          </Button>
        </form>
      }
    />
  )
}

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

type Enrollment = {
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

"use client"

import { useState } from "react"
import { format } from "date-fns"
import {
  Plus,
  Ellipsis,
  UserPlus,
  CalendarDays,
  Search,
  Pencil,
  Ban,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuTrigger,
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { dialog } from "@/components/dialog"
import { ProjectDialog } from "@/components/project-dialog"
import {
  DashboardPage,
  DashboardToolbar,
  DashboardTableSummary,
} from "@/components/dashboard-page"
import { Pager, ReadError } from "@/components/dashboard/list/list-feedback"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { useIsMobile } from "@/hooks/use-mobile"
import { write } from "@/features/exams/api"
import { cn } from "@/lib/utils"
import {
  assignmentsURL,
  overdue,
  dueLabel,
  type Assignment,
} from "./assignment"
import { AssignmentForm } from "./AssignmentForm"
import {
  CourseFilter,
  LearningStateSelect,
  ProgressMeter,
  duration,
} from "./LearningProgress"
import { RecordProgress } from "./enrollment-records"
import type { Progress } from "./api"

type Member = Progress & {
  id: number
  name: string
  departmentName: string
  enrollmentId: number
  enrolledAt?: string
  lastOpenedAt?: string
  lastOpenedChapterTitle?: string
}
const statuses = [
  { value: "", label: "全部任务" },
  { value: "active", label: "有效指派" },
  { value: "expired", label: "已过截止时间" },
  { value: "revoked", label: "已撤销" },
]
const timings = [
  { value: "", label: "全部时效" },
  { value: "waiting", label: "未到期" },
  { value: "overdue", label: "已逾期" },
  { value: "onTime", label: "按时完成" },
  { value: "late", label: "逾期完成" },
]
function rate(task: Assignment) {
  return task.total ? Math.floor((task.completed * 100) / task.total) : 0
}

const rosterColumns =
  "md:grid-cols-[minmax(0,1fr)_minmax(9rem,1fr)_minmax(5rem,0.6fr)_9rem_4rem]"

function Roster({
  task,
  close,
  changed,
}: {
  task: Assignment
  close: () => void
  changed: () => void
}) {
  const [add, setAdd] = useState(false)
  const [keyword, setKeyword] = useState("")
  const [department, setDepartment] = useState("")
  const [state, setState] = useState("")
  const [timing, setTiming] = useState("")
  const url = assignmentsURL + "/" + task.id + "/members"
  const list = useDashboardPagedList<Member>(
    url + "?" + new URLSearchParams({ keyword, department, state, timing })
  )
  const expired = overdue(task.deadlineAt)
  const counts = [
    ["应学", task.total],
    ["未开始", task.total - task.started],
    ["学习中", task.started - task.completed - task.examReady],
    ...(task.examReady ? [["待考核", task.examReady]] : []),
    ["已完成", task.completed],
    ["已逾期", expired && !task.revokedAt ? task.total - task.completed : 0],
  ]
  function reload() {
    list.reload()
    changed()
  }
  function remove(r: Member) {
    void dialog.confirm({
      title: "移除学员？",
      content: "将「" + r.name + "」移出本次指派，已有学习记录会保留。",
      type: "danger",
      confirmText: "确认移除",
      onConfirm: async () => {
        await write(url + "/" + r.id, undefined, "delete")
        reload()
      },
    })
  }
  return (
    <ProjectDialog
      open
      title="指派详情"
      size="xxl"
      allowFullscreen
      onOpenChange={(v) => {
        if (!v) close()
      }}
    >
      <div className="grid min-w-0 gap-5 text-sm max-md:[&_button]:min-h-10 max-md:[&_input]:h-10">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0 flex-1 basis-52 space-y-1.5">
            <h3 className="text-base font-semibold wrap-anywhere">
              {task.title}
              {task.revokedAt && (
                <Badge variant="secondary" className="ml-2">
                  已撤销
                </Badge>
              )}
            </h3>
            <p className="text-xs leading-5 wrap-anywhere text-muted-foreground">
              {task.courseTitle} · {dueLabel(task.deadlineAt)}
            </p>
            {task.description && (
              <p className="text-sm leading-6 wrap-anywhere whitespace-pre-line">
                {task.description}
              </p>
            )}
          </div>
          {!task.revokedAt && (
            <Button variant="outline" onClick={() => setAdd(true)}>
              <UserPlus />
              补充学员
            </Button>
          )}
        </div>
        <div className="workspace-panel grid gap-4">
          <dl
            className={cn(
              "workspace-stats grid text-center",
              task.examReady
                ? "grid-cols-3 gap-y-3 sm:grid-cols-6"
                : "grid-cols-5"
            )}
          >
            {counts.map(([k, v]) => (
              <div key={k}>
                <dt className="text-xs text-muted-foreground">{k}</dt>
                <dd
                  className={cn(
                    "mt-1 font-semibold tabular-nums sm:text-xl",
                    k === "已逾期" && !!v && "text-destructive"
                  )}
                >
                  {v}
                </dd>
              </div>
            ))}
          </dl>
          <div className="flex items-center gap-3 text-xs">
            <span className="shrink-0">完成率</span>
            <ProgressMeter value={rate(task)} label="指派完成率" />
            <strong>{rate(task)}%</strong>
          </div>
        </div>
        <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
          <Input
            type="search"
            className="sm:w-40"
            aria-label="学员姓名"
            placeholder="学员姓名"
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
          />
          <Input
            type="search"
            className="sm:w-36"
            aria-label="部门名称"
            placeholder="部门名称"
            value={department}
            onChange={(e) => setDepartment(e.target.value)}
          />
          <LearningStateSelect
            className="w-full sm:w-28"
            value={state}
            onChange={setState}
          />
          {task.deadlineAt && !task.revokedAt && (
            <CourseFilter
              className="w-full sm:w-32"
              label="截止情况"
              options={timings}
              value={timing}
              onChange={setTiming}
            />
          )}
        </div>
        <div className="divide-y border-y">
          {list.rows.length > 0 && (
            <div
              className={cn(
                "hidden gap-x-3 py-2.5 text-xs text-muted-foreground md:grid",
                rosterColumns
              )}
            >
              <span>学员与部门</span>
              <span>学习进度</span>
              <span>学习时长</span>
              <span>
                {task.deadlineAt && !task.revokedAt
                  ? "截止情况与完成时间"
                  : "完成时间"}
              </span>
              {!task.revokedAt && <span className="pr-3 text-right">操作</span>}
            </div>
          )}
          {list.error ? (
            <ReadError error={list.error} retry={list.reload} />
          ) : !list.rows.length ? (
            <p className="py-12 text-center text-muted-foreground">
              {list.loading ? "加载中…" : "暂无符合条件的学员"}
            </p>
          ) : (
            list.rows.map((r) => {
              const late =
                task.deadlineAt &&
                (r.completedAt
                  ? Date.parse(r.completedAt) > Date.parse(task.deadlineAt)
                  : expired)
              return (
                <div
                  key={r.id}
                  className={cn(
                    "grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 py-3",
                    rosterColumns
                  )}
                >
                  <div className="min-w-0">
                    <p className="font-medium wrap-anywhere">{r.name}</p>
                    <span className="text-xs wrap-anywhere text-muted-foreground">
                      {r.departmentName || "未分配"}
                    </span>
                  </div>
                  <div className="min-w-0 max-md:row-start-2 md:max-w-44">
                    {r.enrollmentId && r.enrolledAt ? (
                      <RecordProgress
                        nested
                        record={{
                          ...r,
                          id: r.enrollmentId,
                          enrolledAt: r.enrolledAt,
                          avatar: "",
                          title: task.courseTitle,
                        }}
                      />
                    ) : (
                      <span className="text-xs text-muted-foreground">
                        未开始 · 0/{r.chapterCount} 章
                      </span>
                    )}
                  </div>
                  <div className="text-xs text-muted-foreground max-md:col-start-2 max-md:row-start-2">
                    {r.startedAt ? duration(r.studySeconds) : "—"}
                  </div>
                  <div className="text-xs leading-5 max-md:col-span-full">
                    {!task.revokedAt && task.deadlineAt && (
                      <span
                        className={
                          late ? "text-destructive" : "text-muted-foreground"
                        }
                      >
                        {r.completedAt
                          ? dueLabel(task.deadlineAt, r.completedAt)
                          : expired
                            ? "已逾期"
                            : "未到期"}
                      </span>
                    )}{" "}
                    {r.completedAt && (
                      <time className="text-muted-foreground md:block">
                        {format(new Date(r.completedAt), "yyyy-MM-dd HH:mm")}
                      </time>
                    )}
                  </div>
                  {!task.revokedAt && (
                    <Button
                      variant="ghost"
                      className="justify-self-end text-muted-foreground max-md:col-start-2 max-md:row-start-1"
                      aria-label={"移除 " + r.name}
                      onClick={() => remove(r)}
                    >
                      移除
                    </Button>
                  )}
                </div>
              )
            })
          )}
        </div>
        {list.total > 0 && <Pager paging={list} compact />}
      </div>
      {add && (
        <AssignmentForm
          task={task}
          nested
          add
          close={() => setAdd(false)}
          saved={reload}
        />
      )}
    </ProjectDialog>
  )
}

export function CourseAssignments() {
  const mobile = useIsMobile()
  const [keyword, setKeyword] = useState("")
  const [status, setStatus] = useState("")
  const list = useDashboardPagedList<Assignment>(
    assignmentsURL + "?" + new URLSearchParams({ keyword, status })
  )
  const [action, setAction] = useState<{
    mode: "create" | "edit" | "add" | "view"
    task?: Assignment
  }>()
  const close = () => setAction(undefined)
  const selected =
    list.rows.find((t) => t.id === action?.task?.id) ?? action?.task
  function revoke(task: Assignment) {
    void dialog.confirm({
      title: "撤销指派？",
      type: "danger",
      content:
        "「" +
        task.title +
        "」将不再要求学员完成，已有学习记录和其他指派不受影响。",
      confirmText: "确认撤销",
      onConfirm: async () => {
        await write(assignmentsURL + "/" + task.id + "/revoke", {})
        list.reload()
      },
    })
  }
  const filters = (
    <>
      <div className="relative max-md:col-span-full md:w-64">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          className="pl-9 max-md:h-11"
          aria-label="搜索任务或课程"
          type="search"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          placeholder="搜索任务或课程"
        />
      </div>
      <CourseFilter
        value={status}
        onChange={setStatus}
        label="任务状态"
        options={statuses}
        className="w-full md:w-36"
      />
    </>
  )
  const create = (
    <Button onClick={() => setAction({ mode: "create" })}>
      <Plus />
      指派学习
    </Button>
  )
  return (
    <DashboardPage className="h-full min-h-0 text-sm max-md:gap-3 max-md:overflow-auto max-md:pt-3 max-md:[&_button]:min-h-11">
      {mobile ? (
        <div className="grid grid-cols-[minmax(0,1fr)_auto] gap-2 px-3">
          {filters}
          {create}
        </div>
      ) : (
        <DashboardToolbar actions={create}>{filters}</DashboardToolbar>
      )}
      {list.error ? (
        <ReadError error={list.error} retry={list.reload} />
      ) : (
        <>
          <ul className="@container min-h-40 flex-1 overflow-auto max-md:mx-3 max-md:space-y-3 md:min-h-0 md:divide-y">
            {!list.rows.length && (
              <li className="py-16 text-center text-muted-foreground">
                {list.loading
                  ? "正在加载…"
                  : status || keyword
                    ? "没有匹配的指派任务"
                    : "暂无指派任务"}
              </li>
            )}
            {list.rows.map((t) => {
              const expired = overdue(t.deadlineAt)
              const view = () => setAction({ mode: "view", task: t })
              return (
                <li
                  key={t.id}
                  className="grid grid-cols-1 items-center gap-x-4 gap-y-3 p-4 max-md:rounded-md max-md:border max-md:p-3 md:grid-cols-[minmax(0,1fr)_11rem_7.5rem] @4xl:grid-cols-[minmax(0,1fr)_12rem_12rem_7.5rem] @4xl:gap-x-6"
                >
                  <div className="min-w-0 space-y-1.5">
                    <div className="flex items-start gap-2">
                      <button
                        className="min-w-0 cursor-pointer text-left text-base font-semibold wrap-anywhere hover:text-primary"
                        onClick={view}
                      >
                        {t.title}
                      </button>
                      {t.revokedAt ? (
                        <Badge variant="secondary">已撤销</Badge>
                      ) : expired ? (
                        <Badge variant="outline" className="text-destructive">
                          已过截止时间
                        </Badge>
                      ) : null}
                    </div>
                    <p className="text-xs leading-5 wrap-anywhere text-muted-foreground">
                      {t.courseTitle} ·{" "}
                      {format(new Date(t.createdAt), "yyyy-MM-dd")} 指派
                    </p>
                  </div>
                  <span className="flex items-center gap-1.5 text-xs text-muted-foreground @max-4xl:col-span-full @max-4xl:row-start-2">
                    <CalendarDays className="size-3.5" />
                    {dueLabel(t.deadlineAt)}
                  </span>
                  <div className="grid gap-2 text-xs tabular-nums">
                    <div className="flex flex-wrap items-center justify-between gap-1">
                      <span>
                        已完成 {t.completed}/{t.total} 人
                      </span>
                      <strong>{rate(t)}%</strong>
                    </div>
                    <ProgressMeter value={rate(t)} label={t.title + "完成率"} />
                  </div>
                  <div className="flex items-center justify-end gap-1">
                    <Button
                      variant="outline"
                      className="max-md:flex-1"
                      aria-label={"查看 " + t.title}
                      onClick={view}
                    >
                      查看详情
                    </Button>
                    {!t.revokedAt && (
                      <DropdownMenu>
                        <DropdownMenuTrigger
                          aria-label={t.title + "的更多操作"}
                          render={
                            <Button
                              size="icon"
                              variant="ghost"
                              className="max-md:w-11"
                            />
                          }
                        >
                          <Ellipsis />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuGroup>
                            <DropdownMenuItem
                              onClick={() =>
                                setAction({ mode: "add", task: t })
                              }
                            >
                              <UserPlus />
                              补充学员
                            </DropdownMenuItem>
                            <DropdownMenuItem
                              onClick={() =>
                                setAction({ mode: "edit", task: t })
                              }
                            >
                              <Pencil />
                              编辑指派
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem
                              variant="destructive"
                              onClick={() => revoke(t)}
                            >
                              <Ban />
                              撤销指派
                            </DropdownMenuItem>
                          </DropdownMenuGroup>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    )}
                  </div>
                </li>
              )
            })}
          </ul>
          {!!list.total && (
            <DashboardTableSummary>
              <Pager paging={list} compact />
            </DashboardTableSummary>
          )}
        </>
      )}
      {action &&
        (action.mode === "view" && selected ? (
          <Roster task={selected} close={close} changed={list.reload} />
        ) : (
          <AssignmentForm
            task={selected}
            add={action.mode === "add"}
            close={close}
            saved={list.reload}
          />
        ))}
    </DashboardPage>
  )
}

"use client"

import { useEffect, useState } from "react"
import { format } from "date-fns"
import { Users, UserPlus } from "lucide-react"
import { errorMessage, request } from "@/api/client"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { Field, FieldLabel } from "@/components/ui/field"
import { OptionCombobox } from "@/components/option-combobox"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { toast } from "@/components/ui/toast"
import { getAllPages, write } from "@/features/exams/api"
import { emptyAudience, useAudienceSources } from "@/features/practices/api"
import { AudiencePicker } from "@/features/practices/audience"
import { coursesURL, type Course } from "./api"
import { assignmentsURL, type Assignment } from "./assignment"

type Preview = {
  names: string[]
  total: number
  completed: number
  existing: number
}
type Props = {
  course?: Course
  task?: Assignment
  add?: boolean
  nested?: boolean
  close: () => void
  saved: () => void
}

export function AssignmentForm({
  course,
  task,
  add = false,
  nested = false,
  close,
  saved,
}: Props) {
  const edit = !!task && !add
  const directory = useAudienceSources(!edit, "assignment")
  const [options, setOptions] = useState<Course[]>([])
  const [courseId, setCourseId] = useState(task?.courseId || course?.id || 0)
  const [title, setTitle] = useState(task?.title ?? course?.title ?? "")
  const [description, setDescription] = useState(task?.description ?? "")
  const original = task?.deadlineAt
    ? format(new Date(task.deadlineAt), "yyyy-MM-dd'T'HH:mm")
    : ""
  const [end, setEnd] = useState(original)
  const [audience, setAudience] = useState(() => ({
    ...emptyAudience(),
    includeDescendants: true,
  }))
  const [pick, setPick] = useState(false)
  const [preview, setPreview] = useState<Preview>()
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)
  const selected = audience.departments.length + audience.users.length
  const canPreview = !edit && !!courseId && (audience.all || !!selected)
  useEffect(() => {
    if (task || course) return
    let active = true
    getAllPages<Course>(coursesURL + "?status=listed")
      .then((rows) => {
        if (active) setOptions(rows)
      })
      .catch((e) => {
        if (active) setError(errorMessage(e, "课程读取失败"))
      })
    return () => {
      active = false
    }
  }, [course, task])
  useEffect(() => {
    if (!canPreview) return
    const controller = new AbortController()
    request<Preview>(
      assignmentsURL + "/preview" + (task ? "?id=" + task.id : ""),
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ courseId, audience }),
        signal: controller.signal,
      }
    )
      .then((v) => {
        if (!controller.signal.aborted) setPreview(v)
      })
      .catch((e) => {
        if (!controller.signal.aborted)
          setError(errorMessage(e, "人数预览失败，请重新选择"))
      })
    return () => controller.abort()
  }, [audience, canPreview, courseId, task])
  function select(next: typeof audience) {
    setAudience(next)
    setPreview(undefined)
    setError("")
  }
  async function save() {
    if (busy) return
    setBusy(true)
    setError("")
    try {
      const deadlineAt =
        end === original
          ? (task?.deadlineAt ?? null)
          : end
            ? new Date(end).toISOString()
            : null
      const path = task
        ? assignmentsURL + "/" + task.id + (add ? "/members" : "")
        : assignmentsURL
      await write(
        path,
        { title, courseId, description, deadlineAt, audience },
        edit ? "put" : "post"
      )
      toast.add({
        type: "success",
        title: edit ? "指派已更新" : add ? "名单已更新" : "已指派学习",
      })
      saved()
      close()
    } catch (e) {
      setError(errorMessage(e, "保存失败，请重试"))
    } finally {
      setBusy(false)
    }
  }
  const label = add ? "补充学员" : edit ? "编辑指派" : "指派学习"
  const names = directory.sources && [
    ...directory.sources.departments
      .filter((d) => audience.departments.includes(d.id))
      .map((d) => d.name),
    ...directory.sources.people
      .filter((u) => audience.users.includes(u.id))
      .map((u) => u.name),
  ]
  return (
    <ProjectDialog
      open
      title={label}
      backdropProps={nested ? nestedDialogBackdrop : undefined}
      onOpenChange={(v) => {
        if (!v && !busy) close()
      }}
      headerClassName="border-b"
      footerClassName="flex-row justify-end max-md:[&_button]:min-h-11"
      footer={
        <>
          <Button variant="outline" disabled={busy} onClick={close}>
            取消
          </Button>
          <Button
            onClick={save}
            disabled={
              busy ||
              !courseId ||
              !title.trim() ||
              (!edit && (!canPreview || !preview?.total))
            }
          >
            {busy
              ? "正在保存…"
              : edit
                ? "保存修改"
                : add
                  ? "确认添加"
                  : "确认指派"}
          </Button>
        </>
      }
    >
      <div className="grid min-w-0 gap-5 py-1 text-sm max-md:[&_button]:min-h-11 max-md:[&_input]:h-11">
        {add ? (
          <p className="font-medium wrap-anywhere">{task?.title}</p>
        ) : (
          <>
            <Field>
              <FieldLabel htmlFor="assigned-course">课程</FieldLabel>
              {task || course ? (
                <p className="wrap-anywhere">
                  {task?.courseTitle ?? course?.title}
                </p>
              ) : (
                <OptionCombobox
                  id="assigned-course"
                  options={options.map((c) => ({
                    label: c.title,
                    value: String(c.id),
                  }))}
                  placeholder="选择已上架课程"
                  searchPlaceholder="搜索课程"
                  value={courseId ? String(courseId) : ""}
                  onChange={(v) => {
                    if (Number(v) === courseId) return
                    const next = options.find((c) => c.id === Number(v))
                    if (
                      !title.trim() ||
                      title === options.find((c) => c.id === courseId)?.title
                    )
                      setTitle(next?.title ?? "")
                    setCourseId(Number(v))
                    setPreview(undefined)
                    setError("")
                  }}
                />
              )}
            </Field>
            <Field>
              <FieldLabel htmlFor="assignment-title">任务名称</FieldLabel>
              <Input
                id="assignment-title"
                value={title}
                maxLength={200}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="默认使用课程名称"
              />
            </Field>
          </>
        )}
        {!edit && (
          <div className="grid gap-2">
            <div className="flex items-center justify-between gap-2">
              <span className="font-medium">指派范围</span>
              <span className="text-xs text-muted-foreground">
                按确认时的人员生成固定名单
              </span>
            </div>
            <div className="flex flex-wrap gap-2">
              <Button
                variant="outline"
                className="aria-pressed:border-primary aria-pressed:bg-primary/5 aria-pressed:text-primary"
                aria-pressed={audience.all}
                onClick={() =>
                  select({
                    ...emptyAudience(),
                    all: true,
                    includeDescendants: true,
                  })
                }
              >
                <Users />
                全部人员
              </Button>
              <Button
                variant="outline"
                className="aria-pressed:border-primary aria-pressed:bg-primary/5 aria-pressed:text-primary"
                aria-pressed={!!selected}
                onClick={() => setPick(true)}
                disabled={!directory.sources}
              >
                <UserPlus />
                {selected ? "调整部门和人员" : "选择部门和人员"}
              </Button>
            </div>
            {directory.error && (
              <ReadError error={directory.error} retry={directory.reload} />
            )}
            {pick && directory.sources && (
              <AudiencePicker
                audience={{ ...audience, all: false }}
                sources={directory.sources}
                searchAccounts
                includeDescendants={audience.includeDescendants}
                close={() => setPick(false)}
                confirm={(value, include) => {
                  select({ ...value, includeDescendants: !!include })
                  setPick(false)
                }}
              />
            )}
            {selected > 0 && (
              <span className="text-xs leading-5 wrap-anywhere text-muted-foreground">
                {names?.slice(0, 5).join("、")}
                {selected > 5 ? " 等 " + selected + " 项" : ""}
                {audience.departments.length > 0 && audience.includeDescendants
                  ? "（含下级部门）"
                  : ""}
              </span>
            )}
            {canPreview && (
              <div
                role="status"
                className="rounded-md bg-muted/60 px-3 py-2.5 text-xs leading-5"
              >
                {preview ? (
                  <>
                    <span className="font-medium text-foreground">
                      预计{add ? "新增" : "指派"} {preview.total} 人
                    </span>{" "}
                    · 已完成 {preview.completed} 人
                    {preview.existing > 0 && (
                      <span className="inline-block">
                        {" "}
                        · 已在名单中 {preview.existing} 人
                      </span>
                    )}
                    {preview.total > 0 && (
                      <details className="mt-1">
                        <summary className="cursor-pointer text-primary">
                          查看{add ? "新增" : ""}名单
                        </summary>
                        <p className="mt-1 max-h-24 overflow-auto wrap-anywhere text-muted-foreground">
                          {preview.names.join("、")}
                        </p>
                      </details>
                    )}
                  </>
                ) : error ? (
                  "暂时无法统计"
                ) : (
                  "正在统计…"
                )}
              </div>
            )}
          </div>
        )}
        {!add && (
          <>
            <Field>
              <FieldLabel htmlFor="assignment-deadline">
                截止时间
                <span className="text-xs font-normal text-muted-foreground">
                  {original ? "仅可延期" : "留空长期有效"}
                </span>
              </FieldLabel>
              <Input
                id="assignment-deadline"
                type="datetime-local"
                min={original || undefined}
                value={end}
                onChange={(e) => setEnd(e.target.value)}
              />
            </Field>
            <Field>
              <FieldLabel htmlFor="assignment-notes">
                学习要求
                <span className="text-xs font-normal text-muted-foreground">
                  选填
                </span>
              </FieldLabel>
              <Textarea
                id="assignment-notes"
                rows={3}
                maxLength={1000}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="填写学员需要了解的学习要求"
              />
            </Field>
          </>
        )}
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
      </div>
    </ProjectDialog>
  )
}

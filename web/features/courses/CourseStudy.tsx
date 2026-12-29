import { LessonKind } from "@/src/generated/enums"
import { notifyLearningChange } from "@/features/portal/use-learning-refresh"
import { useEffect, useRef, useState } from "react"
import Link from "next/link"
import { ArrowRight, CheckCircle2, Clock3 } from "lucide-react"
import { cn } from "@/lib/utils"
import { FinalExamAction } from "./FinalExamAction"
import { ProgressMeter } from "./LearningProgress"
import { errorMessage, request } from "@/api/client"
import { Button } from "@/components/ui/button"
import type { CourseDetail, Lesson, Study } from "./api"

function clockTime(seconds: number) {
  const parts = [Math.floor(seconds / 60) % 60, seconds % 60]
  if (seconds >= 3600) parts.unshift(Math.floor(seconds / 3600))
  return parts.map((n) => String(n).padStart(2, "0")).join(":")
}

export function StudyBar({
  finalExam,
  path,
  lesson,
  required,
  ready,
  next,
  onRefresh,
  onGo,
}: {
  finalExam?: CourseDetail["finalExam"]
  path: string
  lesson: Lesson
  required?: number
  ready: boolean
  next?: number
  onRefresh: (data: CourseDetail) => void
  onGo: (id: number) => void
}) {
  const [seconds, setSeconds] = useState(lesson.studySeconds ?? 0)
  const [busy, setBusy] = useState(true)
  const [error, setError] = useState("")
  const retry = useRef<() => void>(null)
  const finish = useRef<() => void>(null)
  const url = path + "/chapters/" + lesson.id
  const done = !!lesson.completedAt
  useEffect(() => {
    if (!ready) return
    let disposed = false,
      opened = false,
      sending = false,
      completed = false,
      active = !document.hidden
    let last = Date.now(),
      activity = last,
      pending = 0,
      credited = lesson.studySeconds ?? 0
    function collect() {
      const now = Date.now()
      if (active)
        pending += Math.max(0, Math.min(now, activity + 300000) - last)
      last = now
    }
    function interact() {
      collect()
      activity = Date.now()
    }
    async function send(complete = false) {
      collect()
      const delta = Math.min(30, Math.floor(pending / 1000))
      if (!opened || sending || (!delta && !complete && !completed)) return
      sending = true
      if (!disposed) setBusy(true)
      try {
        if (!completed) {
          const result = await request<Study>(url + "/study", {
            method: "POST",
            keepalive: true,
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              baseSeconds: credited,
              seconds: delta,
              complete,
            }),
          })
          pending -= delta * 1000
          credited = result.studySeconds ?? 0
          completed = !!result.completedAt && !done
          if (completed) {
            notifyLearningChange(path)
            notifyLearningChange("/courses")
          }
          if (disposed) return
          setSeconds(credited + Math.floor(pending / 1000))
        }
        if (completed) {
          const data = await request<CourseDetail>(path, {})
          if (disposed) return
          onRefresh(data)
          const target = data.lessons.find((l) => !l.completedAt && !l.locked)
          if (complete && target) onGo(target.id)
        }
        if (!disposed) {
          retry.current = null
          setError("")
        }
      } catch (e) {
        if (!disposed) {
          retry.current = () => void send(complete)
          setError(
            errorMessage(e, completed ? "刷新课程失败" : "学习进度保存失败")
          )
        }
      } finally {
        sending = false
        if (!disposed) setBusy(false)
      }
    }
    function hide() {
      collect()
      active = false
      if (!retry.current) void send()
    }
    function reconnect() {
      if (opened && active) retry.current?.()
    }
    function visibility() {
      if (document.hidden) hide()
      else {
        active = true
        last = activity = Date.now()
        if (navigator.onLine) reconnect()
      }
    }
    async function open() {
      setBusy(true)
      try {
        if (lesson.kind !== LessonKind.Scorm)
          await request(url + "/open", { method: "POST" })
        if (disposed) return
        retry.current = null
        opened = true
        last = activity = Date.now()
        setBusy(false)
        finish.current = () => void send(true)
        setError("")
        if (required && credited >= required && !done) void send(true)
      } catch (e) {
        if (disposed) return
        retry.current = open
        setBusy(false)
        setError(errorMessage(e, "无法记录学习进度"))
      }
    }
    void open()
    const timer = setInterval(() => {
      if (!opened || !active) return
      collect()
      const elapsed = credited + Math.floor(pending / 1000)
      if (!sending) setSeconds(elapsed)
      if (retry.current) return
      if (pending >= 30000 || (required && !done && elapsed >= required))
        void send()
    }, 1000)
    const events = [
      "scorm-activity",
      "pointerdown",
      "pointermove",
      "keydown",
      "scroll",
      "wheel",
      "touchstart",
    ]
    for (const event of events) window.addEventListener(event, interact, true)
    document.addEventListener("visibilitychange", visibility)
    window.addEventListener("pagehide", hide)
    window.addEventListener("online", reconnect)
    return () => {
      disposed = true
      retry.current = null
      finish.current = null
      clearInterval(timer)
      for (const event of events)
        window.removeEventListener(event, interact, true)
      document.removeEventListener("visibilitychange", visibility)
      window.removeEventListener("pagehide", hide)
      window.removeEventListener("online", reconnect)
      hide()
    }
  }, [
    path,
    url,
    ready,
    done,
    lesson.studySeconds,
    lesson.kind,
    required,
    onRefresh,
    onGo,
  ])
  return (
    <div
      className={cn(
        "flex shrink-0 flex-wrap items-center justify-between gap-3 border-t bg-background py-3 text-sm md:py-4",
        lesson.kind !== LessonKind.Text ? "px-4 md:px-8" : "mt-6"
      )}
    >
      <div
        className={cn(
          "grid min-w-0 flex-1 gap-2",
          required && !done && "basis-48"
        )}
      >
        <div
          className={cn(
            "flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground tabular-nums",
            done && "text-success"
          )}
        >
          {done ? (
            <CheckCircle2 className="size-4" aria-hidden />
          ) : (
            <Clock3 className="size-4" aria-hidden />
          )}
          <span>
            {done
              ? next
                ? "本章已完成"
                : finalExam && finalExam.state !== "passed"
                  ? "课程内容已学完"
                  : "课程已完成"
              : "已学习"}
          </span>
          <span className="font-medium text-foreground">
            {clockTime(seconds)}
          </span>
          {required && !done && <span>/ {clockTime(required)}</span>}
        </div>
        {required && !done && (
          <ProgressMeter
            value={Math.min(100, (seconds / required) * 100)}
            label="本章学习时长进度"
          />
        )}
      </div>
      {error ? (
        <button
          className="min-h-11 text-destructive md:min-h-9"
          disabled={busy}
          onClick={() => retry.current?.()}
        >
          {error} · {busy ? "重试中…" : "重试"}
        </button>
      ) : done ? (
        next ? (
          <Button className="learner-submit h-9" onClick={() => onGo(next)}>
            下一章
            <ArrowRight />
          </Button>
        ) : finalExam && finalExam.state !== "passed" ? (
          <FinalExamAction exam={finalExam} />
        ) : (
          <Link
            className="inline-flex min-h-11 items-center font-medium text-(--learner-accent) hover:underline md:min-h-9"
            href="/learn/courses?tab=mine"
          >
            返回我的课程
          </Link>
        )
      ) : lesson.kind === LessonKind.Scorm ? (
        <span className="text-xs text-muted-foreground">
          {lesson.scormRule === "passed"
            ? "课件考核通过后自动完成"
            : "学完课件后自动完成"}
        </span>
      ) : required ? (
        <span className="text-xs text-muted-foreground tabular-nums">
          {seconds >= required
            ? "正在确认完成…"
            : "还需学习 " + clockTime(required - seconds)}
        </span>
      ) : (
        <Button
          className="learner-submit h-9"
          disabled={!ready || busy}
          onClick={() => finish.current?.()}
        >
          {next ? "完成本章并继续" : "完成本章"}
          {next && <ArrowRight />}
        </Button>
      )}
    </div>
  )
}

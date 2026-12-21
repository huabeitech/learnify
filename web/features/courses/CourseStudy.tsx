import { useEffect, useRef, useState } from "react"
import Link from "next/link"
import { errorMessage, request } from "@/api/client"
import { Button } from "@/components/ui/button"
import type { CourseDetail, Lesson, Progress, Study } from "./api"

export function duration(seconds = 0) {
  const m = Math.floor(seconds / 60)
  return (m ? m + " 分 " : "") + (seconds % 60) + " 秒"
}

export function ProgressSummary({ data }: { data: Progress }) {
  const value = Math.floor(data.progress ?? 0)
  return (
    <div className="grid gap-2 text-xs text-muted-foreground">
      <span>
        {data.completedAt ? "已完成" : data.startedAt ? "学习中" : "未开始"} ·{" "}
        {data.completedChapterCount}/{data.chapterCount} 章 · {value}% ·{" "}
        {duration(data.studySeconds)}
      </span>
      <progress
        className="h-1.5 w-full overflow-hidden rounded-full accent-primary"
        aria-label="课程学习进度"
        max={100}
        value={value}
      />
    </div>
  )
}

export function StudyBar({
  path,
  lesson,
  required,
  ready,
  next,
  onRefresh,
  onGo,
}: {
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
  const [retry, setRetry] = useState(0)
  const finish = useRef<() => void>(null)
  const url = path + "/chapters/" + lesson.id
  const done = !!lesson.completedAt
  useEffect(() => {
    if (!ready) return
    let disposed = false,
      opened = false,
      sending = false,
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
      if (!opened || sending || (!delta && !complete)) return
      sending = true
      pending -= delta * 1000
      if (!disposed) setBusy(true)
      try {
        const result = await request<Study>(url + "/study", {
          method: "POST",
          keepalive: true,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ seconds: delta, complete }),
        })
        if (disposed) return
        credited = result.studySeconds ?? 0
        setSeconds(credited)
        if (result.completedAt && !done) {
          const data = await request<CourseDetail>(path, {})
          if (disposed) return
          onRefresh(data)
          const target = data.lessons.find((l) => !l.completedAt && !l.locked)
          if (complete && target) onGo(target.id)
        }
        if (!disposed) setError("")
      } catch (e) {
        if (!disposed) setError(errorMessage(e, "学习进度保存失败"))
      } finally {
        sending = false
        if (!disposed) setBusy(false)
      }
    }
    function hide() {
      collect()
      active = false
      void send()
    }
    function visibility() {
      if (document.hidden) hide()
      else {
        active = true
        last = activity = Date.now()
      }
    }
    void request(url + "/open", { method: "POST" })
      .then(() => {
        if (disposed) return
        opened = true
        last = activity = Date.now()
        setBusy(false)
        finish.current = () => void send(true)
        setError("")
        if (required && credited >= required && !done) void send(true)
      })
      .catch((e) => {
        if (!disposed) setError(errorMessage(e, "无法记录学习进度"))
      })
    const timer = setInterval(() => {
      if (!opened || !active) return
      collect()
      const elapsed = credited + Math.floor(pending / 1000)
      if (!sending) setSeconds(elapsed)
      if (pending >= 30000 || (required && !done && elapsed >= required))
        void send()
    }, 1000)
    const events = [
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
    return () => {
      disposed = true
      finish.current = null
      clearInterval(timer)
      for (const event of events)
        window.removeEventListener(event, interact, true)
      document.removeEventListener("visibilitychange", visibility)
      window.removeEventListener("pagehide", hide)
      hide()
    }
  }, [
    path,
    url,
    ready,
    done,
    lesson.studySeconds,
    required,
    onRefresh,
    onGo,
    retry,
  ])
  return (
    <div className="flex shrink-0 flex-wrap items-center justify-between gap-2 border-t bg-background px-4 py-3 text-sm">
      <span className="text-muted-foreground">
        {done ? (next ? "✓ 本章已完成" : "✓ 课程已完成") : "已学习"} ·{" "}
        {duration(seconds)}
        {required && !done ? " / " + duration(required) : ""}
      </span>
      {error ? (
        <button
          className="text-destructive"
          onClick={() => {
            setBusy(true)
            setRetry((n) => n + 1)
          }}
        >
          {error} · 重试
        </button>
      ) : done ? (
        next ? (
          <Button onClick={() => onGo(next)}>下一章</Button>
        ) : (
          <Link className="text-primary" href="/learn/courses?tab=mine">
            返回我的课程
          </Link>
        )
      ) : required ? (
        <span>还需学习 {duration(Math.max(0, required - seconds))}</span>
      ) : (
        <Button disabled={!ready || busy} onClick={() => finish.current?.()}>
          {next ? "完成本章并继续" : "完成本章"}
        </Button>
      )}
    </div>
  )
}

"use client"

import { useEffect, useEffectEvent, useState } from "react"
import Image from "next/image"
import { QuestionKind, QuestionKindLabels } from "@/src/generated/enums"
import { ChevronRight, Sparkles, Clock3 } from "lucide-react"
import { getAccessToken, request } from "@/api/client"

type Step = {
  id: number
  at: string
  code: string
  attempt: number
  count?: number
  draft?: string[]
  thumbnail?: string
  kinds?: Partial<Record<QuestionKind, number>>
  targets?: Partial<Record<QuestionKind, number>>
}
type Batch = {
  interrupted?: boolean
  task: number
  cursor: number
  started: string
  status: string
  events?: Step[]
  more: boolean
}
type Feed = {
  interrupted?: boolean
  active: boolean
  path: string
  started: string
  events: Step[]
  offline: boolean
}

export function useActivity(
  path: string,
  active: boolean,
  refresh: () => void
) {
  const finished = useEffectEvent(refresh)
  const [feed, set] = useState<Feed>()
  useEffect(() => {
    if (!path) return
    const controller = new AbortController()
    const { signal } = controller
    let task = 0,
      after = 0,
      events: Step[] = [],
      ended = false,
      timer: ReturnType<typeof setTimeout>
    const accept = (batch: Batch) => {
      if (signal.aborted || !batch.task) return
      if (
        active &&
        !batch.more &&
        ["succeeded", "failed", "cancelled"].includes(batch.status)
      ) {
        ended = true
        finished()
      }
      if (batch.task !== task) {
        task = batch.task
        events = []
      }
      after = batch.cursor
      events = events.concat(batch.events ?? [])
      set({
        active,
        events,
        path,
        started: batch.started,
        offline: false,
        interrupted: batch.interrupted,
      })
    }
    async function read(stream: boolean) {
      const url =
        path +
        "?activity=" +
        (stream ? "stream" : "snapshot") +
        "&task=" +
        task +
        "&after=" +
        after
      try {
        if (stream) {
          const res = await fetch("/api/v1/org" + url, {
            headers: { Authorization: "Bearer " + getAccessToken() },
            redirect: "error",
            signal: AbortSignal.any([signal, AbortSignal.timeout(22000)]),
            cache: "no-store",
          })
          if (
            !res.ok ||
            !res.body ||
            !res.headers.get("Content-Type")?.startsWith("text/event-stream")
          )
            throw Error()
          const reader = res.body
            .pipeThrough(new TextDecoderStream())
            .getReader()
          let buffer = ""
          for (;;) {
            const { done, value } = await reader.read()
            if (done) break
            buffer += value
            const lines = buffer.split("\n")
            buffer = lines.pop()!
            for (const line of lines)
              if (line.startsWith("data: ")) accept(JSON.parse(line.slice(6)))
          }
        } else {
          const batch = await request<Batch>(url, { signal })
          accept(batch)
          if (batch.more && !signal.aborted) {
            timer = setTimeout(() => void read(false), 0)
            return
          }
        }
        if (active && !ended && !signal.aborted)
          timer = setTimeout(() => void read(true), stream ? 350 : 1800)
      } catch {
        if (signal.aborted) return
        if (!stream)
          set((previous) =>
            previous?.path === path
              ? { ...previous, offline: true }
              : { active, path, started: "", events: [], offline: true }
          )
        if (active && !ended)
          timer = setTimeout(() => void read(false), stream ? 100 : 2500)
      }
    }
    void read(active)
    return () => {
      controller.abort()
      clearTimeout(timer)
    }
  }, [path, active])
  return feed?.path === path && feed.active === active ? feed : undefined
}

const labels: Record<string, string> = {
  queued: "等待 AI 接手",
  running: "开始处理",
  reading: "正在读取资料",
  planning: "正在分析需求",
  model: "正在生成内容",
  response: "正在接收模型输出",
  received: "已收到模型回复",
  checking: "正在校验作品",
  repair: "正在根据检查结果修复",
  retry: "模型暂未响应，准备重试",
  start_browser_test: "正在试学桌面端和手机端",
  verified: "试学通过",
  tool_error: "操作未完成",
  succeeded: "处理完成",
  cancelled: "已停止",
  failed: "处理失败",
  start_read_file: "正在阅读文件",
  read_file: "已读取文件",
  start_list_files: "正在查看资料清单",
  list_files: "已查看资料清单",
  start_read_image: "正在查看图片",
  read_image: "已查看图片",
  start_generate_image: "正在生成插图",
  generate_image: "已生成插图",
  start_write_file: "正在写入内容",
  write_file: "已写入内容",
  start_edit_file: "正在调整内容",
  edit_file: "已调整内容",
}
function describe(step: Step) {
  const n = step.count ?? 0
  switch (step.code) {
    case "response":
      return "正在接收模型输出 · " + (n / 1024).toFixed(1) + " KB"
    case "planning":
      return n ? "正在分析资料 · " + n + " 页" : labels.planning
    case "questions":
      return "已写入 " + n + " 道题目草稿"
    case "sections":
      return "已提取 " + n + " 个课件标题"
    case "images":
      return "当前共 " + n + " 张图片"
    case "verified":
      return "已通过 " + n + " 步试学"
    case "running":
      return step.attempt > 1
        ? "第 " + step.attempt + " 次执行"
        : labels.running
    default:
      return labels[step.code]
  }
}
function duration(ms: number) {
  const seconds = Math.max(0, Math.floor(ms / 1000))
  return [Math.floor(seconds / 60), seconds % 60]
    .map((n) => String(n).padStart(2, "0"))
    .join(":")
}
function Elapsed({ start }: { start: number }) {
  const [now, tick] = useState(() => Date.now())
  useEffect(() => {
    const timer = setInterval(() => tick(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  return (
    <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
      {duration(now - start)}
    </span>
  )
}
export function AgentActivity({
  feed,
  active,
  fallback,
}: {
  feed?: Feed
  active?: boolean
  fallback?: string
}) {
  const [all, expand] = useState(false)
  const steps = feed?.events.filter((s) => describe(s)) ?? []
  const last = steps.at(-1)
  if (!active && !last) return null
  const start = Date.parse(feed?.started ?? "")
  const history = steps
    .slice(0, -1)
    .filter(
      (s, i) =>
        !(
          s.code.startsWith("start_") && s.code.slice(6) === steps[i + 1]?.code
        ) &&
        s.code !== steps[i + 1]?.code &&
        !(s.code === "model" && steps[i + 1]?.code === "received")
    )
  const pictures = steps.filter((s) => s.thumbnail)
  const label =
    feed?.offline && active
      ? "进度连接中断，正在重连"
      : feed?.interrupted && active
        ? "执行暂时中断，等待恢复"
        : last
          ? describe(last)
          : fallback
  return (
    <details
      key={String(active)}
      open={!!active}
      className="group/activity min-w-0 text-sm"
    >
      <summary className="flex w-fit max-w-full cursor-pointer list-none items-center gap-2 py-1 focus-visible:outline-ring [&::-webkit-details-marker]:hidden">
        <Sparkles
          aria-hidden
          className={
            "size-4 shrink-0 text-primary " +
            (active ? "motion-safe:animate-pulse" : "")
          }
        />
        <span role="status" className="font-medium text-foreground">
          {active ? label : "处理过程"}
        </span>
        {Number.isFinite(start) &&
          (active ? (
            <Elapsed start={start} />
          ) : (
            last && (
              <span className="text-xs text-muted-foreground tabular-nums">
                {duration(Date.parse(last.at) - start)}
              </span>
            )
          ))}
        <ChevronRight className="size-3.5 shrink-0 text-muted-foreground group-open/activity:rotate-90 motion-safe:transition-transform" />
      </summary>
      {pictures.length > 0 && (
        <div className="flex flex-wrap gap-2 py-2">
          {pictures.map((s, i) => (
            <Image
              unoptimized
              key={s.id}
              alt={"教学插图草稿 " + (i + 1)}
              src={"data:image/jpeg;base64," + s.thumbnail}
              width={80}
              height={80}
              className="size-20 rounded-md border object-contain"
            />
          ))}
        </div>
      )}
      {history.length > 0 && (
        <div className="mt-2 ml-2 border-l pl-4 text-[13px] text-muted-foreground">
          {history.length > 3 && (
            <button
              type="button"
              aria-expanded={all}
              className="mb-1 text-primary hover:underline max-md:min-h-11"
              onClick={() => expand(!all)}
            >
              {all ? "收起早期动态" : "查看全部 " + history.length + " 条动态"}
            </button>
          )}
          {(all ? history : history.slice(-3)).map((s) => (
            <div
              key={s.id}
              className="relative flex items-baseline gap-3 py-1 motion-safe:animate-in motion-safe:fade-in"
            >
              <span className="absolute top-3 -left-[19px] size-[5px] rounded-full bg-muted-foreground/60" />
              <time className="text-xs tabular-nums">
                {duration(Date.parse(s.at) - start)}
              </time>
              <span>{describe(s)}</span>
            </div>
          ))}
        </div>
      )}
    </details>
  )
}
export function draftStep(feed?: Feed) {
  return feed?.events.findLast(
    (e) => e.code === "sections" || e.code === "questions"
  )
}
export function LiveDraft({ step }: { step: Step }) {
  return (
    <section className="min-h-0 flex-1 overflow-auto p-5 text-sm">
      <h3 className="flex items-center gap-2 font-medium">
        <Clock3 className="size-4 text-primary" />
        {step.code === "questions" ? "题目草稿" : "课件目录草稿"} · {step.count}
      </h3>
      <p className="mt-1 text-xs text-muted-foreground">
        正在制作，完成校验后可预览正式内容
        {(step.count ?? 0) > 50 ? "，仅展示前 50 项" : ""}
      </p>
      {step.kinds && (
        <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
          {Object.values(QuestionKind).map((k) =>
            step.kinds?.[k] || step.targets?.[k] ? (
              <span key={k}>
                {QuestionKindLabels[k]} {step.kinds?.[k] ?? 0}
                {step.targets?.[k] ? " / " + step.targets[k] : ""}
              </span>
            ) : null
          )}
        </div>
      )}
      <ol className="mt-4 list-decimal divide-y pl-5 marker:text-muted-foreground">
        {step.draft?.map((s, i) => (
          <li
            key={i}
            className="py-3 pl-1 leading-relaxed wrap-anywhere motion-safe:animate-in motion-safe:fade-in"
          >
            {s}
          </li>
        ))}
      </ol>
    </section>
  )
}

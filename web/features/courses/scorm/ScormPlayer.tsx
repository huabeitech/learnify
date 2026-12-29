import { ScormPackageStatus } from "@/src/generated/enums"
import {
  useImperativeHandle,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
  type RefObject,
} from "react"
import { Maximize, RefreshCw } from "lucide-react"
import { Button } from "@/components/ui/button"
import { request, errorMessage, ApiError } from "@/api/client"
import { notifyLearningChange } from "@/features/portal/use-learning-refresh"
import type { CourseDetail, Lesson, Study } from "../api"
import { packages } from "../api"

type Launch = {
  url: string
  item: string
  session: string
  data?: unknown
  revision: number
  review: boolean
}
type Flush = () => Promise<boolean>
export function ScormPlayer({
  lesson,
  path,
  flush,
  onReady,
  onRefresh,
}: {
  lesson: Lesson
  path?: string
  flush: RefObject<Flush | null>
  onReady: (id: number) => void
  onRefresh: (value: CourseDetail) => void
}) {
  const pkg = lesson.scorm
  const flushRef = useRef<Flush | null>(null)
  useImperativeHandle(
    flush,
    () => () => flushRef.current?.() ?? Promise.resolve(true),
    []
  )
  const box = useRef<HTMLDivElement>(null)
  const frame = useRef<HTMLIFrameElement>(null)
  const [current, setCurrent] = useState("")
  const [target, setTarget] = useState("")
  const [attempt, setAttempt] = useState(0)
  const [status, setStatus] = useState("正在打开课件…")
  const [failed, setFailed] = useState(false)
  const [pending, setPending] = useState(false)
  const [score, setScore] = useState("")
  const ready = useEffectEvent(() => onReady(lesson.id))
  const refresh = useEffectEvent(async () => {
    if (path && !lesson.completedAt) {
      notifyLearningChange(path)
      notifyLearningChange("/courses")
      onRefresh(await request<CourseDetail>(path, {}))
    }
  })
  const base = path + "/chapters/" + lesson.id
  const packageId = pkg?.id
  const available = pkg?.status === ScormPackageStatus.Ready
  useEffect(() => {
    if (!packageId || !available) return
    const player = frame.current!
    let disposed = false,
      channel: MessagePort | undefined,
      active: Launch | undefined,
      queued: unknown,
      sending: unknown,
      saving: Promise<boolean> | undefined,
      ack: (() => void) | undefined
    let retry: ReturnType<typeof setTimeout> | undefined
    const timeout = setTimeout(
      () => fail("课件启动超时，请检查课件域名或兼容性"),
      30000
    )
    function fail(message: string) {
      if (disposed) return
      clearTimeout(timeout)
      setStatus(message)
      setFailed(true)
    }
    async function drain() {
      const session = active!
      while (sending || queued) {
        if (!sending) {
          sending = queued
          queued = undefined
        }
        setStatus("正在保存…")
        try {
          const result = await request<Study>(base + "/scorm/progress", {
            method: "PUT",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              session: session.session,
              revision: session.revision,
              data: sending,
            }),
          })
          session.revision++
          sending = undefined
          if (!disposed) {
            setStatus("已保存")
            setPending(false)
            if (result.completedAt)
              void refresh().catch(() =>
                setStatus("已保存，请刷新查看学习进度")
              )
          }
        } catch (e) {
          if (disposed) return false
          if (e instanceof ApiError && e.status === 409) {
            fail(e.message)
            return false
          }
          setStatus(errorMessage(e, "进度保存失败"))
          setPending(true)
          clearTimeout(retry)
          retry = setTimeout(() => void save(), 5000)
          return false
        }
      }
      return true
    }
    function save(): Promise<boolean> {
      if (!saving && (sending || queued))
        saving = drain().finally(() => {
          saving = undefined
        })
      return saving ?? Promise.resolve(true)
    }
    async function flushNow() {
      if (!channel || !path || active?.review) return true
      const confirmed = await new Promise<boolean>((resolve) => {
        const timer = setTimeout(() => resolve(false), 2000)
        ack = () => {
          clearTimeout(timer)
          resolve(true)
        }
        channel?.postMessage("flush")
      })
      if (!confirmed) {
        setStatus("课件暂未响应，请重试")
        return false
      }
      return save()
    }
    function connect(e: MessageEvent) {
      if (
        !active ||
        e.source !== player.contentWindow ||
        e.origin !== new URL(active.url).origin ||
        e.data !== "scorm-ready" ||
        channel
      )
        return
      const { port1, port2 } = new MessageChannel()
      channel = port1
      const session = active
      channel.onmessage = ({ data: message }) => {
        if (disposed || !message) return
        switch (message.type) {
          case "started":
            clearTimeout(timeout)
            setStatus(
              !path ? "预览不记录进度" : session.review ? "复习模式" : "学习中"
            )
            ready()
            break
          case "activity":
            window.dispatchEvent(new Event("scorm-activity"))
            break
          case "flushed":
            ack?.()
            break
          case "snapshot": {
            const cmi = message.data?.cmi
            if (!path || session.review || !cmi) return
            const score = (cmi.core ?? cmi).score
            if (score?.raw !== "" && Number.isFinite(Number(score?.raw)))
              setScore("成绩 " + score.raw + (score.max ? "/" + score.max : ""))
            queued = message.data
            void save()
            break
          }
        }
      }
      player.contentWindow?.postMessage(
        {
          snapshot: active.data,
          review: active.review,
          learner: path?.split("/").pop() ?? "preview",
        },
        e.origin,
        [port2]
      )
    }
    async function launch() {
      setFailed(false)
      setStatus("正在打开课件…")
      setPending(false)
      setScore("")

      if (disposed) return
      const result = await request<Launch>(
        path ? base + "/scorm/launch" : packages + "/" + packageId + "/preview",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            packageId,
            item: target,
            origin: window.location.origin,
          }),
        }
      )
      if (disposed) return
      if (new URL(result.url).hostname === location.hostname) {
        fail("课件必须使用独立域名")
        return
      }
      if (path) await request(base + "/open", { method: "POST" })
      if (disposed) return
      active = result
      setCurrent(result.item)
      player.src = result.url
    }
    flushRef.current = flushNow
    window.addEventListener("message", connect)
    const hide = () => {
      void flushNow()
    }
    window.addEventListener("pagehide", hide)
    void launch().catch((e) => fail(errorMessage(e, "课件加载失败")))
    return () => {
      disposed = true
      clearTimeout(timeout)
      clearTimeout(retry)
      channel?.close()
      flushRef.current = null
      window.removeEventListener("message", connect)
      window.removeEventListener("pagehide", hide)
    }
  }, [available, packageId, base, path, target, attempt])
  const items = pkg?.items ?? []
  const index = items.findIndex((i) => i.id === current)
  async function change(id: string) {
    if (await flushRef.current?.()) {
      setTarget(id)
      setAttempt((n) => n + 1)
    }
  }
  if (!available)
    return (
      <p className="m-auto p-5 text-sm">
        {pkg?.error ?? (pkg ? "请等待课件处理完成" : "尚未添加课件")}
      </p>
    )
  return (
    <div ref={box} className="flex min-h-0 flex-1 flex-col bg-background">
      <div className="flex flex-wrap items-center gap-2 border-b px-3 py-1 text-sm">
        {items.length > 1 && (
          <>
            <select
              aria-label="学习单元"
              value={current}
              onChange={(e) => void change(e.target.value)}
              className="h-10 max-w-full min-w-0 flex-1 basis-44 rounded-md border bg-background px-2"
            >
              {items.map((v, i) => (
                <option key={v.id} value={v.id}>
                  {i + 1}/{items.length} · {v.title}
                </option>
              ))}
            </select>
            <Button
              variant="ghost"
              disabled={index <= 0}
              onClick={() => change(items[index - 1].id)}
            >
              上一单元
            </Button>
            <Button
              variant="ghost"
              disabled={index < 0 || index === items.length - 1}
              onClick={() => change(items[index + 1].id)}
            >
              下一单元
            </Button>
          </>
        )}
        <span
          className={
            failed || pending ? "text-destructive" : "text-muted-foreground"
          }
          role="status"
        >
          {status}
        </span>
        {score && <span>{score}</span>}
        {failed || pending ? (
          <Button
            variant="outline"
            onClick={() =>
              failed ? setAttempt((n) => n + 1) : void flushRef.current?.()
            }
          >
            <RefreshCw />
            重试
          </Button>
        ) : null}
        <Button
          variant="ghost"
          className="ml-auto h-11 md:h-9"
          onClick={() =>
            document.fullscreenElement
              ? document.exitFullscreen()
              : box.current?.requestFullscreen?.()
          }
        >
          <Maximize />
          全屏
        </Button>
      </div>
      <iframe
        key={attempt}
        ref={frame}
        title="SCORM 课件"
        className="min-h-0 w-full flex-1 border-0"
        sandbox="allow-scripts allow-same-origin allow-modals"
        referrerPolicy="no-referrer"
        allowFullScreen
      />
    </div>
  )
}

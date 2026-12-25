import { useEffect, useState, useRef } from "react"
import {
  RotateCw,
  Maximize2,
  Minimize2,
  Monitor,
  Smartphone,
  ChevronDown,
  Download,
  LoaderCircle,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { cn } from "@/lib/utils"
import { errorMessage } from "@/api/client"
import { busy, post, type RecordItem } from "./data"

function Player({
  id,
  revision,
  draftId,
}: {
  id: number
  revision: number
  draftId?: number
}) {
  const [doc, setDoc] = useState("")
  const [error, setError] = useState("")
  const [attempt, retry] = useState(0)
  const frame = useRef<HTMLIFrameElement>(null)
  useEffect(() => {
    const controller = new AbortController()
    void post<string>(
      "/" + id + "/preview",
      { revision, draftId },
      "POST",
      controller.signal
    )
      .then((html) => {
        if (!controller.signal.aborted) setDoc(html)
      })
      .catch((err) => {
        if (!controller.signal.aborted)
          setError(errorMessage(err, "预览加载失败"))
      })
    function receive(ev: MessageEvent) {
      if (
        ev.source === frame.current?.contentWindow &&
        ev.origin === "null" &&
        ev.data?.type === "error"
      )
        setError("课件运行出错，请重试或告诉 AI 需要修复的位置。")
    }
    window.addEventListener("message", receive)
    return () => {
      controller.abort()
      window.removeEventListener("message", receive)
    }
  }, [id, revision, draftId, attempt])
  if (error)
    return (
      <div className="m-auto p-4 text-center">
        {error}{" "}
        <Button
          variant="outline"
          size="sm"
          onClick={() => {
            setDoc("")
            setError("")
            retry((v) => v + 1)
          }}
        >
          重试
        </Button>
      </div>
    )
  if (!doc)
    return (
      <LoaderCircle
        aria-label="正在加载预览"
        className="m-auto size-5 animate-spin text-muted-foreground"
      />
    )
  return (
    <iframe
      title="课件预览"
      className="size-full border-0 bg-white"
      ref={frame}
      referrerPolicy="no-referrer"
      sandbox="allow-scripts"
      srcDoc={doc}
    />
  )
}

type Props = {
  record: RecordItem
  revision: number
  view: (v: number) => void
  lock: boolean
  publish: (download: boolean) => void
  publishing?: "download" | "create"
  choosing: boolean
}
export function Preview({
  record,
  revision,
  view,
  lock,
  publish,
  publishing,
  choosing,
}: Props) {
  const [phone, setPhone] = useState(false)
  const [wide, expand] = useState(false)
  const [refresh, reload] = useState(0)
  const draftId = revision === 0 ? record.draftId : undefined
  const current = !!revision && revision === record.revision
  const disabled = lock || busy(record)
  const issue = draftId ? record.draftIssue : current ? record.issue : undefined
  const title = draftId
    ? record.draftTitle
    : current
      ? record.courseTitle
      : "历史版本 V" + revision
  useEffect(() => {
    function escape(event: KeyboardEvent) {
      if (event.key === "Escape") expand(false)
    }
    if (wide) window.addEventListener("keydown", escape)
    return () => window.removeEventListener("keydown", escape)
  }, [wide])
  return (
    <section
      className={cn(
        "flex min-h-0 min-w-0 flex-1 flex-col bg-background",
        wide && "fixed inset-0 z-50"
      )}
    >
      <div className="flex h-12 shrink-0 items-center gap-1 border-b px-3">
        <h2
          className="mr-auto line-clamp-2 min-w-0 text-sm leading-tight font-medium wrap-anywhere"
          title={title}
        >
          {title}
        </h2>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant="ghost"
                size="sm"
                disabled={disabled}
                className="gap-1 px-1.5 text-xs text-muted-foreground max-md:h-11"
                aria-label="版本历史"
              />
            }
          >
            {draftId ? "草稿" : "V" + revision}
            <ChevronDown className="size-3.5" />
          </DropdownMenuTrigger>
          <DropdownMenuContent
            align="end"
            className="max-h-80 max-w-72 overflow-y-auto"
          >
            {record.draftId && (
              <DropdownMenuItem onClick={() => view(0)}>
                草稿 · {record.draftTitle}
              </DropdownMenuItem>
            )}
            {record.turns
              ?.filter((t) => t.revision > 0)
              .reverse()
              .map((t) => (
                <DropdownMenuItem
                  key={t.revision}
                  title={t.prompt || t.reply}
                  onClick={() => view(t.revision)}
                >
                  <span className="shrink-0">
                    V{t.revision}
                    {t.revision === record.revision ? " · 当前" : ""}
                  </span>
                  <span className="truncate">{t.prompt || t.reply}</span>
                </DropdownMenuItem>
              ))}
          </DropdownMenuContent>
        </DropdownMenu>
        <Button
          size="icon"
          variant="ghost"
          className="hidden size-8 @min-[800px]:flex"
          aria-label={phone ? "桌面预览" : "手机预览"}
          title={phone ? "桌面预览" : "手机预览"}
          onClick={() => setPhone(!phone)}
        >
          {phone ? <Monitor /> : <Smartphone />}
        </Button>
        <Button
          size="icon"
          variant="ghost"
          className="size-8 max-md:size-11"
          title="重置预览"
          aria-label="重置预览"
          onClick={() => reload((v) => v + 1)}
        >
          <RotateCw />
        </Button>
        <Button
          size="icon"
          variant="ghost"
          className="hidden size-8 @min-[800px]:flex"
          aria-label={wide ? "退出全屏" : "全屏预览"}
          title={wide ? "退出全屏" : "全屏预览"}
          onClick={() => expand(!wide)}
        >
          {wide ? <Minimize2 /> : <Maximize2 />}
        </Button>
        {current && (
          <>
            <Button
              size="icon"
              variant="ghost"
              className="size-8 max-md:size-11"
              disabled={disabled || !!issue}
              aria-label="下载 SCORM"
              title="下载 SCORM"
              onClick={() => publish(true)}
            >
              {publishing === "download" ? (
                <LoaderCircle className="animate-spin" />
              ) : (
                <Download />
              )}
            </Button>
            <Button
              size="sm"
              className="ml-1 max-md:h-11"
              disabled={disabled || !!issue}
              onClick={() => {
                expand(false)
                publish(false)
              }}
            >
              {publishing === "create" && (
                <LoaderCircle className="animate-spin" />
              )}
              {choosing ? "选用课件" : "创建课程"}
            </Button>
          </>
        )}
      </div>
      {issue && (
        <p
          role="status"
          className="shrink-0 border-b bg-muted/40 px-3 py-2 text-sm wrap-anywhere"
        >
          {issue}。通过试学后可导出或创建课程。
        </p>
      )}
      {!current && !draftId && (
        <div className="flex shrink-0 flex-wrap items-center gap-1 border-b bg-muted/30 px-3 py-1">
          <span className="mr-auto text-xs">
            正在查看 V{revision}，可在对话中要求恢复或修改。
          </span>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => view(record.revision)}
          >
            返回当前
          </Button>
        </div>
      )}
      <div className="flex min-h-0 flex-1 bg-muted/50">
        <div
          className={cn(
            "mx-auto flex min-w-0 flex-1 bg-background",
            phone && "max-w-[390px] border-x"
          )}
        >
          <Player
            key={[record.id, revision, draftId, refresh].join("-")}
            id={record.id}
            revision={revision}
            draftId={draftId}
          />
        </div>
      </div>
    </section>
  )
}

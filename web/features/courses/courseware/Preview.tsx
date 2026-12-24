import { useEffect, useState, useRef } from "react"
import {
  Presentation,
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
  proposalId,
}: {
  id: number
  revision: number
  proposalId?: number
}) {
  const [doc, setDoc] = useState("")
  const [error, setError] = useState("")
  const [attempt, retry] = useState(0)
  const frame = useRef<HTMLIFrameElement>(null)
  useEffect(() => {
    const controller = new AbortController()
    void post<string>(
      "/" + id + "/preview",
      { revision, proposalId },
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
  }, [id, revision, proposalId, attempt])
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
  record?: RecordItem
  original: boolean
  setOriginal: (v: boolean) => void
  snapshot?: number
  view: (v: number) => void
  decide: (accept: boolean) => void
  restore: () => void
  lock: boolean
  publish: (download: boolean) => void
  choosing: boolean
}
export function Preview({
  record,
  original,
  setOriginal,
  snapshot,
  view,
  decide,
  restore,
  lock,
  publish,
  choosing,
}: Props) {
  const [phone, setPhone] = useState(false)
  const [wide, expand] = useState(false)
  const [refresh, reload] = useState(0)
  const ready = !!record?.revision && !record.legacy
  const revision = snapshot ?? record?.revision ?? 0
  const proposal = record?.proposal
  const proposalId = original ? undefined : proposal?.id
  const pending = record && busy(record)
  const disabled = lock || pending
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
          className="mr-auto min-w-0 truncate font-medium"
          title={record?.courseTitle}
        >
          {ready ? record.courseTitle : "课件预览"}
        </h2>
        {ready && (
          <>
            {!proposal && (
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
                  V{revision}
                  <ChevronDown className="size-3.5" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="max-w-72">
                  {record.turns
                    ?.filter((t) => t.revision > 0)
                    .reverse()
                    .map((t) => (
                      <DropdownMenuItem
                        key={t.revision}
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
            )}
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
              title="重新试学"
              aria-label="重新试学"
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
            {!snapshot && !proposal && (
              <>
                <Button
                  size="icon"
                  variant="ghost"
                  className="size-8 max-md:size-11"
                  disabled={disabled}
                  aria-label="下载 SCORM"
                  title="下载 SCORM"
                  onClick={() => publish(true)}
                >
                  <Download />
                </Button>
                <Button
                  size="sm"
                  className="ml-1 max-md:h-11"
                  disabled={disabled}
                  onClick={() => {
                    expand(false)
                    publish(false)
                  }}
                >
                  {lock && <LoaderCircle className="animate-spin" />}
                  {choosing ? "选用课件" : "创建课程"}
                </Button>
              </>
            )}
          </>
        )}
      </div>
      {proposal && (
        <div className="flex shrink-0 flex-wrap items-center gap-1 border-b bg-muted/35 px-3 py-2">
          <div className="mr-auto flex gap-0.5 rounded-md bg-muted p-0.5">
            {[true, false].map((v) => (
              <Button
                key={String(v)}
                variant="ghost"
                size="sm"
                className={cn(
                  "h-7 text-xs max-md:h-11",
                  original === v && "bg-background shadow-xs"
                )}
                aria-pressed={original === v}
                onClick={() => setOriginal(v)}
              >
                {v ? "原稿" : "修改后"}
              </Button>
            ))}
          </div>
          <Button
            size="sm"
            variant="ghost"
            disabled={lock}
            onClick={() => decide(false)}
          >
            放弃
          </Button>
          <Button
            size="sm"
            className="max-md:h-11"
            disabled={lock}
            onClick={() => decide(true)}
          >
            采用修改
          </Button>
        </div>
      )}
      {snapshot && record && (
        <div className="flex shrink-0 flex-wrap items-center gap-1 border-b bg-muted/30 px-3 py-2">
          <span className="mr-auto text-xs">历史版本 V{snapshot}</span>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => view(record.revision)}
          >
            返回当前
          </Button>
          <Button size="sm" disabled={disabled} onClick={restore}>
            恢复此版本
          </Button>
        </div>
      )}
      {ready ? (
        <div className="flex min-h-0 flex-1 bg-muted/50">
          <div
            className={cn(
              "mx-auto flex min-w-0 flex-1 bg-background",
              phone && "max-w-[390px] border-x"
            )}
          >
            <Player
              key={[record.id, revision, proposalId, refresh].join("-")}
              id={record.id}
              revision={revision}
              proposalId={proposalId}
            />
          </div>
        </div>
      ) : (
        <div className="grid min-h-0 flex-1 place-content-center justify-items-center gap-3 bg-muted/25 px-4 text-center text-muted-foreground">
          {pending ? (
            <LoaderCircle className="size-7 animate-spin" />
          ) : (
            <Presentation className="size-9 stroke-[1.3] opacity-60" />
          )}
          <p>
            {record?.legacy
              ? "旧版源稿不支持预览"
              : pending
                ? record.activity
                : "生成后，课件会显示在这里"}
          </p>
        </div>
      )}
    </section>
  )
}

import { useEffect, useEffectEvent, useRef, useState } from "react"
import { createPortal } from "react-dom"
import {
  ArrowLeft,
  Scan,
  Smartphone,
  Maximize,
  Minimize,
  Download,
  PencilLine,
  RotateCcw,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { errorMessage } from "@/api/client"
import { cn } from "@/lib/utils"
import { post, type Content, type Scene } from "./data"
import { preparePackage } from "./data"
import type { Draft, Apply } from "./Workbench"

import { ThemePicker } from "./ThemePicker"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
type Props = {
  id: number
  content: Content
  revision: number
  currentRevision: number
  draft: Draft
  patch: (v: Partial<Draft>) => void
  snapshot: boolean
  editing: boolean
  pending: boolean
  apply: Apply
  focus: (v: string) => void
  edit: (v?: Content) => void
  back: () => void
  closeSnapshot: () => void
  reload: () => void
  run: (fn: () => Promise<void>) => Promise<void>
  repair: (message: string) => void
}
export function Preview({
  id,
  content,
  revision,
  currentRevision,
  draft,
  patch,
  snapshot,
  editing,
  pending,
  apply,
  focus,
  edit,
  back,
  closeSnapshot,
  reload,
  run,
  repair,
}: Props) {
  const [mobile, resize] = useState(false)
  const [expanded, expand] = useState(false)
  const [selecting, select] = useState(false)
  const [generation, restart] = useState(0)
  const [doc, render] = useState<{
    html: string
    source: Content
    name: string
    key: number
  }>()
  const [issue, report] = useState("")
  const [passed, pass] = useState(false)
  const main = useRef<HTMLIFrameElement>(null)
  const small = useRef<HTMLIFrameElement>(null)
  const wide = useRef<HTMLIFrameElement>(null)
  const initial = useEffectEvent(() =>
    !snapshot && !editing && revision === draft.revision && draft.state
      ? "state:" + draft.state
      : ""
  )
  useEffect(() => {
    const controller = new AbortController()
    const timer = setTimeout(
      async () => {
        try {
          const html = await post<string>(
            "/" + id + "/preview",
            { content },
            "POST",
            controller.signal
          )
          if (controller.signal.aborted) return
          const name = initial()
          render((prev) => ({
            html,
            source: content,
            key: (prev?.key ?? 0) + 1,
            name,
          }))
          pass(false)
          report("")
          select(false)
        } catch (e) {
          if (!controller.signal.aborted) {
            report(errorMessage(e, "无法预览"))
            pass(false)
          }
        }
      },
      editing ? 450 : 0
    )
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [id, content, editing, generation])

  useEffect(() => {
    main.current?.contentWindow?.postMessage({ select: selecting }, "*")
  }, [selecting])
  const receive = useEffectEvent(
    (type: string, value: unknown, live: boolean) => {
      if (type === "error" && typeof value === "string") {
        report(value)
      } else if (live && type === "focus" && typeof value === "string") {
        select(false)
        focus(value)
        back()
        expand(false)
      } else if (live && type === "state" && !snapshot && !editing)
        patch({ state: JSON.stringify(value), revision })
    }
  )
  useEffect(() => {
    if (!doc) return
    const checked = new Set<MessageEventSource>()
    const guard = setTimeout(
      () => report((prev) => prev || "试学超时，请重新试学"),
      20000
    )
    function message(e: MessageEvent) {
      if (e.origin !== "null" || !e.source) return
      const live = e.source === main.current?.contentWindow
      if (
        !live &&
        e.source !== small.current?.contentWindow &&
        e.source !== wide.current?.contentWindow
      )
        return
      if (!live && e.data?.type === "checked") {
        checked.add(e.source)
        if (checked.size === 2) {
          clearTimeout(guard)
          pass(true)
        }
      } else receive(e.data?.type, e.data?.value, live)
    }
    window.addEventListener("message", message)
    return () => {
      clearTimeout(guard)
      window.removeEventListener("message", message)
    }
  }, [doc])
  useEffect(() => {
    function esc(e: KeyboardEvent) {
      if (e.key === "Escape") expand(false)
    }
    window.addEventListener("keydown", esc)
    return () => window.removeEventListener("keydown", esc)
  }, [])
  const locked = pending || !revision
  const valid = passed && !issue && doc?.source === content

  const action = (download: boolean) =>
    run(async () => {
      const pkg = await preparePackage(id, revision, download, content.title)
      if (!download) await apply(pkg, true, content)
    })
  const reset = () => {
    patch({ state: undefined })
    restart((v) => v + 1)
  }
  function icon(
    label: string,
    Icon: typeof Scan,
    click: () => void,
    active = false
  ) {
    return (
      <Button
        variant={active ? "secondary" : "ghost"}
        size="icon"
        title={label}
        aria-label={label}
        aria-pressed={active}
        onClick={click}
      >
        <Icon />
      </Button>
    )
  }
  return (
    <div
      className={cn(
        "flex min-h-0 flex-1 flex-col bg-background",
        expanded && "fixed inset-0 z-50"
      )}
    >
      <div className="flex min-h-14 shrink-0 flex-wrap items-center gap-0.5 border-b px-2 py-1 max-sm:justify-center">
        {!expanded && (
          <Button
            variant="ghost"
            size="icon"
            aria-label="返回对话"
            onClick={back}
            className="return-chat"
          >
            <ArrowLeft />
          </Button>
        )}
        <span
          className={cn(
            "mr-auto flex items-center gap-1 px-1 text-xs max-sm:flex-1",
            issue ? "text-destructive" : "text-muted-foreground"
          )}
          title={"课件预览 · 版本 " + revision}
        >
          <span
            className={cn(
              "size-2 rounded-xs",
              issue
                ? "bg-destructive"
                : valid
                  ? "bg-emerald-500"
                  : "animate-pulse bg-primary"
            )}
          />
          {revision ? "V" + revision + " · " : "草稿 · "}
          {pending && !revision
            ? "初稿验证中"
            : issue
              ? "试学失败"
              : valid
                ? "试学通过"
                : "试学中…"}
        </span>
        {snapshot ? (
          <>
            <Button variant="outline" onClick={closeSnapshot}>
              返回当前
            </Button>
            <Button
              disabled={locked || revision === currentRevision || !valid}
              onClick={() =>
                run(async () => {
                  await post(
                    "/" + id,
                    { revision: currentRevision, restore: revision },
                    "PUT"
                  )
                  closeSnapshot()
                  reload()
                })
              }
            >
              恢复此版本
            </Button>
          </>
        ) : editing ? (
          <>
            <Button variant="outline" onClick={() => edit()}>
              取消编辑
            </Button>
            <Button
              disabled={locked || !valid}
              onClick={() =>
                run(async () => {
                  await post("/" + id, { revision, content }, "PUT")
                  edit()
                  reload()
                })
              }
            >
              保存版本
            </Button>
          </>
        ) : (
          <>
            <div className="flex items-center gap-0.5 max-sm:order-last max-sm:w-full max-sm:justify-around max-sm:border-t max-sm:pt-1">
              {!locked &&
                icon("选中元素修改", Scan, () => select(!selecting), selecting)}
              {!locked &&
                icon("编辑任务与主题", PencilLine, () => {
                  select(false)
                  edit(content)
                })}
              <div className="mx-1 h-4 w-px bg-border" />
              {icon("手机预览", Smartphone, () => resize(!mobile), mobile)}
              {icon("重新试学", RotateCcw, reset)}
              {icon(
                expanded ? "退出全屏" : "全屏预览",
                expanded ? Minimize : Maximize,
                () => expand(!expanded)
              )}
              <Button
                size="icon"
                variant="ghost"
                className="mr-1"
                disabled={locked || !valid}
                aria-label="下载 SCORM"
                title="下载 SCORM"
                onClick={() => action(true)}
              >
                <Download />
              </Button>
            </div>
            <Button
              size="sm"
              disabled={locked || !valid}
              onClick={() => action(false)}
            >
              使用课件
            </Button>
          </>
        )}
      </div>
      {editing && <EditScenes content={content} edit={edit} />}
      {issue && !pending && (
        <div
          className="flex max-h-40 flex-wrap items-center gap-2 overflow-auto bg-destructive/5 px-3 py-2 text-xs wrap-anywhere text-destructive"
          role="alert"
        >
          <div className="min-w-36 flex-1">{issue}</div>
          {!pending && !editing && !snapshot && !!revision && (
            <div className="ml-auto flex gap-1">
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  expand(false)
                  repair(issue)
                }}
              >
                一键修复
              </Button>
              <Button
                size="sm"
                variant="outline"
                onClick={() => {
                  focus("试学失败：" + issue)
                  back()
                  expand(false)
                }}
              >
                带入对话
              </Button>
            </div>
          )}
        </div>
      )}
      {selecting && (
        <div className="bg-primary/10 p-2 text-center text-xs">
          点击预览中的元素，然后在对话中描述修改要求
        </div>
      )}
      {doc && (
        <div
          key={doc.key}
          className="flex min-h-0 flex-1 justify-center bg-muted"
        >
          <iframe
            title="课件预览"
            className={cn("h-full w-full bg-white", mobile && "max-w-[390px]")}
            sandbox="allow-scripts"
            ref={main}
            name={doc.name}
            srcDoc={doc.html}
          />
          {createPortal(
            <div
              aria-hidden
              inert
              className="pointer-events-none fixed top-0 -left-[5000px] opacity-0"
            >
              {[390, 1180].map((width) => (
                <iframe
                  key={width}
                  title={width + "px 试学"}
                  style={{ width, height: 760, maxWidth: "none" }}
                  ref={width === 390 ? small : wide}
                  sandbox="allow-scripts"
                  name="check"
                  srcDoc={doc.html}
                />
              ))}
            </div>,
            document.body
          )}
        </div>
      )}
    </div>
  )
}

function EditScenes({
  content,
  edit,
}: {
  content: Content
  edit: (c: Content) => void
}) {
  const [index, setIndex] = useState(0)
  const scene = content.scenes[index]
  function update(changes: Partial<Scene>) {
    edit({
      ...content,
      scenes: content.scenes.map((t, i) =>
        i === index ? { ...t, ...changes } : t
      ),
    })
  }
  return (
    <div className="grid h-[45%] min-h-32 shrink-0 grid-cols-1 gap-3 overflow-auto border-b p-3 text-sm">
      <ThemePicker
        auto={false}
        value={content.theme}
        onChange={(theme) => theme && edit({ ...content, theme })}
      />
      <label>
        课件名称
        <Input
          value={content.title}
          maxLength={100}
          onChange={(e) => edit({ ...content, title: e.target.value })}
        />
      </label>
      <label>
        学习目标
        <Textarea
          value={content.subtitle}
          maxLength={300}
          onChange={(e) => edit({ ...content, subtitle: e.target.value })}
        />
      </label>
      <div className="flex flex-wrap gap-1">
        {content.scenes.map((_, i) => (
          <Button
            size="sm"
            key={i}
            variant={index === i ? "secondary" : "ghost"}
            onClick={() => setIndex(i)}
          >
            任务 {i + 1}
          </Button>
        ))}
      </div>
      <label>
        任务标题
        <Input
          value={scene.title}
          maxLength={80}
          onChange={(e) => update({ title: e.target.value })}
        />
      </label>
      <label>
        情境说明
        <Textarea
          value={scene.intro}
          maxLength={360}
          onChange={(e) => update({ intro: e.target.value })}
        />
      </label>
      {scene.items.map((t, i) => (
        <div key={i} className="grid gap-2 rounded-md border p-2">
          {(["label", "answer", "other", "detail"] as const).map((k) =>
            t[k] === undefined ? null : (
              <label key={k}>
                {i + 1} ·{" "}
                {
                  {
                    label: "内容",
                    answer: "正确回应、目标或归类",
                    other: "干扰项",
                    detail: "反馈说明",
                  }[k]
                }
                <Textarea
                  value={t[k]}
                  maxLength={k === "detail" ? 360 : 160}
                  onChange={(e) =>
                    update({
                      items: scene.items.map((item, j) =>
                        j === i ? { ...item, [k]: e.target.value } : item
                      ),
                    })
                  }
                />
              </label>
            )
          )}
        </div>
      ))}
    </div>
  )
}

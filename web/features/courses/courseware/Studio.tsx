import { SplitPanel } from "@/components/split-panel"
import { Preview } from "./Preview"
import { useCallback, useEffect, useRef, useState } from "react"
import {
  ChevronLeft,
  Download,
  Eye,
  History,
  Plus,
  Save,
  Sparkles,
} from "lucide-react"
import { request, requestDownload, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { dialog } from "@/components/dialog"
import { cn } from "@/lib/utils"
import { packages, type ScormPackage } from "../api"
import { base, busy, post, quiz, type Content, type RecordItem } from "./data"
import { Generate } from "./Generate"
import { PageFields } from "./PageFields"

type Props = {
  title: string
  pkg?: ScormPackage
  disabled: boolean
  apply: (
    pkg: ScormPackage,
    graded: boolean,
    content: Content
  ) => void | Promise<void>
}
export function CoursewareLauncher(props: Props) {
  const [mode, setMode] = useState<"new" | "history" | "edit">()
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button
        type="button"
        disabled={props.disabled}
        onClick={() => setMode("new")}
      >
        <Sparkles />
        AI 生成课件
      </Button>
      {props.pkg?.coursewareId && (
        <Button type="button" variant="outline" onClick={() => setMode("edit")}>
          编辑源课件
        </Button>
      )}
      <Button
        type="button"
        variant="ghost"
        disabled={props.disabled}
        onClick={() => setMode("history")}
      >
        <History />
        生成记录
      </Button>
      {mode && (
        <Studio {...props} mode={mode} close={() => setMode(undefined)} />
      )}
    </div>
  )
}
export function Studio({
  title,
  pkg,
  apply,
  close,
  mode: initialMode,
}: Props & { mode: string; close: () => void }) {
  const [mode, setMode] = useState(initialMode)
  const [history, setHistory] = useState<RecordItem[]>([])
  const [record, setRecord] = useState<RecordItem>()
  const [content, setContent] = useState<Content>()
  const [index, setIndex] = useState(-1)
  const [preview, setPreview] = useState(false)
  const [working, setWorking] = useState(false)
  const [error, setError] = useState("")
  const [dirty, setDirty] = useState(false)
  const [manual, setManual] = useState(false)
  const [phone, setPhone] = useState(false)
  const [prompt, setPrompt] = useState("")
  const [sent, setSent] = useState("")
  const [snapshot, setSnapshot] = useState<{
    revision: number
    content: Content
  }>()
  const [jump, setJump] = useState<number>()
  const [excerpt, setExcerpt] = useState("")
  const [versions, setVersions] = useState(false)
  const pageStrip = useRef<HTMLElement>(null)
  useEffect(() => {
    pageStrip.current?.children[index + 1]?.scrollIntoView({
      block: "nearest",
      inline: "nearest",
    })
  }, [index])
  const scroll = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (scroll.current) scroll.current.scrollTop = scroll.current.scrollHeight
  }, [record, sent, manual, versions])
  const navigate = useCallback((n: number) => {
    setIndex(n)
    setJump(n + 1)
    setExcerpt("")
  }, [])

  const lock = useRef(false)
  const initial = mode === "edit" ? pkg?.coursewareId : undefined
  const pending = record && busy(record)
  const edit = record && content
  function run(fn: () => Promise<void>) {
    if (lock.current) return
    lock.current = true
    setWorking(true)
    setError("")
    void fn()
      .catch((e) => setError(errorMessage(e, "操作失败，请重试")))
      .finally(() => {
        lock.current = false
        setWorking(false)
      })
  }
  const before = useRef<Content | undefined>(undefined)
  const setCurrentRow = useCallback(
    (row: RecordItem) => {
      setRecord(row)
      setContent((current) =>
        busy(row) &&
        current &&
        (row.revision > 0 || current.pages.length === row.content?.pages.length)
          ? current
          : row.content
      )
      if (!busy(row)) setSent("")
      if (row.content && !busy(row)) {
        const next = row.content
        const old = before.current
        before.current = undefined
        if (old) {
          const changes = next.pages.flatMap((page, i) =>
            JSON.stringify(page) !==
            JSON.stringify(old.pages.find((p) => p.id === page.id))
              ? [i]
              : []
          )
          if (changes.length === 1) navigate(changes[0])
          else
            setIndex((i) =>
              i < 0
                ? -1
                : next.pages.findIndex((p) => p.id === old.pages[i]?.id)
            )
        } else setIndex((i) => Math.min(i, next.pages.length - 1))
      }
      setDirty(false)
      setError("")
    },
    [navigate]
  )
  async function load(id: number) {
    const row = await request<RecordItem>(base + "/" + id, {})
    setCurrentRow(row)
  }
  useEffect(() => {
    let closed = false
    if (mode === "new") return
    const load = initial
      ? request<RecordItem>(base + "/" + initial, {}).then((row) => {
          if (!closed) setCurrentRow(row)
        })
      : request<RecordItem[]>(base, {}).then((rows) => {
          if (!closed) setHistory(rows)
        })
    load.catch((e) => {
      if (!closed) setError(errorMessage(e, "加载失败"))
    })
    return () => {
      closed = true
    }
  }, [mode, initial, setCurrentRow])
  const id = record?.id
  useEffect(() => {
    if (!pending || !id) return
    let closed = false
    let timer: ReturnType<typeof setTimeout>
    const poll = async () => {
      try {
        const row = await request<RecordItem>(base + "/" + id, {})
        if (closed) return
        if (!lock.current) setCurrentRow(row)
        if (!busy(row) && !lock.current) return
      } catch (e) {
        if (!closed) setError(errorMessage(e, "读取进度失败，稍后自动重试"))
      }
      if (!closed) timer = setTimeout(poll, 2000)
    }
    timer = setTimeout(poll, 1200)
    return () => {
      closed = true
      clearTimeout(timer)
    }
  }, [id, pending, setCurrentRow])
  function update(v: Partial<Content>) {
    setContent((c) => c && { ...c, ...v })
    setDirty(true)
    setError("")
  }
  async function save() {
    if (!record || !content) throw Error("没有可保存的课件")
    if (!dirty) return record.revision
    await post("/" + id, { revision: record.revision, content }, "PUT")
    const revision = record.revision + 1
    setRecord({
      ...record,
      revision,
      turns: [
        ...(record.turns ?? []),
        { prompt: "", reply: "已保存编辑", revision },
      ],
      status: "ready",
      title: content.title,
      content,
    })
    setDirty(false)
    return revision
  }
  async function pack(download: boolean) {
    if (!content) return
    const revision = await save()
    let value = await post<ScormPackage>("/" + id + "/package", { revision })
    for (
      let n = 0;
      n < 90 && ["pending", "processing"].includes(value.status);
      n++
    ) {
      await new Promise((resolve) => setTimeout(resolve, 1000))
      value = await request<ScormPackage>(packages + "/" + value.id, {})
    }
    if (value.status !== "ready")
      throw Error(value.error || "课件仍在打包，请稍后重试")
    if (download) {
      const blob = await requestDownload(
        packages + "/" + value.id + "/source",
        90000
      )
      const a = document.createElement("a")
      a.href = URL.createObjectURL(blob)
      a.download = content.title + ".zip"
      a.click()
      setTimeout(() => URL.revokeObjectURL(a.href), 30000)
    } else {
      await apply(value, content.pages.some(quiz), content)
      close()
    }
  }
  async function dismiss() {
    if (working) return
    if (preview) {
      setPreview(false)
      return
    }
    if (
      !dirty ||
      (await dialog.confirm({
        content: "关闭将丢失未保存的课件修改。",
        confirmText: "放弃修改",
        destructive: true,
      }))
    )
      close()
  }
  const row = record
  const shown = snapshot?.content ?? content
  const frozen = working || !!pending || !!snapshot || !row?.revision
  function send() {
    if (!prompt.trim() || !row || !content || frozen) return
    run(async () => {
      const revision = await save()
      await post("/" + row.id + "/chat", {
        revision,
        instruction:
          (excerpt ? "选中文字：" + excerpt + "\n" : "") + prompt.trim(),
        page: content.pages[index]?.id ?? "cover",
        key: crypto.randomUUID(),
      })
      before.current = content
      setSent(prompt)
      setExcerpt("")
      setPrompt("")
      await load(row.id)
    })
  }

  const titleText = edit
    ? preview
      ? "预览课件"
      : content.title
    : pending
      ? "正在生成课件"
      : row
        ? "生成记录"
        : mode === "new"
          ? "AI 生成课件"
          : "生成记录"
  return (
    <ProjectDialog
      key={edit ? "edit" : "home"}
      open
      backdropProps={nestedDialogBackdrop}
      title={titleText}
      headerActions={
        !row && mode !== "edit" ? (
          <Button
            disabled={working}
            variant="ghost"
            size="sm"
            onClick={() => setMode(mode === "new" ? "history" : "new")}
          >
            <History />
            {mode === "new" ? "创作记录" : "新建对话"}
          </Button>
        ) : undefined
      }
      size="lg"
      defaultFullscreen={!!edit}
      bodyScrollable={!edit}
      bodyClassName={edit ? "flex flex-col overflow-hidden" : ""}
      headerClassName="border-b"
      onOpenChange={(open) => {
        if (!open) void dismiss()
      }}
      footerClassName="flex-row flex-wrap items-center gap-2 p-3"
      footer={
        snapshot && error ? (
          <p role="alert">{error}</p>
        ) : edit && row && content && !snapshot ? (
          <>
            {error && (
              <p className="mr-auto text-destructive" role="alert">
                {error}
              </p>
            )}
            {preview ? (
              <Button variant="outline" onClick={() => setPreview(false)}>
                <ChevronLeft />
                返回编辑
              </Button>
            ) : (
              <>
                {!error && (
                  <span className="mr-auto hidden text-xs text-muted-foreground sm:block">
                    {working
                      ? "正在处理…"
                      : dirty
                        ? "有未保存的修改"
                        : pending
                          ? row.activity
                          : "已保存 · 版本 " + row.revision}
                  </span>
                )}
                <Button
                  variant="outline"
                  aria-label="保存课件"
                  disabled={frozen || !dirty}
                  onClick={() =>
                    run(async () => {
                      await save()
                    })
                  }
                >
                  <Save />
                  <span className="hidden md:inline">保存</span>
                </Button>
                <Button
                  variant="outline"
                  aria-label="预览课件"
                  disabled={working}
                  onClick={() => setPreview(true)}
                >
                  <Eye />
                  <span className="hidden md:inline">预览</span>
                </Button>
                <Button
                  variant="outline"
                  aria-label="下载 ZIP"
                  disabled={frozen}
                  onClick={() => run(() => pack(true))}
                >
                  <Download />
                  <span className="hidden md:inline">下载 ZIP</span>
                </Button>
              </>
            )}
            <Button disabled={frozen} onClick={() => run(() => pack(false))}>
              {working ? "处理中…" : "使用课件"}
            </Button>
          </>
        ) : undefined
      }
    >
      {error && !edit && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      {!row && mode === "new" && (
        <Generate title={title} run={run} working={working} onCreated={load} />
      )}
      {!row && mode === "history" && (
        <div className="divide-y">
          {!history.length && !error && (
            <p className="py-10 text-center text-muted-foreground">
              暂无生成记录
            </p>
          )}
          {history.map((v) => (
            <button
              type="button"
              key={v.id}
              className="flex w-full items-center justify-between gap-4 rounded-md px-2 py-4 text-left hover:bg-muted"
              onClick={() => run(() => load(v.id))}
            >
              <span className="min-w-0">
                <b className="block truncate">{v.title}</b>
                <small className="text-muted-foreground">
                  {new Date(v.updatedAt).toLocaleString()}
                </small>
              </span>
              <span className="shrink-0 text-primary">
                {busy(v)
                  ? v.progress + "%"
                  : v.status === "ready"
                    ? "编辑"
                    : v.status === "cancelled"
                      ? "已取消"
                      : "生成失败"}
              </span>
            </button>
          ))}
          {!!history.length && history.length % 30 === 0 && (
            <Button
              variant="ghost"
              onClick={() =>
                run(async () => {
                  const more = await request<RecordItem[]>(
                    base + "?before=" + history.at(-1)?.id,
                    {}
                  )
                  if (!more.length) throw Error("已到最后一条")
                  setHistory([...history, ...more])
                })
              }
            >
              加载更多
            </Button>
          )}
        </div>
      )}
      {row && !edit && (
        <div className="grid gap-4 py-4">
          <b className="text-base">{row.title}</b>
          {pending && (
            <progress
              className="w-full accent-primary"
              max={100}
              value={row.progress}
            />
          )}
          <p role="status">
            {row.activity} {pending && row.progress + "%"}
          </p>
          {pending && (
            <p className="text-muted-foreground">
              关闭后仍会继续生成，可在「AI 生成课程 → 创作记录」中查看。
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            {pending && (
              <Button
                variant="outline"
                disabled={working}
                onClick={() =>
                  run(async () => {
                    await post("/" + id + "/cancel", {})
                    await load(row.id)
                  })
                }
              >
                取消生成
              </Button>
            )}
            {row.status === "failed" && (
              <Button
                disabled={working}
                onClick={() =>
                  run(async () => {
                    await post("/" + id + "/retry", {})
                    await load(row.id)
                  })
                }
              >
                重试
              </Button>
            )}
            <Button variant={pending ? "default" : "outline"} onClick={close}>
              {pending ? "后台运行" : "关闭"}
            </Button>
          </div>
        </div>
      )}
      {edit &&
        row &&
        content &&
        shown &&
        (preview ? (
          <Preview id={row.id} content={content} index={-1} />
        ) : (
          <SplitPanel
            resizeLabel="调整对话区宽度"
            minWidth={288}
            className="min-h-0 flex-1 max-[850px]:grid-rows-[minmax(0,1fr)_minmax(0,1fr)] max-[850px]:[&>div:first-child]:order-2"
            left={
              <aside className="flex min-h-0 min-w-0 flex-col max-[850px]:border-t">
                <div className="flex gap-1 border-b p-2">
                  {["对话", "历史版本", "手动编辑"].map((label, i) => (
                    <Button
                      size="sm"
                      variant={
                        (versions ? 1 : manual ? 2 : 0) === i
                          ? "secondary"
                          : "ghost"
                      }
                      key={label}
                      disabled={!!snapshot || !!pending || working}
                      onClick={() => {
                        setManual(i === 2)
                        setVersions(i === 1)
                      }}
                    >
                      {label}
                    </Button>
                  ))}
                </div>
                {manual && !pending ? (
                  <fieldset
                    disabled={frozen}
                    className="grid min-h-0 gap-3 overflow-auto p-4"
                  >
                    <PageFields
                      key={content.pages[index]?.id ?? "cover"}
                      content={content}
                      index={index}
                      update={update}
                      upload={(f) =>
                        run(async () => {
                          const ref = await request<string>(
                            base + "/" + id + "/image",
                            { method: "POST", body: f },
                            60000
                          )
                          if (index < 0) update({ cover: ref })
                          else
                            update({
                              pages: content.pages.map((v, i) =>
                                i === index ? { ...v, image: ref } : v
                              ),
                            })
                        })
                      }
                      rewrite={(instruction) =>
                        run(async () => {
                          const revision = await save()
                          await post("/" + id + "/rewrite", {
                            revision,
                            instruction,
                            page: content.pages[index].id,
                            key: crypto.randomUUID(),
                          })
                          await load(row.id)
                        })
                      }
                      remove={async () => {
                        if (
                          await dialog.confirm({
                            content: "确认删除当前页？",
                            destructive: true,
                          })
                        ) {
                          update({
                            pages: content.pages.filter((_, i) => index !== i),
                          })
                          setIndex(index - 1)
                        }
                      }}
                      move={(d) => {
                        const pages = [...content.pages]
                        const [moved] = pages.splice(index, 1)
                        pages.splice(index + d, 0, moved)
                        update({ pages })
                        setIndex(index + d)
                      }}
                    />
                  </fieldset>
                ) : (
                  <>
                    <div
                      ref={scroll}
                      className="flex-1 space-y-5 overflow-auto p-4 text-sm leading-relaxed [overflow-wrap:anywhere]"
                      aria-live="polite"
                    >
                      {row.turns?.map((turn, i) =>
                        versions ? (
                          turn.revision > 0 && (
                            <button
                              key={i}
                              disabled={working || dirty}
                              className="rounded-lg block w-full border p-3 text-left hover:bg-muted"
                              onClick={() =>
                                run(async () => {
                                  const c = await post<Content>(
                                    "/" + id + "/snapshot",
                                    { revision: turn.revision }
                                  )
                                  setSnapshot({
                                    content: c,
                                    revision: turn.revision,
                                  })
                                  navigate(-1)
                                })
                              }
                            >
                              <b>
                                版本 {turn.revision}
                                {turn.revision === row.revision
                                  ? " · 当前"
                                  : ""}
                              </b>
                              <p>{turn.prompt || turn.reply}</p>
                            </button>
                          )
                        ) : (
                          <div key={i} className="space-y-3">
                            {turn.prompt && (
                              <p className="rounded-2xl ml-auto w-fit max-w-[90%] rounded-br-sm bg-muted px-4 py-2 whitespace-pre-wrap">
                                {turn.prompt}
                              </p>
                            )}
                            <div className="flex gap-2">
                              <Sparkles className="mt-1 size-4 shrink-0 text-primary" />
                              <p className="whitespace-pre-wrap">
                                {turn.reply}
                              </p>
                            </div>
                          </div>
                        )
                      )}
                      {versions && dirty && <p>请先保存修改再查看版本。</p>}
                      {!versions &&
                        content.warnings?.map((v, i) => (
                          <p key={i} className="text-xs text-muted-foreground">
                            {v}
                          </p>
                        ))}
                      {(sent || row.prompt) && (
                        <p className="rounded-xl bg-muted p-3">
                          {sent || row.prompt}
                        </p>
                      )}
                      {pending && (
                        <div>
                          {row.activity} · {row.progress}%{" "}
                          <Button
                            variant="ghost"
                            onClick={() =>
                              run(async () => {
                                await post("/" + id + "/cancel", {})
                                await load(row.id)
                              })
                            }
                          >
                            停止
                          </Button>
                        </div>
                      )}
                      {row.status === "failed" && (
                        <div>
                          {row.activity}
                          <Button
                            variant="outline"
                            onClick={() =>
                              run(async () => {
                                await post("/" + id + "/retry", {})
                                await load(row.id)
                              })
                            }
                          >
                            重试
                          </Button>
                        </div>
                      )}
                    </div>
                    {!versions && (
                      <div className="rounded-xl m-2 border p-2 shadow-sm focus-within:border-primary md:m-4">
                        <p className="truncate text-xs text-muted-foreground">
                          {index < 0
                            ? "封面"
                            : "第 " +
                              (index + 1) +
                              " 页 · " +
                              (content.pages[index]?.title ?? "学习报告")}
                        </p>
                        {excerpt && (
                          <button
                            className="rounded block max-w-full truncate bg-muted px-2 text-xs"
                            title="移除引用"
                            onClick={() => setExcerpt("")}
                          >
                            × 引用「{excerpt}」
                          </button>
                        )}
                        <textarea
                          aria-label="发送消息"
                          maxLength={1500}
                          rows={2}
                          value={prompt}
                          onChange={(e) => setPrompt(e.target.value)}
                          onKeyDown={(e) => {
                            if (
                              e.key === "Enter" &&
                              !e.shiftKey &&
                              !e.nativeEvent.isComposing
                            ) {
                              e.preventDefault()
                              send()
                            }
                          }}
                          className="my-1 w-full resize-none bg-transparent text-sm outline-none"
                          placeholder="问我问题，或告诉我想改哪里…"
                        />
                        <div className="flex justify-end">
                          <Button
                            size="sm"
                            disabled={frozen || !prompt.trim()}
                            onClick={send}
                          >
                            发送 ↑
                          </Button>
                        </div>
                      </div>
                    )}
                  </>
                )}
              </aside>
            }
          >
            <div className="flex min-h-0 min-w-0 flex-col bg-muted/50">
              <div className="flex flex-wrap items-center gap-2 p-2">
                {snapshot ? (
                  <>
                    <span>版本 {snapshot.revision}</span>
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => {
                        setSnapshot(undefined)
                        navigate(-1)
                      }}
                    >
                      返回当前
                    </Button>
                    <Button
                      size="sm"
                      disabled={working || row.revision === snapshot.revision}
                      onClick={() =>
                        run(async () => {
                          await post(
                            "/" + id,
                            {
                              revision: row.revision,
                              restore: snapshot.revision,
                            },
                            "PUT"
                          )
                          await load(row.id)
                          setSnapshot(undefined)
                          setVersions(false)
                        })
                      }
                    >
                      恢复为新版本
                    </Button>
                  </>
                ) : (
                  <>
                    <span className="mr-auto text-xs text-muted-foreground">
                      实时预览
                    </span>
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => setPhone(!phone)}
                    >
                      {phone ? "桌面" : "手机"}
                    </Button>
                  </>
                )}
              </div>
              <div
                className={cn(
                  "mx-auto min-h-0 w-full flex-1 px-2",
                  phone && "max-w-[390px]"
                )}
              >
                <Preview
                  jump={jump}
                  onExcerpt={setExcerpt}
                  id={row.id}
                  content={shown}
                  index={index}
                  onPage={(n) => {
                    if (n !== index && n >= -1 && n < shown.pages.length) {
                      setJump(undefined)
                      setIndex(n)
                      setExcerpt("")
                    }
                  }}
                />
              </div>
              <nav
                className="flex shrink-0 gap-1 overflow-auto p-2"
                ref={pageStrip}
                aria-label="课件页面"
              >
                {["封面", ...shown.pages.map((p) => p.title)].map((v, i) => (
                  <button
                    key={i}
                    onClick={() => navigate(i - 1)}
                    title={v}
                    className={cn(
                      "max-w-40 shrink-0 truncate rounded-md border bg-background px-3 py-2 text-xs",
                      index === i - 1 &&
                        "border-primary bg-primary text-primary-foreground"
                    )}
                  >
                    {i ? i + " · " : ""}
                    {v}
                  </button>
                ))}
                {manual && !frozen && (
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={content.pages.length >= 40}
                    onClick={() => {
                      update({
                        pages: [
                          ...content.pages,
                          {
                            kind: "article",
                            id: crypto.randomUUID(),
                            text: "",
                            title: "",
                            items: [],
                          },
                        ],
                      })
                      navigate(content.pages.length)
                    }}
                  >
                    <Plus />
                    添加页面
                  </Button>
                )}
              </nav>
            </div>
          </SplitPanel>
        ))}
    </ProjectDialog>
  )
}

import { useState, type ReactNode } from "react"
import {
  MessageSquare,
  Pencil,
  Minus,
  Plus,
  Maximize2,
  Minimize2,
  FileText,
  Check,
  EyeOff,
  List,
} from "lucide-react"
import { QuestionHTML } from "@/components/question-html"
import { Button } from "@/components/ui/button"
import {
  ProjectDialog,
  nestedDialogBackdrop,
} from "@/components/project-dialog"
import { cn } from "@/lib/utils"
import { Item, Studio, labels, letter, points } from "./types"

function solution(q: Item) {
  if (q.reference) return q.reference
  if (q.blanks)
    return q.blanks
      .map((b) =>
        [b.answer, ...(b.alternatives ?? [])].filter(Boolean).join(" / ")
      )
      .join("；")
  return q.correct
    ?.map((n) => (q.kind === "true_false" ? q.options?.[n - 1] : letter(n - 1)))
    .join("、")
}

export function Paper({
  actions,
  draft,
  selection,
  select,
  ask,
  edit,
  toggle,
  readonly,
  wide,
  expand,
  locate,
}: {
  actions?: ReactNode
  draft?: Studio
  selection: string
  select: (key: string) => void
  ask: (key: string) => void
  edit: (q: Item) => void
  toggle: (q: Item) => void
  readonly: boolean
  wide: boolean
  expand: () => void
  locate: (key: string) => void
}) {
  const [answers, show] = useState(false),
    [zoom, scale] = useState(100),
    [outline, list] = useState(false)
  const items = draft?.items ?? [],
    adopted = items.filter((q) => !q.excluded)
  const pending = items.filter((q) => q.issue)
  const groups: { kind: Item["kind"]; start: number; rows: Item[] }[] = []
  items.forEach((q, i) => {
    if (groups.at(-1)?.kind !== q.kind)
      groups.push({ kind: q.kind, start: i, rows: [] })
    groups[groups.length - 1].rows.push(q)
  })
  return (
    <section className="@container/preview flex size-full min-h-0 min-w-0 flex-col bg-muted">
      <div className="flex h-12 shrink-0 items-center gap-2 border-b bg-background px-3 @max-[540px]/preview:gap-0 @max-[540px]/preview:px-1 @max-[540px]/preview:[&_button]:px-1">
        <Button
          aria-label="试题目录"
          size="icon-sm"
          variant="ghost"
          disabled={!items.length}
          onClick={() => list(true)}
        >
          <List />
        </Button>
        {["试卷预览", "答案解析"].map((t, i) => (
          <Button
            key={t}
            size="sm"
            variant={answers === !!i ? "secondary" : "ghost"}
            aria-pressed={answers === !!i}
            onClick={() => show(!!i)}
          >
            <span className="@min-[851px]/studio:@max-[430px]/preview:sr-only">
              {t}
            </span>
            <span
              aria-hidden
              className="hidden @min-[851px]/studio:@max-[430px]/preview:inline"
            >
              {i ? "解析" : "预览"}
            </span>
          </Button>
        ))}
        <div className="ml-auto hidden items-center gap-1 @max-[540px]/preview:gap-0 @min-[851px]/studio:flex">
          <Button
            size="icon-sm"
            aria-label="缩小"
            variant="ghost"
            disabled={zoom <= 70}
            onClick={() => scale(zoom - 10)}
          >
            <Minus />
          </Button>
          <Button variant="ghost" size="sm" onClick={() => scale(100)}>
            {zoom}%
          </Button>
          <Button
            size="icon-sm"
            aria-label="放大"
            variant="ghost"
            disabled={zoom >= 150}
            onClick={() => scale(zoom + 10)}
          >
            <Plus />
          </Button>
          <Button
            size="icon-sm"
            variant="ghost"
            aria-label={wide ? "退出专注" : "专注预览"}
            onClick={expand}
          >
            {wide ? <Minimize2 /> : <Maximize2 />}
          </Button>
        </div>
        {actions && (
          <div className="hidden min-w-0 @min-[851px]/studio:block">
            {actions}
          </div>
        )}
      </div>
      {!!pending.length && (
        <button
          className="bg-[var(--warning-background)] px-4 py-2 text-left text-sm text-[var(--warning-foreground)]"
          onClick={() => locate(pending[0].key)}
        >
          {pending.length} 道题待核对，点击定位
        </button>
      )}
      <div className="min-h-0 flex-1 overflow-auto p-2 sm:p-5">
        {!items.length ? (
          <div className="flex h-full flex-col items-center justify-center gap-3 text-sm text-muted-foreground">
            <FileText className="size-10 stroke-1" />
            {draft?.status === "generating"
              ? "正在生成试题…"
              : "生成后可在这里预览和修改试卷"}
          </div>
        ) : (
          <div
            className="mx-auto max-w-3xl rounded-md border bg-card px-5 py-8 leading-relaxed wrap-anywhere sm:px-10 sm:py-10"
            style={{ fontSize: (15 * zoom) / 100 }}
          >
            <div className="border-b pb-5 text-center">
              <h2 className="text-[1.5em] font-semibold">{draft?.title}</h2>
              <p className="mt-2 text-sm text-muted-foreground">
                共 {adopted.length} 题 · 满分 {points(items)} 分
              </p>
            </div>
            {groups.map(({ kind, start, rows }, i) => (
              <section key={start}>
                <h3 className="mt-6 mb-2 font-semibold">
                  {"一二三四五六七八九十"[i] ?? i + 1}、{labels[kind]}题{" "}
                  <span className="ml-2 text-sm font-normal text-muted-foreground">
                    {rows.filter((q) => !q.excluded).length} 题，共{" "}
                    {points(rows)} 分
                  </span>
                </h3>
                {rows.map((q, j) => {
                  const preview = draft?.preview?.[start + j]
                  return (
                    <article
                      key={q.key}
                      id={"studio-" + q.key}
                      className={cn(
                        "group relative -mx-3 my-1 rounded-md border border-transparent px-3 pt-5 pb-3 focus-within:bg-muted/60 hover:bg-muted/60",
                        selection === q.key && "border-primary/40 bg-primary/5"
                      )}
                      onClick={() => select(q.key)}
                    >
                      <div className="flex items-start gap-2 text-left">
                        <button
                          type="button"
                          className="shrink-0"
                          aria-label={"选择第 " + (start + j + 1) + " 题"}
                          onClick={() => select(q.key)}
                        >
                          {start + j + 1}.
                        </button>
                        <div
                          className={cn(
                            "min-w-0 flex-1",
                            q.excluded && "text-muted-foreground"
                          )}
                        >
                          {preview ? (
                            <QuestionHTML html={preview.stem} />
                          ) : (
                            q.stem
                          )}
                        </div>
                        <span className="shrink-0 text-sm text-muted-foreground">
                          {q.points} 分
                        </span>
                      </div>
                      {q.options?.map((o, i) => (
                        <div
                          className={cn(
                            "mt-1 flex gap-2 pl-6",
                            answers &&
                              q.correct?.includes(i + 1) &&
                              "text-primary"
                          )}
                          key={i}
                        >
                          <span className="shrink-0 whitespace-nowrap">
                            {letter(i)}.
                          </span>
                          <div className="min-w-0">
                            {preview?.options?.[i] ? (
                              <QuestionHTML html={preview.options[i].content} />
                            ) : (
                              o
                            )}
                          </div>
                        </div>
                      ))}
                      {answers && (
                        <div className="mt-3 space-y-1 rounded-md bg-muted p-3 text-sm whitespace-pre-wrap">
                          <b className="text-primary">
                            {q.reference ? "参考答案" : "答案"}　
                            {!preview?.answerKey?.reference && solution(q)}
                          </b>
                          {preview?.answerKey?.reference && (
                            <QuestionHTML html={preview.answerKey.reference} />
                          )}
                          <div>
                            解析　
                            {preview?.explanation ? (
                              <QuestionHTML html={preview.explanation} />
                            ) : (
                              q.explanation
                            )}
                          </div>
                          {q.grading && (
                            <div>
                              评分说明　
                              {preview?.gradingNotes ? (
                                <QuestionHTML html={preview.gradingNotes} />
                              ) : (
                                q.grading
                              )}
                            </div>
                          )}
                          {q.topic && <p>知识点　{q.topic}</p>}
                          {q.manual ? (
                            <p className="text-muted-foreground">
                              已人工修改，请重新核对答案和依据
                            </p>
                          ) : (
                            !draft?.sources?.length && (
                              <p className="text-muted-foreground">
                                按提示词生成
                              </p>
                            )
                          )}
                          {q.source && (
                            <details>
                              <summary className="cursor-pointer text-primary">
                                依据 · {draft?.sources?.[q.source - 1]}
                                {q.page ? " · 第 " + q.page + " 页" : ""}
                              </summary>
                              {q.quote || "请对照原始资料人工核对。"}
                            </details>
                          )}
                        </div>
                      )}
                      {q.excluded && (
                        <div className="mt-2 text-sm text-[var(--warning-foreground)]">
                          未采用 {q.issue && " · " + q.issue}
                        </div>
                      )}
                      {!readonly && (
                        <div
                          className={cn(
                            "mt-2 flex w-fit flex-wrap items-center rounded-md border bg-background p-0.5 @min-[851px]/studio:absolute @min-[851px]/studio:-top-7 @min-[851px]/studio:right-2",
                            selection !== q.key &&
                              "@max-[851px]/studio:hidden @min-[851px]/studio:pointer-events-none @min-[851px]/studio:opacity-0 @min-[851px]/studio:group-focus-within:pointer-events-auto @min-[851px]/studio:group-focus-within:opacity-100 @min-[851px]/studio:group-hover:pointer-events-auto @min-[851px]/studio:group-hover:opacity-100"
                          )}
                          onClick={(e) => e.stopPropagation()}
                        >
                          <Button
                            variant="ghost"
                            size="sm"
                            className="text-primary"
                            onClick={() => ask(q.key)}
                          >
                            <MessageSquare />
                            对话修改
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => edit(q)}
                          >
                            <Pencil />
                            编辑
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => toggle(q)}
                          >
                            {q.excluded ? (
                              <>
                                <Check />
                                采用
                              </>
                            ) : (
                              <>
                                <EyeOff />
                                排除
                              </>
                            )}
                          </Button>
                        </div>
                      )}
                    </article>
                  )
                })}
              </section>
            ))}
          </div>
        )}
      </div>
      <ProjectDialog
        title="试题目录"
        open={outline}
        onOpenChange={list}
        backdropProps={nestedDialogBackdrop}
      >
        {items.map((q, i) => (
          <Button
            key={q.key}
            variant="ghost"
            className="w-full justify-start"
            onClick={() => {
              list(false)
              locate(q.key)
            }}
          >
            {i + 1}. {labels[q.kind]} <span className="truncate">{q.stem}</span>
            {q.excluded ? "未采用" : q.points + " 分"}
          </Button>
        ))}
      </ProjectDialog>
    </section>
  )
}

"use client"

import { useState } from "react"
import { ArrowLeft, CircleCheck, CircleAlert } from "lucide-react"
import { contentText } from "@learnify/question-editor"
import type { Question } from "@/api/questions"
import { QuestionHTML } from "@/components/question-html"
import optionStyles from "@/components/question-options.module.css"
import { Button } from "@/components/ui/button"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import {
  importUrl,
  answers,
  creditForResponse,
  issue,
  summarize,
  type ImportDetail,
  type ImportItem,
} from "./paper-import-types"

export function PaperPreview({
  saved,
  back,
  publish,
  busy,
}: {
  saved: ImportDetail
  back: (it?: ImportItem) => void
  publish: () => void
  busy: boolean
}) {
  const draft = saved.draft
  const { kept, total, problems } = summarize(draft)
  const withoutKey = kept.filter((it) => creditForResponse(it.question)).length
  const changes = kept.filter((it) => it.modified)
  const [all, setAll] = useState(!changes.length)
  const { data, error, reload } = useResource<Record<string, Question>>(
    importUrl + "/" + saved.id + "?previewRevision=" + saved.revision
  )
  const valid = !!draft.title.trim() && kept.length > 0 && kept.length <= 1000
  const ready = valid && !problems.length
  const visible = all ? kept : changes
  const order = new Map(kept.map((it, i) => [it.key, i + 1]))
  return (
    <>
      <header className="flex flex-wrap items-center gap-3 border-b bg-background px-4 py-3 md:p-5">
        <Button variant="ghost" onClick={() => back()}>
          <ArrowLeft />
          返回校对
        </Button>
        <h2 className="mr-auto font-semibold">试卷预览</h2>
        <Button
          className="max-md:h-11"
          disabled={busy || !data}
          onClick={publish}
        >
          {ready ? "发布试卷" : "继续校对"}
        </Button>
      </header>
      <div className="mx-auto flex min-h-0 w-full max-w-7xl flex-1 flex-col gap-4 overflow-auto p-3 min-[960px]:flex-row-reverse md:p-4">
        <aside className="flex shrink-0 flex-col gap-4 rounded-md border bg-background p-5 text-sm min-[960px]:w-80 min-[960px]:overflow-auto">
          <h3 className="text-base font-semibold">发布检查</h3>
          <p
            className={cn(
              "flex items-center gap-2 rounded-md p-3",
              ready
                ? "bg-success/10 text-success"
                : "bg-[var(--warning-background)] text-[var(--warning-foreground)]"
            )}
          >
            {ready ? (
              <CircleCheck className="size-5" />
            ) : (
              <CircleAlert className="size-5" />
            )}
            {!valid
              ? "请填写卷名并保留 1 至 1000 道题"
              : problems.length
                ? problems.length + " 道题需要修正"
                : "可以发布"}
          </p>
          <dl className="grid grid-cols-[1fr_auto] gap-3 border-b pb-5 [&_dd]:text-right [&_dt]:text-muted-foreground">
            <dt>保留题目</dt>
            <dd>{kept.length} 题</dd>
            <dt>实际合计</dt>
            <dd>{total} 分</dd>
            <dt>排除题目</dt>
            <dd>{draft.items.length - kept.length} 题</dd>
          </dl>
          {withoutKey > 0 && (
            <p className="text-sm text-muted-foreground">
              {withoutKey} 道客观题未设完整答案。未启用 AI
              阅卷的考试中作答即得满分，未答得 0
              分。练习中只记录作答，不计入正确率。
            </p>
          )}
          <strong>预览范围</strong>
          <div className="grid grid-cols-2 gap-1 rounded-md bg-muted p-1">
            {[false, true].map((v) => (
              <Button
                key={String(v)}
                variant={all === v ? "outline" : "ghost"}
                aria-pressed={all === v}
                disabled={!v && !changes.length}
                onClick={() => setAll(v)}
              >
                {v ? "全部题目 " + kept.length : "本次修正 " + changes.length}
              </Button>
            ))}
          </div>
          <div className="hidden shrink-0 grid-cols-6 gap-2 min-[960px]:grid">
            {visible.map((it) => (
              <Button
                variant={issue(it) ? "destructive" : "secondary"}
                size="sm"
                className="h-9 px-0 tabular-nums"
                key={it.key}
                onClick={() =>
                  document
                    .getElementById("preview-" + it.key)
                    ?.scrollIntoView({ block: "start" })
                }
              >
                {order.get(it.key)}
              </Button>
            ))}
          </div>
        </aside>
        <article
          key={String(all)}
          className="min-w-0 flex-1 rounded-md border bg-background p-5 min-[960px]:overflow-auto md:p-9"
        >
          <h2 className="text-center text-xl font-semibold wrap-anywhere">
            {draft.title}
          </h2>
          <p className="my-4 text-center text-sm text-muted-foreground">
            共 {kept.length} 题 · {total} 分
          </p>
          {error ? (
            <ReadError error={error} retry={reload} />
          ) : !data ? (
            <p role="status">正在加载试卷…</p>
          ) : (
            visible.map((it) => {
              const q = data[it.key]
              return (
                <section
                  key={it.key}
                  id={"preview-" + it.key}
                  className="space-y-3 border-t py-6 wrap-anywhere"
                >
                  <div className="flex items-start gap-2 text-base leading-[1.65] max-sm:flex-wrap max-sm:items-center">
                    <span className="font-semibold max-sm:mr-auto">
                      {order.get(it.key)}.
                    </span>
                    <div className="min-w-0 flex-1 max-sm:order-last max-sm:basis-full">
                      <QuestionHTML html={q.stem} />
                    </div>
                    <Button variant="ghost" size="sm" onClick={() => back(it)}>
                      校对
                    </Button>
                    <span className="text-sm font-normal text-muted-foreground">
                      {it.points || "待设"} 分
                    </span>
                  </div>
                  {issue(it) && (
                    <p className="text-sm text-destructive">{issue(it)}</p>
                  )}
                  {!!q.options?.length && (
                    <div
                      className={cn(optionStyles.options, "grid gap-3 pl-6")}
                    >
                      {q.options.map((o, i) => (
                        <div
                          key={o.id}
                          className="flex min-w-0 gap-3 has-[figure]:items-center"
                        >
                          <span>{String.fromCharCode(65 + i)}.</span>
                          <div className="min-w-0 flex-1">
                            <QuestionHTML html={o.content} />
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                  <div className="space-y-2 rounded-md bg-muted/60 p-4 text-sm">
                    <div className="flex gap-3">
                      <span className="shrink-0">
                        {it.question.kind === "essay" ? "参考答案" : "答案"}
                      </span>
                      <div className="min-w-0 flex-1">
                        {q.answerKey?.reference ? (
                          <QuestionHTML html={q.answerKey.reference} />
                        ) : (
                          answers(it.question) || "未提供"
                        )}
                      </div>
                    </div>
                    {q.explanation &&
                      it.question.explanation &&
                      contentText(it.question.explanation).trim() && (
                        <div>
                          解析 <QuestionHTML html={q.explanation} />
                        </div>
                      )}
                    {q.gradingNotes && (
                      <div>
                        评分要点 <QuestionHTML html={q.gradingNotes} />
                      </div>
                    )}
                  </div>
                </section>
              )
            })
          )}
        </article>
      </div>
    </>
  )
}

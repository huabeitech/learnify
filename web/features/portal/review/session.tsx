"use client"
import { useState } from "react"
import { useSearchParams } from "next/navigation"
import Link from "next/link"
import { ArrowLeft } from "lucide-react"
import { request } from "@/api/client"
import type { LearnerAnswer } from "@/api/questions"
import { Button } from "@/components/ui/button"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { AnsweringWorkspace } from "../answering/workspace"
import type { AnsweringItem } from "../answering/types"
import { notifyLearningChange } from "../use-learning-refresh"
import { FavoriteButton, MasterButton, path, type ReviewItem } from "./actions"
import type { ReviewPage } from "./list"

export function ReviewSession() {
  const params = useSearchParams()
  const favorites = params.get("collection") === "favorites"
  const query = new URLSearchParams(params)
  query.delete("item")
  const back =
    "/learn/user/" + (favorites ? "favorites" : "mistakes") + "?" + query
  const title = favorites ? "收藏练习" : "错题复习"
  const { data, error, reload } = useResource<ReviewPage>(
    path + "/session?" + params
  )
  const questions = data?.items ?? []
  return (
    <main className="learner-ui min-h-dvh [background:var(--page-background)]">
      <header className="border-b bg-card">
        <div className="container mx-auto flex min-h-14 flex-wrap items-center gap-3 px-3 md:px-4">
          <Button
            variant="ghost"
            className="learner-submit md:h-11"
            nativeButton={false}
            render={<Link href={back} />}
          >
            <ArrowLeft />
            返回列表
          </Button>
          <h1 className="text-lg font-semibold">{title}</h1>
          <span className="ml-auto py-2 text-sm text-muted-foreground">
            复习结果不计入原练习成绩
          </span>
        </div>
      </header>
      {error ? (
        <p className="py-12 text-center">
          {error} <Button onClick={reload}>重新加载</Button>
        </p>
      ) : !questions.length ? (
        <p className="py-12 text-center">
          {data ? "暂无可复习的题目" : "正在准备试题…"}
        </p>
      ) : (
        <Round key={params.toString()} initial={questions} back={back} />
      )}
    </main>
  )
}
type Entry = ReviewItem & {
  result?: AnsweringItem["answer"]
  submissionId: string
}
function round(items: ReviewItem[]): Entry[] {
  return items.map((q) => ({
    ...q,
    result: undefined,
    submissionId: crypto.randomUUID(),
  }))
}
function Round({ initial, back }: { initial: ReviewItem[]; back: string }) {
  const [rows, setRows] = useState(() => round(initial))
  const [active, select] = useState(rows[0].itemId)
  const [busy, setBusy] = useState(false)
  const [finished, finish] = useState(false)
  const current = rows.find((q) => q.itemId === active)!
  const answered = rows.filter((q) => q.result).length
  const wrong = rows.filter((q) => q.result?.correct === false)
  function patch(id: number, values: Partial<Entry>) {
    setRows((list) =>
      list.map((q) => (q.itemId === id ? { ...q, ...values } : q))
    )
  }
  async function submit(item: AnsweringItem, answer: LearnerAnswer) {
    setBusy(true)
    try {
      const correct = await request<boolean>(path + "/answers", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          itemId: item.id,
          submissionId: current.submissionId,
          updatedAt: current.updatedAt,
          answer,
        }),
      })
      patch(item.id, {
        result: { ...answer, correct },
        ...(!correct
          ? { mistakes: current.mistakes + 1, mastered: false }
          : {}),
      })
      notifyLearningChange(path)
    } finally {
      setBusy(false)
    }
  }
  if (finished)
    return (
      <section className="mx-auto mt-6 max-w-lg rounded-md border bg-card p-6 text-center">
        <h2 className="text-lg font-semibold">复习完成</h2>
        <p className="my-6 text-2xl">
          答对 {rows.length - wrong.length} / {rows.length} 题
        </p>
        <div className="flex flex-wrap justify-center gap-2">
          <Button
            className="learner-submit md:h-11"
            variant="outline"
            nativeButton={false}
            render={<Link href={back} />}
          >
            返回列表
          </Button>
          <Button
            className="learner-submit md:h-11"
            variant="outline"
            nativeButton={false}
            render={<Link href="/learn/user/mistakes" />}
          >
            查看错题本
          </Button>
          {!!wrong.length && (
            <Button
              className="learner-submit md:h-11"
              onClick={() => {
                setRows(round(wrong))
                select(wrong[0].itemId)
                finish(false)
              }}
            >
              再练错题
            </Button>
          )}
        </div>
      </section>
    )
  return (
    <AnsweringWorkspace
      mode="practice"
      items={rows.map((q) => ({ id: q.itemId, question: q, answer: q.result }))}
      activeId={active}
      onSelect={select}
      answered={answered}
      total={rows.length}
      busy={busy}
      onAnswer={submit}
      questionAction={() => (
        <FavoriteButton
          key={active}
          item={current}
          onChange={(favorite) => patch(active, { favorite })}
        />
      )}
      feedbackAction={() => (
        <div className="flex flex-wrap items-center gap-2">
          {current.result?.correct === false && (
            <span className="text-sm text-answer-incorrect">
              已收录至错题本
            </span>
          )}
          {current.mistakes > 0 && (
            <MasterButton
              item={current}
              onChange={(mastered) => patch(active, { mastered })}
            />
          )}
          {answered === rows.length && (
            <Button
              className="learner-submit ml-auto md:h-11"
              onClick={() => finish(true)}
            >
              查看结果
            </Button>
          )}
        </div>
      )}
    />
  )
}

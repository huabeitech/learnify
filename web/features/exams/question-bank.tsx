"use client"

import type { DragEvent } from "react"
import { ChevronLeft, ChevronRight, X } from "lucide-react"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import { ScrollArea } from "@/components/ui/scroll-area"
import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { BankQuestionRow } from "./question-rows"
import type { Question } from "./api"
import { KindFilter } from "./shared"

export function QuestionBank({
  list: bank,
  search,
  setSearch,
  kind,
  setKind,
  added,
  disabled,
  onAdd,
  onDragStart,
  onDragEnd,
  target,
}: {
  list: ReturnType<typeof useDashboardPagedList<Question>>
  search: string
  setSearch: (value: string) => void
  kind: string
  setKind: (value: string) => void
  added: ReadonlySet<string>
  disabled: boolean
  onAdd: (question: Question) => void
  onDragStart: (event: DragEvent, question: Question) => void
  onDragEnd: () => void
  target: string
}) {
  return (
    <aside className="flex min-h-0 min-w-0 flex-col" aria-label="题库">
      <div className="grid h-16 shrink-0 grid-cols-[minmax(0,1fr)_auto] items-center gap-2 px-3">
        <div className="relative">
          <Input
            aria-label="搜索试题"
            placeholder="搜索你想要添加的试题"
            className={search ? "pr-7" : undefined}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
          />
          {search && (
            <Button
              variant="ghost"
              size="icon-xs"
              aria-label="清空搜索"
              className="absolute top-1 right-1"
              onClick={() => setSearch("")}
            >
              <X />
            </Button>
          )}
        </div>
        <KindFilter value={kind} onChange={setKind} />
      </div>
      <Separator />
      <ScrollArea
        className="min-h-0 flex-1 overflow-hidden [&_[data-slot=scroll-area-viewport]]:px-3"
        aria-busy={bank.loading}
      >
        {bank.error ? (
          <ReadError error={bank.error} retry={bank.reload} />
        ) : (
          <>
            {bank.loading && (
              <p
                className="p-4 text-center text-muted-foreground"
                role="status"
              >
                正在加载…
              </p>
            )}
            {bank.rows.length
              ? bank.rows.map((question) => {
                  const isAdded = added.has(question.id)
                  return (
                    <BankQuestionRow
                      key={question.id}
                      question={question}
                      inline
                      added={isAdded}
                      disabled={disabled || isAdded}
                      target={target}
                      onAdd={() => onAdd(question)}
                      onDragStart={(event) => onDragStart(event, question)}
                      onDragEnd={onDragEnd}
                    />
                  )
                })
              : !bank.loading && (
                  <p className="p-4 text-center text-muted-foreground">
                    没有找到试题
                  </p>
                )}
          </>
        )}
      </ScrollArea>
      {bank.last > 1 && (
        <>
          <Separator />
          <div className="flex items-center justify-center gap-2 p-3">
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="上一页"
              disabled={bank.page <= 1}
              onClick={() => bank.setPage(bank.page - 1)}
            >
              <ChevronLeft />
            </Button>
            <Input
              key={bank.page}
              type="number"
              aria-label="页码"
              className="w-16 text-center"
              min={1}
              max={bank.last}
              defaultValue={bank.page}
              onKeyDown={(e) => {
                if (e.key === "Enter") e.currentTarget.blur()
              }}
              onBlur={(e) => {
                const page = Math.min(
                  bank.last,
                  Math.max(1, Math.trunc(Number(e.target.value)) || 1)
                )
                e.target.value = String(page)
                bank.setPage(page)
              }}
            />{" "}
            / {bank.last}
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="下一页"
              disabled={bank.page >= bank.last}
              onClick={() => bank.setPage(bank.page + 1)}
            >
              <ChevronRight />
            </Button>
          </div>
        </>
      )}
    </aside>
  )
}

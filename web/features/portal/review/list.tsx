"use client"
import Link from "next/link"
import { learnerDate } from "../learner-date"
import { useState, useEffect, Suspense } from "react"
import { useSearchParams, useRouter } from "next/navigation"
import { BookOpen, Play } from "lucide-react"
import { Button } from "@/components/ui/button"
import { QuestionHTML } from "@/components/question-html"
import { EmptyState } from "@/components/empty-state"
import { QuestionKindLabels } from "@/src/generated/enums"
import { useResource, type PageResult } from "@/hooks/use-dashboard-paged-list"
import {
  LearnerSection,
  LearnerFilters,
  LearnerPagination,
} from "../learner-section"
import { useLearningRefresh } from "../use-learning-refresh"
import { FavoriteButton, path, type ReviewItem } from "./actions"
import { ReviewDialog } from "./detail"

export type ReviewPage = PageResult<ReviewItem> & {
  pending: number
  mastered: number
  available: number
  sources: { practiceId: number; title: string }[]
}

export function ReviewList({ favorites }: { favorites: boolean }) {
  return (
    <div className="learner-ui min-w-0">
      <Suspense fallback="正在加载试题…">
        <Collection favorites={favorites} />
      </Suspense>
    </div>
  )
}

function Collection({ favorites }: { favorites: boolean }) {
  const router = useRouter()
  const params = useSearchParams()
  const status = params.get("collection")
  const collection = favorites
    ? "favorites"
    : status === "mastered" || status === "all"
      ? status
      : "pending"
  const keyword = params.get("keyword") || ""
  const practiceId = params.get("practiceId") || ""
  const page = Number(params.get("page")) || 1
  const size = Number(params.get("pageSize")) || 20
  const [input, setInput] = useState(keyword)
  const [selected, select] = useState<ReviewItem>()
  const query = new URLSearchParams({
    collection,
    keyword,
    practiceId,
    page: String(page),
    pageSize: String(size),
  })
  const { data, loading, error, reload } = useResource<ReviewPage>(
    path + "?" + query
  )
  useLearningRefresh(reload, path, "/practice-records")
  const last = Math.max(1, Math.ceil((data?.total ?? 0) / size))
  useEffect(() => {
    if (input.trim() === keyword) return
    const timer = setTimeout(() => filter({ keyword: input.trim() }), 300)
    return () => clearTimeout(timer)
  }, [input, keyword])
  useEffect(() => {
    if (data && !loading && page > last) filter({ page: String(last) })
  }, [data, loading, page, last])
  function close() {
    select(undefined)
    reload()
  }
  const title = favorites ? "试题收藏" : "错题本"
  if (
    favorites &&
    data?.total === 0 &&
    !loading &&
    !error &&
    !keyword &&
    !practiceId &&
    !input &&
    !selected
  ) {
    return (
      <LearnerSection title={title} heading="h1">
        <EmptyState
          className="bg-transparent"
          text="还没有收藏的试题"
          description="练习时点击收藏，就能在这里回看和练习。"
          action={
            <Button
              className="learner-action"
              nativeButton={false}
              render={<Link href="/learn/practice" />}
            >
              前往练习
            </Button>
          }
        />
      </LearnerSection>
    )
  }
  const session = "/learn/practice-review?" + query
  return (
    <LearnerSection
      title={title}
      heading="h1"
      actions={
        <Button
          className="learner-action"
          disabled={!data?.available || loading || !!error}
          onClick={() => router.push(session)}
        >
          <Play />
          {favorites ? "收藏练习" : "开始复习"}
          {data?.available ? "（" + data.available + "）" : ""}
        </Button>
      }
    >
      <div className="px-4 pb-2 md:px-5">
        {!favorites && (
          <div className="flex gap-4 border-b md:gap-6">
            {[
              ["pending", "待复习", data?.pending],
              ["mastered", "已掌握", data?.mastered],
              ["all", "全部", data ? data.pending + data.mastered : undefined],
            ].map(([value, label, count]) => (
              <button
                type="button"
                key={value}
                className="min-h-11 cursor-pointer border-b-2 border-transparent text-sm whitespace-nowrap aria-pressed:border-(--learner-accent) aria-pressed:font-medium aria-pressed:text-(--learner-accent) md:min-h-12"
                aria-pressed={value === collection}
                onClick={() => filter({ collection: String(value) })}
              >
                {label} {count}
              </button>
            ))}
          </div>
        )}
        <div className="flex flex-wrap items-center justify-between gap-x-3 border-b md:py-3 max-md:[&>form]:w-full">
          <LearnerFilters
            searchLabel="搜索题干"
            keyword={input}
            onSearch={setInput}
            onSubmit={() => filter({ keyword: input.trim() })}
            filterLabel="来源练习"
            value={practiceId || "all"}
            choices={[
              { value: "all", label: "全部练习" },
              ...(data?.sources ?? []).map((s) => ({
                value: String(s.practiceId),
                label: s.title,
              })),
            ]}
            onFilter={(value) =>
              filter({ practiceId: value === "all" ? "" : value })
            }
          />
          {data && (
            <span className="hidden text-sm text-muted-foreground md:inline">
              共 {data.total} 道题
            </span>
          )}
        </div>
        {error ? (
          <div role="alert" className="py-10 text-center">
            {error}{" "}
            <Button variant="outline" onClick={reload}>
              重新加载
            </Button>
          </div>
        ) : loading && !data ? (
          <p role="status" className="py-10 text-center">
            正在加载试题…
          </p>
        ) : !data?.items.length ? (
          <EmptyState
            action={
              keyword || practiceId ? (
                <Button
                  variant="outline"
                  className="learner-action"
                  onClick={() => {
                    setInput("")
                    filter({ keyword: "", practiceId: "" })
                  }}
                >
                  清除筛选
                </Button>
              ) : undefined
            }
            text={
              keyword || practiceId
                ? "没有符合条件的题目"
                : favorites
                  ? "暂无收藏，可在练习时收藏试题"
                  : collection === "mastered"
                    ? "暂无已掌握的题目"
                    : "暂无待复习的错题"
            }
          />
        ) : (
          <ul className="divide-y">
            {data.items.map((item) =>
              item.unavailable ? (
                <li
                  key={item.itemId}
                  className="flex items-center justify-between py-3 text-sm text-muted-foreground"
                >
                  试题已失效
                  <FavoriteButton
                    item={item}
                    onChange={reload}
                    variant="link"
                  />
                </li>
              ) : (
                <li className="min-w-0 py-3.5 md:py-4" key={item.id}>
                  <div className="flex items-start gap-2 text-[15px] leading-6 wrap-anywhere">
                    <span className="shrink-0 rounded-sm bg-(--learner-tint) px-2 text-xs leading-6 text-(--learner-accent)">
                      {QuestionKindLabels[item.kind]}题
                    </span>
                    <div
                      className="min-w-0 cursor-pointer hover:text-(--learner-accent)"
                      onClick={() => select(item)}
                    >
                      <QuestionHTML html={item.stem} />
                    </div>
                  </div>
                  <div className="mt-2 flex flex-wrap items-center gap-x-4 text-xs leading-5">
                    <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-0.5 text-muted-foreground">
                      <span className="flex min-w-0 items-center gap-1 wrap-anywhere">
                        <BookOpen className="size-3.5 shrink-0" />
                        {item.title}
                      </span>
                      {item.mistakes > 0 && (
                        <span
                          className={
                            item.mastered
                              ? "text-success"
                              : "text-answer-incorrect"
                          }
                        >
                          {item.mastered ? "已掌握 · " : ""}答错 {item.mistakes}{" "}
                          次
                        </span>
                      )}
                      {!favorites && item.lastWrong && (
                        <span>
                          最近答错{" "}
                          <time
                            dateTime={item.lastWrong}
                            title={new Date(item.lastWrong).toLocaleString(
                              "zh-CN"
                            )}
                          >
                            {learnerDate(new Date(item.lastWrong))}
                          </time>
                        </span>
                      )}
                      {!item.submitted ? (
                        <span>请先回原练习提交</span>
                      ) : !item.canReview ? (
                        <span>仅可回看</span>
                      ) : null}
                    </div>
                    <div className="flex shrink-0 items-center gap-3 md:border-l md:pl-4">
                      <FavoriteButton
                        item={item}
                        onChange={reload}
                        variant="link"
                      />
                      <Button
                        variant="link"
                        className="h-8 px-0 text-xs font-normal text-(--learner-accent) md:h-auto"
                        onClick={() => select(item)}
                      >
                        {item.submitted ? "查看解析" : "查看试题"}
                      </Button>
                    </div>
                  </div>
                </li>
              )
            )}
          </ul>
        )}
      </div>
      <LearnerPagination
        label={title}
        page={page}
        pageSize={size}
        total={data?.total ?? 0}
        onPageChange={(v) => filter({ page: String(v) })}
        onPageSizeChange={(v) => filter({ pageSize: String(v) })}
      />
      {selected && (
        <ReviewDialog
          favorites={favorites}
          item={selected}
          close={close}
          start={() => router.push(session + "&item=" + selected.itemId)}
        />
      )}
    </LearnerSection>
  )
}
function filter(values: Record<string, string>) {
  const url = new URL(location.href)
  url.searchParams.delete("page")
  for (const [k, v] of Object.entries(values)) {
    if (v) url.searchParams.set(k, v)
    else url.searchParams.delete(k)
  }
  history.replaceState(null, "", url)
}

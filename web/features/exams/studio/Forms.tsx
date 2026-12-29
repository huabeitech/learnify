import { LessonKind } from "@/src/generated/enums"
import { useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ListPagination } from "@/components/list-pagination"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import {
  type Course,
  type CourseDetail,
  coursesURL,
} from "@/features/courses/api"
import {
  CategorySelect,
  categoriesUrl,
  type CategoryOverview,
} from "../paper-categories"
import {
  base,
  kinds,
  labels,
  points,
  Studio,
  RecordSummary,
  Targets,
} from "./types"

export function Settings({ apply }: { apply: (s: Targets) => void }) {
  const { register, handleSubmit } = useForm({
    resolver: zodResolver(
      z.object({
        counts: z.array(z.number().min(0).max(100).int()),
        level: z.string(),
        total: z.string(),
      })
    ),
    defaultValues: { counts: [3, 2, 2, 2, 1], level: "适中", total: "" },
  })
  const [error, set] = useState("")
  return (
    <form
      className="space-y-3"
      onSubmit={handleSubmit(
        (v) => {
          const n = v.counts.reduce((a, b) => a + b, 0)
          if (!n || n > 100) return set("合计应为 1 至 100 道题")
          const total = v.total ? Number(v.total) : undefined
          if (
            total !== undefined &&
            (!Number.isInteger(total) || total < n || total > 100000)
          )
            return set("总分应为不低于题量且不超过 100000 的整数")
          const description =
            kinds.map((k, i) => labels[k] + v.counts[i] + "道").join("，") +
            "，难度" +
            v.level +
            (total ? "，总分" + total + "分" : "") +
            "。"
          apply({
            description,
            counts: Object.fromEntries(kinds.map((k, i) => [k, v.counts[i]])),
            total,
          })
        },
        () => set("请输入 0 至 100 的整数")
      )}
    >
      {kinds.map((k, i) => (
        <label className="flex items-center justify-between" key={k}>
          {labels[k]}题
          <Input
            className="w-28"
            type="number"
            {...register(`counts.${i}`, { valueAsNumber: true })}
          />
        </label>
      ))}
      <label className="flex items-center justify-between">
        总分
        <Input
          className="w-28"
          type="number"
          placeholder="可选"
          {...register("total")}
        />
      </label>
      <div className="flex gap-3">
        {["简单", "适中", "困难"].map((l) => (
          <label key={l}>
            <input
              type="radio"
              className="mr-1 accent-primary"
              value={l}
              {...register("level")}
            />
            {l}
          </label>
        ))}
      </div>
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      <Button type="submit">添加到出题要求</Button>
    </form>
  )
}

export function Publish({
  record,
  paper,
  save,
  disabled,
}: {
  record: Studio
  paper: boolean
  save: (v: { paper: boolean; categoryId?: number }) => void
  disabled: boolean
}) {
  const [mode, set] = useState(paper),
    [category, choose] = useState(0)
  const categories = useResource<CategoryOverview>(mode ? categoriesUrl : "")
  const chosen = record.items.filter((q) => !q.excluded)
  return (
    <>
      <div className="flex flex-wrap gap-2">
        {["仅加入题库", "入库并生成试卷"].map((t, i) => (
          <Button
            variant={mode === !!i ? "default" : "outline"}
            key={t}
            onClick={() => set(!!i)}
          >
            {t}
          </Button>
        ))}
      </div>
      {mode && (
        <>
          <p>{record.title}</p>
          <CategorySelect
            categories={categories.data?.categories ?? []}
            value={category}
            onChange={choose}
          />
        </>
      )}
      <p>
        采用 {chosen.length} 道，排除 {record.items.length - chosen.length}{" "}
        道。确认后草稿只读，不会发布考试。
      </p>
      <ol className="max-h-[40dvh] divide-y overflow-auto">
        {chosen.map((q, i) => (
          <li className="flex justify-between gap-3 py-2" key={q.key}>
            <span className="truncate">
              {i + 1}. {q.stem}
            </span>
            {mode && <span className="shrink-0">{q.points} 分</span>}
          </li>
        ))}
      </ol>
      <div className="flex items-center justify-between">
        <b>{mode ? "总分 " + points(chosen) + " 分" : ""}</b>
        <Button
          disabled={disabled || !chosen.length}
          onClick={() =>
            save({
              paper: mode,
              categoryId: mode && category ? category : undefined,
            })
          }
        >
          {mode ? "确认生成试卷" : "确认入库"}
        </Button>
      </div>
    </>
  )
}

export function Records({ choose }: { choose: (id: number) => void }) {
  const list = useDashboardPagedList<RecordSummary>(base)
  const status = {
    generating: "生成中",
    review: "待校对",
    failed: "未完成",
    published: "已入库",
  }
  if (list.error) return <ReadError error={list.error} retry={list.reload} />
  return (
    <>
      {!list.rows.length && <p>{list.loading ? "加载中…" : "暂无出题记录"}</p>}
      {list.rows.map((r) => (
        <Button
          variant="ghost"
          className="w-full justify-between"
          key={r.id}
          onClick={() => choose(r.id)}
        >
          <span className="truncate">{r.title}</span>
          <span className="text-muted-foreground">
            {new Date(r.updatedAt).toLocaleDateString()} · {status[r.status]}
          </span>
        </Button>
      ))}
      <ListPagination
        compact
        page={list.page}
        total={list.total}
        pageSize={list.size}
        onPageChange={list.setPage}
        onPageSizeChange={list.setSize}
      />
    </>
  )
}

export function Chapters({
  choose,
}: {
  choose: (id: number, name: string) => void
}) {
  const [id, set] = useState(0)
  const list = useDashboardPagedList<Course>(coursesURL + "?status=listed")
  const course = useResource<CourseDetail>(id ? coursesURL + "/" + id : "")
  const lessons = course.data?.lessons.filter((l) => l.kind === LessonKind.Text)
  if (id)
    return (
      <>
        <Button variant="outline" onClick={() => set(0)}>
          返回课程
        </Button>
        {course.error ? (
          <ReadError error={course.error} retry={course.reload} />
        ) : lessons?.length ? (
          lessons.map((l) => (
            <Button
              key={l.id}
              className="w-full justify-start"
              variant="ghost"
              onClick={() => choose(l.id, l.title)}
            >
              <span className="truncate">{l.title}</span>
            </Button>
          ))
        ) : (
          <p>{course.loading ? "加载中…" : "没有可选图文章节"}</p>
        )}
      </>
    )
  if (list.error) return <ReadError error={list.error} retry={list.reload} />
  return (
    <>
      {!list.rows.length && (
        <p>{list.loading ? "加载中…" : "暂无已上架课程"}</p>
      )}
      {list.rows.map((c) => (
        <Button
          variant="ghost"
          className="w-full justify-start"
          key={c.id}
          onClick={() => set(c.id)}
        >
          <span className="truncate">{c.title}</span>
        </Button>
      ))}
      <ListPagination
        compact
        page={list.page}
        total={list.total}
        pageSize={list.size}
        onPageChange={list.setPage}
        onPageSizeChange={list.setSize}
      />
    </>
  )
}

"use client"
import { PaperStudioButton } from "./studio/Studio"

import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { QuestionHTML } from "@/components/question-html"
import { DashboardContent } from "@/components/dashboard-content"

import { useMemo, useState } from "react"
import { useRouter } from "next/navigation"
import { Download } from "lucide-react"
import { requestDownload, ApiError } from "@/api/client"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { get, saveFile, training, write, type Material } from "./api"
import { PaperEditor } from "./paper-editor"
import { QuestionKind, QuestionKindLabels } from "@/src/generated/enums"
import { Search, useAction, useDebouncedValue } from "./shared"

import { Workspace } from "@/features/people/shared"
import {
  categoriesUrl,
  PaperCategorySidebar,
  MovePaperDialog,
  type CategoryOverview,
} from "./paper-categories"

const url = training + "/papers"

type PaperListRow = Material & { categoryName: string }

export function Papers({ editId }: { editId?: number }) {
  const [search, setSearch] = useState("")
  const [detail, setDetail] = useState<number>()
  const [editing, setEditing] = useState<Material | null>()
  useWorkbenchAction((action) => {
    if (action === "new" && editing === undefined) setEditing(null)
  })
  const [selected, setSelected] = useState<number | null>(null)
  const [moving, setMoving] = useState<Material>()
  const [dragged, setDragged] = useState<Material[]>([])
  const categories = useResource<CategoryOverview>(categoriesUrl)
  const keyword = useDebouncedValue(search.trim())
  const query = new URLSearchParams({ keyword })
  if (selected !== null) query.set("categoryId", String(selected))
  const list = useDashboardPagedList<Material>(url + "?" + query)
  const rows = useMemo(() => {
    const names = new Map(
      categories.data?.categories.map(({ id, name }) => [id, name])
    )
    return list.rows.map((paper) => ({
      ...paper,
      categoryName: paper.categoryId
        ? (names.get(paper.categoryId) ?? "—")
        : "未分类",
    }))
  }, [list.rows, categories.data])
  const { run, busy } = useAction()
  function reload() {
    list.reload()
    categories.reload()
  }
  const columns: DataGridColumn<PaperListRow>[] = [
    {
      accessorKey: "name",
      header: "试卷名称",
      size: 240,
      minSize: 120,
      enableHiding: false,
      cell: ({ row }) => (
        <span className="block truncate font-medium" title={row.original.name}>
          {row.original.name}
        </span>
      ),
    },
    {
      accessorKey: "categoryName",
      header: "试卷分类",
      size: 140,
    },
    {
      id: "count",
      header: "题量",
      size: 84,
      accessorFn: (row) => row.items.length,
    },
    {
      id: "points",
      header: "总分",
      size: 84,
      accessorFn: (row) =>
        row.items.reduce((sum, item) => sum + item.points, 0),
    },
    dataGridActionsColumn<PaperListRow>(
      (row) => ({
        label: row.name,
        primary: { label: "查看详情", onSelect: () => setDetail(row.id) },
        items: [
          {
            label: "调整分类",
            disabled: !categories.data,
            onSelect: () => setMoving(row),
          },
          {
            label: "试卷编辑",
            disabled: busy,
            onSelect: () =>
              void run(async () =>
                setEditing(await get<Material>(`${url}/${row.id}`))
              ),
          },
        ],
      }),
      { inline: true }
    ),
  ]
  return (
    <DashboardContent layout="split">
      <Workspace
        label="调整试卷分类宽度"
        side={
          <PaperCategorySidebar
            resource={categories}
            selected={selected}
            onSelect={setSelected}
            dragged={dragged}
            onMove={(categoryId, name) => {
              const paperIds = dragged
                .filter((p) => (p.categoryId ?? 0) !== categoryId)
                .map((p) => p.id)
              setDragged([])
              if (!paperIds.length) return
              void run(async () => {
                await write(url + "/category", { paperIds, categoryId }, "put")
                reload()
              }, `已将 ${paperIds.length} 份试卷移至「${name}」`)
            }}
          />
        }
      >
        <div className="h-full min-h-[22rem] min-[851px]:p-4">
          <DataGrid<PaperListRow>
            label="试卷管理"
            onSelectedRowsDragStart={(event, rows) => {
              if (busy || !rows.length) {
                event.preventDefault()
                return
              }
              event.dataTransfer.effectAllowed = "move"
              event.dataTransfer.setData(
                "application/x-learnify-papers",
                String(rows.length)
              )
              setDragged(rows)
            }}
            onSelectedRowsDragEnd={() => setDragged([])}
            list={{
              ...list,
              rows,
              data: list.data && { ...list.data, items: rows },
            }}
            rowKey={(row) => String(row.id)}
            columns={columns}
            emptyText={keyword ? "没有符合条件的试卷" : "暂无试卷"}
            filters={
              <Search
                label="搜索试卷名称"
                value={search}
                onChange={setSearch}
              />
            }
            actions={
              <>
                <PaperStudioButton reload={reload} />
                <Button disabled={busy} onClick={() => setEditing(null)}>
                  新建试卷
                </Button>
              </>
            }
          />
        </div>
      </Workspace>
      {moving && categories.data && (
        <MovePaperDialog
          paper={moving}
          categories={categories.data.categories}
          close={() => setMoving(undefined)}
          onSaved={reload}
        />
      )}
      {detail !== undefined && (
        <PaperDetails id={detail} onClose={() => setDetail(undefined)} />
      )}
      {editing !== undefined && (
        <PaperEditor
          paper={editing ?? undefined}
          categories={categories.data?.categories}
          defaultCategoryId={selected ?? 0}
          onClose={() => setEditing(undefined)}
          onPublished={reload}
        />
      )}
      {editId !== undefined && (
        <LinkedPaperEditor id={editId} onPublished={reload} />
      )}
    </DashboardContent>
  )
}

function LinkedPaperEditor({
  id,
  onPublished,
}: {
  id: number
  onPublished: () => void
}) {
  const router = useRouter()
  const { data, error, reload } = useResource<Material>(`${url}/${id}`)
  const [closed, setClosed] = useState(false)
  const close = () => {
    setClosed(true)
    router.replace("/dashboard/exams/papers")
  }
  if (closed) return null
  if (data)
    return (
      <PaperEditor paper={data} onClose={close} onPublished={onPublished} />
    )
  return (
    <ProjectDialog
      open
      title="试卷编辑"
      onOpenChange={(open) => {
        if (!open) close()
      }}
    >
      {error ? (
        <ReadError error={error} retry={reload} />
      ) : (
        <p role="status">正在加载试卷…</p>
      )}
    </ProjectDialog>
  )
}

export function PaperDetails({
  id,
  onClose,
}: {
  id: number
  onClose: () => void
}) {
  const path = `${url}/${id}`
  const { data, error, reload } = useResource<Material>(path)
  const [exporting, setExporting] = useState(false)
  const [answers, setAnswers] = useState(false)
  const { run, busy } = useAction()
  function download() {
    if (!data) return
    void run(async () => {
      const query = new URLSearchParams({
        versionId: String(data.versionId),
        includeAnswers: String(answers),
      })
      const pdf = await requestDownload(`${path}/pdf?${query}`, 60000)
      if (pdf.type !== "application/pdf")
        throw new ApiError("试卷 PDF 下载失败")
      saveFile(pdf, `${data.name}${answers ? "（含答案）" : ""}.pdf`)
      setExporting(false)
    })
  }
  return (
    <ProjectDialog
      open
      defaultFullscreen
      title="试卷详情"
      bodyClassName="workspace-canvas"
      onOpenChange={(open) => {
        if (!open && !busy) onClose()
      }}
      footer={
        <>
          <Button variant="outline" disabled={busy} onClick={onClose}>
            关闭
          </Button>
          <Button
            disabled={!data || busy}
            onClick={() => {
              setAnswers(false)
              setExporting(true)
            }}
          >
            <Download data-icon="inline-start" />
            导出 PDF
          </Button>
        </>
      }
    >
      {data ? (
        <article className="workspace-panel mx-auto flex max-w-3xl flex-col gap-4">
          <header className="grid gap-2 text-center">
            <h2 className="text-xl font-semibold wrap-anywhere">{data.name}</h2>
            <p className="text-muted-foreground">
              共 {data.items.length} 题 · 满分{" "}
              {data.items.reduce((sum, item) => sum + item.points, 0)} 分
            </p>
            <p>
              姓名 <span aria-hidden className="inline-block w-16 border-b" />
              　得分 <span aria-hidden className="inline-block w-16 border-b" />
            </p>
          </header>
          {data.items.length ? (
            <ol className="grid list-decimal gap-4 pl-6">
              {data.items.map((item) => (
                <li key={item.questionId} className="wrap-anywhere">
                  <div className="whitespace-pre-wrap">
                    <QuestionHTML html={item.title} />{" "}
                    <span className="text-muted-foreground">
                      （{item.kind && `${QuestionKindLabels[item.kind]}，`}
                      {item.points} 分）
                    </span>
                    {!!item.options?.length && (
                      <span aria-label="作答空格">（　　）</span>
                    )}
                  </div>
                  {item.kind === QuestionKind.Essay && (
                    <div
                      aria-label="问答作答区域"
                      className="my-2 h-20 rounded-md border border-dashed"
                    />
                  )}
                  {!!item.options?.length && (
                    <ol
                      className="mt-2 list-[upper-alpha] pl-5"
                      aria-label="选项"
                    >
                      {item.options.map((option) => (
                        <li key={option.id}>
                          <QuestionHTML html={option.content} />
                        </li>
                      ))}
                    </ol>
                  )}
                </li>
              ))}
            </ol>
          ) : (
            <p className="text-center text-muted-foreground">暂无试题</p>
          )}
        </article>
      ) : error ? (
        <ReadError error={error} retry={reload} />
      ) : (
        <p role="status">正在加载试卷…</p>
      )}
      {exporting && (
        <ProjectDialog
          open
          title="导出试卷"
          size="sm"
          closeOnEsc={!busy}
          showCloseButton={!busy}
          onOpenChange={(open) => {
            if (!open && !busy) setExporting(false)
          }}
          footer={
            <>
              <Button
                variant="outline"
                disabled={busy}
                onClick={() => setExporting(false)}
              >
                取消
              </Button>
              <Button disabled={busy} onClick={download}>
                {busy ? "正在生成 PDF…" : "导出 PDF"}
              </Button>
            </>
          }
        >
          <span className="inline-flex items-center gap-2">
            <Checkbox
              id="paper-include-answers"
              checked={answers}
              disabled={busy}
              onCheckedChange={setAnswers}
            />
            <label htmlFor="paper-include-answers">在卷末附上参考答案</label>
          </span>
        </ProjectDialog>
      )}
    </ProjectDialog>
  )
}

"use client"
import { ApiError } from "@/api/client"
import { dialog } from "@/components/dialog"
import { ValidatedForm, ValidatedField } from "@/components/validated-form"
import { z } from "zod"
import { requiredText } from "@/lib/account-validation"
import { toast } from "@/components/ui/toast"

import { useState, type DragEvent } from "react"
import {
  ChevronDown,
  ChevronRight,
  ChevronsDownUp,
  ChevronsUpDown,
  GripVertical,
  Plus,
} from "lucide-react"
import { useDashboardAccount } from "@/components/dashboard-account"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import {
  DashboardPage,
  DashboardTableShell,
  DashboardTableStateRow,
  DashboardToolbar,
} from "@/components/dashboard-page"
import { TreeSelect } from "@/components/tree-select"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Textarea } from "@/components/ui/textarea"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import { training, write, type KnowledgePoint } from "./api"
import {
  knowledgePointTree,
  type KnowledgePointNode,
} from "./knowledge-point-tree"
import { pointOptions, useAction } from "./shared"

const endpoint = training + "/knowledge-points"
type Placement = "before" | "inside" | "after"
type Fields = Pick<KnowledgePoint, "name" | "parentId" | "description">

function placementOf(event: DragEvent<HTMLTableRowElement>): Placement {
  const bounds = event.currentTarget.getBoundingClientRect()
  const fraction = (event.clientY - bounds.top) / bounds.height
  if (fraction < 0.25) return "before"
  if (fraction > 0.75) return "after"
  return "inside"
}

function readExpanded(key: string): number[] {
  try {
    const saved: unknown = JSON.parse(sessionStorage.getItem(key) ?? "[]")
    return Array.isArray(saved)
      ? saved.filter((id) => Number.isSafeInteger(id) && id > 0)
      : []
  } catch {
    return []
  }
}

export function KnowledgePoints() {
  const { profile } = useDashboardAccount()
  const storageKey = `learnify.knowledge-points-expanded:${profile?.id ?? ""}`
  const { data, loading, error, reload } =
    useResource<KnowledgePoint[]>(endpoint)
  const rows = data ?? []
  const [expanded, setExpanded] = useState(() => readExpanded(storageKey))
  const [dragging, setDragging] = useState<number>()
  const [target, setTarget] = useState<{ id: number; placement: Placement }>()
  const [editor, setEditor] = useState<{
    point?: KnowledgePoint
    parentId: number | null
  }>()
  const { busy, run } = useAction()
  const movingDisabled = busy || loading
  const byId = new Map(rows.map((point) => [point.id, point]))
  function expand(ids: number[]) {
    setExpanded(ids)
    try {
      sessionStorage.setItem(storageKey, JSON.stringify(ids))
    } catch {}
  }
  function canDrop(id: number, point: KnowledgePoint) {
    let current: KnowledgePoint | undefined = point
    while (current) {
      if (current.id === id) return false
      current =
        current.parentId === null ? undefined : byId.get(current.parentId)
    }
    return true
  }
  function clearDrag() {
    setDragging(undefined)
    setTarget(undefined)
  }
  function move(id: number, targetId: number, placement: Placement) {
    return run(async () => {
      await write(`${endpoint}/${id}/move`, { targetId, placement }, "put")
      reload()
    }, "知识点顺序已保存")
  }
  function visible(
    nodes: KnowledgePointNode[],
    depth = 0
  ): { point: KnowledgePointNode; depth: number }[] {
    return nodes.flatMap((point) => [
      { point, depth },
      ...(expanded.includes(point.id)
        ? visible(point.children ?? [], depth + 1)
        : []),
    ])
  }
  return (
    <DashboardPage>
      <DashboardToolbar
        actions={
          <>
            <Button onClick={() => setEditor({ parentId: null })}>
              <Plus data-icon="inline-start" />
              新建知识点
            </Button>
            <Button
              variant="outline"
              size="icon"
              aria-label="一键展开"
              title="一键展开"
              onClick={() =>
                expand([
                  ...new Set(
                    rows.flatMap((p) =>
                      p.parentId === null ? [] : [p.parentId]
                    )
                  ),
                ])
              }
            >
              <ChevronsUpDown />
            </Button>
            <Button
              variant="outline"
              size="icon"
              aria-label="一键折叠"
              title="一键折叠"
              onClick={() => expand([])}
            >
              <ChevronsDownUp />
            </Button>
          </>
        }
      >
        {null}
      </DashboardToolbar>
      {error ? (
        <ReadError error={error} retry={reload} />
      ) : (
        <DashboardTableShell>
          <Table aria-busy={loading} className="min-w-[680px]">
            <TableHeader>
              <TableRow>
                <TableHead>名称</TableHead>
                <TableHead>描述</TableHead>
                <TableHead className="w-[320px]">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {visible(knowledgePointTree(rows)).map(({ point, depth }) => {
                const siblings = rows.filter(
                  (row) => row.parentId === point.parentId
                )
                const index = siblings.findIndex((row) => row.id === point.id)
                const open = expanded.includes(point.id)
                const placement =
                  target?.id === point.id ? target.placement : undefined
                return (
                  <TableRow
                    key={point.id}
                    className={cn(
                      placement === "inside" && "bg-accent",
                      placement === "before" && "border-t-2 border-t-primary",
                      placement === "after" && "border-b-2 border-b-primary"
                    )}
                    onDragOver={(event) => {
                      if (
                        movingDisabled ||
                        dragging === undefined ||
                        !canDrop(dragging, point)
                      )
                        return
                      event.preventDefault()
                      event.dataTransfer.dropEffect = "move"
                      setTarget({ id: point.id, placement: placementOf(event) })
                    }}
                    onDragLeave={(event) => {
                      if (
                        !(event.relatedTarget instanceof Node) ||
                        !event.currentTarget.contains(event.relatedTarget)
                      )
                        setTarget((value) =>
                          value?.id === point.id ? undefined : value
                        )
                    }}
                    onDrop={(event) => {
                      event.preventDefault()
                      const placement = placementOf(event)
                      clearDrag()
                      if (
                        !movingDisabled &&
                        dragging !== undefined &&
                        canDrop(dragging, point)
                      )
                        void move(dragging, point.id, placement)
                    }}
                  >
                    <TableCell>
                      <div
                        className="flex items-center gap-1"
                        style={{ paddingInlineStart: depth * 20 }}
                      >
                        {point.children ? (
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-expanded={open}
                            aria-label={`${open ? "折叠" : "展开"}${point.name}`}
                            onClick={() =>
                              expand(
                                open
                                  ? expanded.filter((id) => id !== point.id)
                                  : [...expanded, point.id]
                              )
                            }
                          >
                            {open ? <ChevronDown /> : <ChevronRight />}
                          </Button>
                        ) : (
                          <span className="w-7" />
                        )}
                        <span
                          draggable={!movingDisabled}
                          className="cursor-grab"
                          title={`拖动「${point.name}」`}
                          onDragStart={(event) => {
                            event.dataTransfer.effectAllowed = "move"
                            event.dataTransfer.setData(
                              "text/plain",
                              String(point.id)
                            )
                            setDragging(point.id)
                          }}
                          onDragEnd={clearDrag}
                        >
                          <GripVertical className="size-4 text-muted-foreground" />
                        </span>
                        <span>{point.name}</span>
                      </div>
                    </TableCell>
                    <TableCell className="max-w-md min-w-40 wrap-anywhere whitespace-pre-wrap">
                      {point.description || "—"}
                    </TableCell>
                    <TableCell>
                      <div className="flex flex-wrap gap-1">
                        <Button
                          variant="link"
                          size="sm"
                          disabled={movingDisabled || index <= 0}
                          aria-label={`上移「${point.name}」`}
                          onClick={() =>
                            move(point.id, siblings[index - 1].id, "before")
                          }
                        >
                          上移
                        </Button>
                        <Button
                          variant="link"
                          size="sm"
                          disabled={
                            movingDisabled || index >= siblings.length - 1
                          }
                          aria-label={`下移「${point.name}」`}
                          onClick={() =>
                            move(point.id, siblings[index + 1].id, "after")
                          }
                        >
                          下移
                        </Button>
                        <Button
                          variant="link"
                          size="sm"
                          onClick={() => setEditor({ parentId: point.id })}
                        >
                          新建下级
                        </Button>
                        <Button
                          variant="link"
                          size="sm"
                          onClick={() =>
                            setEditor({ point, parentId: point.parentId })
                          }
                        >
                          编辑
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive"
                          disabled={busy}
                          onClick={() =>
                            void dialog.confirm({
                              type: "danger",
                              title: "删除知识点？",
                              content: `将删除知识点「${point.name}」。请先移走或删除下级知识点，并解除试题关联。`,
                              confirmText: "删除知识点",
                              loadingText: "正在删除…",
                              onConfirm: async () => {
                                await write(
                                  `${endpoint}/${point.id}`,
                                  undefined,
                                  "delete"
                                )
                                reload()
                                toast.add({
                                  type: "success",
                                  title: "知识点已删除",
                                })
                              },
                            })
                          }
                        >
                          删除
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                )
              })}
              {!rows.length && (
                <DashboardTableStateRow
                  loading={loading}
                  colSpan={3}
                  emptyText="暂无知识点"
                />
              )}
            </TableBody>
          </Table>
        </DashboardTableShell>
      )}
      {editor && (
        <EditPoint
          {...editor}
          points={rows}
          onClose={() => setEditor(undefined)}
          reloadPoints={reload}
        />
      )}
    </DashboardPage>
  )
}

function EditPoint({
  point,
  parentId,
  points,
  onClose,
  reloadPoints,
}: {
  point?: KnowledgePoint
  parentId: number | null
  points: KnowledgePoint[]
  onClose: () => void
  reloadPoints: () => void
}) {
  const [fields, setFields] = useState<Fields>({
    name: point?.name ?? "",
    parentId,
    description: point?.description ?? "",
  })
  const [busy, setBusy] = useState(false)
  async function save(form: FormData) {
    const name = String(form.get("name")).trim()
    setBusy(true)
    try {
      await write(
        point ? `${endpoint}/${point.id}` : endpoint,
        { ...fields, name, updatedAt: point?.updatedAt },
        point ? "put" : "post"
      )
      toast.add({ type: "success", title: "知识点已保存" })
      reloadPoints()
      onClose()
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) reloadPoints()
      throw error
    } finally {
      setBusy(false)
    }
  }
  return (
    <ProjectDialog
      open
      title={point ? "编辑知识点" : "新建知识点"}
      closeOnEsc={!busy}
      showCloseButton={!busy}
      onOpenChange={(open) => {
        if (!open && !busy) onClose()
      }}
      footer={
        <>
          <Button variant="outline" disabled={busy} onClick={onClose}>
            取消
          </Button>
          <Button type="submit" form="exam-knowledge-point" disabled={busy}>
            {busy ? "正在保存…" : "保存"}
          </Button>
        </>
      }
    >
      <ValidatedForm
        schema={z.object({ name: requiredText("请输入知识点名称") })}
        id="exam-knowledge-point"
        save={save}
      >
        <FieldGroup>
          <ValidatedField name="name">
            {(input) => (
              <>
                <FieldLabel htmlFor="point-name">名称</FieldLabel>
                <Input
                  id="point-name"
                  defaultValue={fields.name}
                  disabled={busy}
                  {...input}
                />
              </>
            )}
          </ValidatedField>
          <Field>
            <FieldLabel htmlFor="point-parent">上级知识点</FieldLabel>
            <TreeSelect
              id="point-parent"
              options={[
                { value: "", label: "一级知识点" },
                ...pointOptions(points, point?.id),
              ]}
              value={fields.parentId?.toString() ?? ""}
              placeholder="留空则创建为一级知识点"
              searchPlaceholder="搜索知识点"
              emptyText="没有匹配的知识点"
              disabled={busy}
              onChange={(value) =>
                setFields({ ...fields, parentId: value ? Number(value) : null })
              }
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="point-description">描述</FieldLabel>
            <Textarea
              id="point-description"
              rows={3}
              disabled={busy}
              value={fields.description}
              onChange={(event) =>
                setFields({ ...fields, description: event.target.value })
              }
            />
          </Field>
        </FieldGroup>
      </ValidatedForm>
    </ProjectDialog>
  )
}

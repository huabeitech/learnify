"use client"

import { toast } from "@/components/ui/toast"
import { dialog } from "@/components/dialog"
import { Fragment, useState } from "react"
import { Controller, useFormContext } from "react-hook-form"
import { z } from "zod"
import { Ellipsis, Folder, LayoutGrid, Plus } from "lucide-react"
import { Field, FieldLabel } from "@/components/ui/field"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu"
import {
  Select,
  SelectTrigger,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectValue,
} from "@/components/ui/select"
import {
  ActionDialog,
  TextField,
  ReadError,
  Loading,
} from "@/features/people/shared"
import { requiredText } from "@/lib/account-validation"
import { cn } from "@/lib/utils"
import { training, write, type Named, type Material } from "./api"
import type { useResource } from "@/hooks/use-dashboard-paged-list"

export const categoriesUrl = training + "/paper-categories"
type Category = Named & { count: number }
export type CategoryOverview = {
  categories: Category[]
  total: number
  uncategorized: number
}

export function CategorySelect({
  categories,
  value,
  onChange,
  name,
  disabled,
  onBlur,
  triggerRef,
}: {
  categories: Named[]
  value: number
  onChange: (id: number) => void
  name?: string
  disabled?: boolean
  onBlur?: () => void
  triggerRef?: React.Ref<HTMLButtonElement>
}) {
  return (
    <Select
      name={name}
      value={String(value)}
      disabled={disabled}
      onValueChange={(v) => {
        if (v !== null) onChange(Number(v))
      }}
    >
      <SelectTrigger
        ref={triggerRef}
        onBlur={onBlur}
        id="paper-category-select"
        aria-label="试卷分类"
        className="max-w-56 min-w-0"
      >
        <SelectValue>
          {categories.find((c) => c.id === value)?.name ?? "未分类"}
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        <SelectGroup>
          <SelectItem value="0">未分类</SelectItem>
          {categories.map((c) => (
            <SelectItem key={c.id} value={String(c.id)}>
              {c.name}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
    </Select>
  )
}

function MoveCategoryField({
  paper,
  categories,
}: {
  paper: Material
  categories: Category[]
}) {
  const { control } = useFormContext()
  return (
    <Field>
      <FieldLabel htmlFor="paper-category-select">试卷分类</FieldLabel>
      <Controller
        control={control}
        name="categoryId"
        defaultValue={String(paper.categoryId ?? 0)}
        render={({ field }) => (
          <CategorySelect
            categories={categories}
            name={field.name}
            value={Number(field.value)}
            onChange={(id) => field.onChange(String(id))}
            onBlur={field.onBlur}
            triggerRef={field.ref}
          />
        )}
      />
    </Field>
  )
}

export function MovePaperDialog({
  paper,
  categories,
  close,
  onSaved,
}: {
  paper: Material
  categories: Category[]
  close: () => void
  onSaved: () => void
}) {
  return (
    <ActionDialog
      title="调整分类"
      description={paper.name}
      close={close}
      schema={z.object({ categoryId: z.string().regex(/^\d+$/) })}
      action={async (form) => {
        await write(
          training + "/papers/" + paper.id + "/category",
          { categoryId: Number(form.get("categoryId")) },
          "put"
        )
        onSaved()
      }}
    >
      <MoveCategoryField paper={paper} categories={categories} />
    </ActionDialog>
  )
}

export function PaperCategorySidebar({
  resource,
  selected,
  onSelect,
  dragged,
  onMove,
}: {
  resource: ReturnType<typeof useResource<CategoryOverview>>
  selected: number | null
  dragged: Material[]
  onMove: (id: number, name: string) => void
  onSelect: (id: number | null) => void
}) {
  const [hovered, setHovered] = useState<number | null>(null)
  const [editing, setEditing] = useState<Category | null>()
  const { data } = resource
  const rows = [
    { id: null, name: "全部试卷", count: data?.total },
    { id: 0, name: "未分类", count: data?.uncategorized },
    ...(data?.categories ?? []).map((category) => ({ ...category, category })),
  ]
  return (
    <ScrollArea className="h-full min-w-0">
      <aside aria-label="试卷分类" className="grid gap-1 p-3">
        <div className="mb-2 flex items-center justify-between px-2">
          <h2 className="font-semibold">试卷分类</h2>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="新建分类"
            title="新建分类"
            onClick={() => setEditing(null)}
          >
            <Plus />
          </Button>
        </div>
        {resource.error && (
          <ReadError error={resource.error} retry={resource.reload} />
        )}
        {!data && resource.loading && <Loading />}
        {rows.map((row) => {
          const category = "category" in row ? row.category : undefined
          const canDrop =
            row.id !== null &&
            dragged.some((p) => (p.categoryId ?? 0) !== row.id)
          const active = selected === row.id
          const Icon = row.id === null ? LayoutGrid : Folder
          return (
            <Fragment key={row.id ?? "all"}>
              <div
                onDragOver={(event) => {
                  if (canDrop) {
                    event.preventDefault()
                    event.dataTransfer.dropEffect = "move"
                    setHovered(row.id)
                  }
                }}
                onDragLeave={(event) => {
                  if (
                    !event.currentTarget.contains(
                      event.relatedTarget as Node | null
                    )
                  )
                    setHovered(null)
                }}
                onDrop={(event) => {
                  if (canDrop && row.id !== null) {
                    event.preventDefault()
                    setHovered(null)
                    onMove(row.id, row.name)
                  }
                }}
                className={cn(
                  "flex min-w-0 items-center rounded-md hover:bg-muted",
                  canDrop &&
                    hovered === row.id &&
                    "bg-accent ring-2 ring-primary ring-inset",
                  active &&
                    "bg-(--nav-selected-bg) text-(--nav-selected-text) hover:bg-(--nav-selected-bg)"
                )}
              >
                <button
                  type="button"
                  title={row.name}
                  aria-pressed={active}
                  onClick={() => onSelect(row.id)}
                  className="flex min-w-0 flex-1 items-center gap-2 rounded-md px-2 py-2 text-left text-sm"
                >
                  <Icon className="size-4 shrink-0" />
                  <span className="truncate">{row.name}</span>
                  <span className="ml-auto tabular-nums">{row.count}</span>
                </button>
                {category && active && (
                  <DropdownMenu>
                    <DropdownMenuTrigger
                      render={<Button variant="ghost" size="icon-sm" />}
                      aria-label={row.name + "的分类操作"}
                    >
                      <Ellipsis />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuGroup>
                        <DropdownMenuItem onClick={() => setEditing(category)}>
                          重命名
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          variant="destructive"
                          onClick={() =>
                            void dialog.confirm({
                              type: "danger",
                              title: "删除分类？",
                              content: `将删除分类「${category.name}」。仅可删除空分类。`,
                              confirmText: "删除分类",
                              loadingText: "正在删除…",
                              onConfirm: async () => {
                                await write(
                                  `${categoriesUrl}/${category.id}`,
                                  undefined,
                                  "delete"
                                )
                                if (selected === category.id) onSelect(null)
                                resource.reload()
                                toast.add({
                                  type: "success",
                                  title: "分类已删除",
                                })
                              },
                            })
                          }
                        >
                          删除分类
                        </DropdownMenuItem>
                      </DropdownMenuGroup>
                    </DropdownMenuContent>
                  </DropdownMenu>
                )}
              </div>
              {row.id === 0 && !!data?.categories.length && (
                <div className="mx-2 my-1">
                  <Separator aria-hidden="true" />
                </div>
              )}
            </Fragment>
          )
        })}
      </aside>
      {editing !== undefined && (
        <ActionDialog
          title={editing ? "重命名分类" : "新建分类"}
          submit={editing ? "保存" : "创建"}
          close={() => setEditing(undefined)}
          schema={z.object({ name: requiredText("请输入分类名称") })}
          action={async (form) => {
            await write(
              editing ? categoriesUrl + "/" + editing.id : categoriesUrl,
              { name: String(form.get("name")).trim() },
              editing ? "put" : "post"
            )
            resource.reload()
          }}
        >
          <TextField
            label="分类名称"
            name="name"
            defaultValue={editing?.name ?? ""}
            autoFocus
            required
          />
        </ActionDialog>
      )}
    </ScrollArea>
  )
}

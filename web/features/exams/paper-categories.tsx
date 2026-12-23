"use client"

import {
  CategoryList,
  CategoryRow,
  CategoryDialog,
  CategoryOptions,
  DeleteCategoryItem,
} from "@/components/dashboard/category-list"
import { toast } from "@/components/ui/toast"
import { useState } from "react"
import { Controller, useFormContext } from "react-hook-form"
import { z } from "zod"
import { Field, FieldLabel } from "@/components/ui/field"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  DropdownMenuGroup,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu"
import { Select, SelectTrigger, SelectValue } from "@/components/ui/select"
import { ActionDialog } from "@/features/people/shared"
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
      <CategoryOptions categories={categories} />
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
      <CategoryList
        title="试卷分类"
        resource={resource}
        onCreate={() => setEditing(null)}
      >
        {rows.map((row) => {
          const category = "category" in row ? row.category : undefined
          const canDrop =
            row.id !== null &&
            dragged.some((p) => (p.categoryId ?? 0) !== row.id)
          const active = selected === row.id
          return (
            <CategoryRow
              key={row.id ?? "all"}
              row={row}
              active={active}
              onSelect={onSelect}
              divider={row.id === 0 && !!data?.categories.length}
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
              className={
                canDrop && hovered === row.id
                  ? "bg-accent ring-2 ring-primary ring-inset"
                  : undefined
              }
            >
              {category && (
                <DropdownMenuGroup>
                  <DropdownMenuItem onClick={() => setEditing(category)}>
                    重命名
                  </DropdownMenuItem>
                  <DeleteCategoryItem
                    content={`将删除分类「${category.name}」。仅可删除空分类。`}
                    onConfirm={async () => {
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
                    }}
                  />
                </DropdownMenuGroup>
              )}
            </CategoryRow>
          )
        })}
      </CategoryList>
      {editing !== undefined && (
        <CategoryDialog
          category={editing}
          close={() => setEditing(undefined)}
          action={async (form) => {
            await write(
              editing ? categoriesUrl + "/" + editing.id : categoriesUrl,
              { name: String(form.get("name")).trim() },
              editing ? "put" : "post"
            )
            resource.reload()
          }}
        />
      )}
    </ScrollArea>
  )
}

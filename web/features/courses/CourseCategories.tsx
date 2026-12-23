"use client"

import {
  CategoryList,
  CategoryRow,
  CategoryDialog,
  CategoryOptions,
  DeleteCategoryItem,
} from "@/components/dashboard/category-list"
import { toast } from "@/components/ui/toast"
import { useState, type Ref } from "react"

import {
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Select, SelectTrigger, SelectValue } from "@/components/ui/select"
import { write } from "@/features/exams/api"
import { useAction } from "@/features/exams/shared"
import type { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  courseCategoriesURL,
  type CourseCategory,
  type CourseCategoryOverview,
} from "./api"

export function CourseCategorySelect({
  categories,
  value,
  onChange,
  onBlur,
  triggerRef,
  disabled,
}: {
  categories: CourseCategory[]
  value: string
  onChange: (value: string) => void
  onBlur: () => void
  triggerRef: Ref<HTMLButtonElement>
  disabled?: boolean
}) {
  return (
    <Select
      value={value}
      disabled={disabled}
      onValueChange={(value) => {
        if (value !== null) onChange(value)
      }}
    >
      <SelectTrigger
        id="course-category-select"
        ref={triggerRef}
        onBlur={onBlur}
        className="w-full min-w-0 data-[size=default]:h-11 md:data-[size=default]:h-10 [&_[data-slot=select-value]]:truncate"
      >
        <SelectValue>
          {value === "0"
            ? "未分类"
            : (categories.find(({ id }) => String(id) === value)?.name ??
              "请选择分类")}
        </SelectValue>
      </SelectTrigger>
      <CategoryOptions categories={categories} />
    </Select>
  )
}

export function CourseCategorySidebar({
  resource,
  selected,
  onSelect,
}: {
  resource: ReturnType<typeof useResource<CourseCategoryOverview>>
  selected: number | null
  onSelect: (id: number | null) => void
}) {
  const [editing, setEditing] = useState<CourseCategory | null>()
  const { busy, run } = useAction()
  const { data, reload } = resource
  const categories = data?.categories ?? []
  const rows = [
    { id: null, name: "全部课程", count: data?.total },
    { id: 0, name: "未分类", count: data?.uncategorized },
    ...categories.map((category, index) => ({
      ...category,
      category,
      previous: categories[index - 1],
      next: categories[index + 1],
    })),
  ]

  function move(
    category: CourseCategory,
    target: CourseCategory,
    placement: "before" | "after"
  ) {
    void run(async () => {
      await write(
        `${courseCategoriesURL}/${category.id}/move`,
        { targetId: target.id, placement },
        "put"
      )
      reload()
    }, "分类顺序已更新")
  }

  return (
    <ScrollArea className="h-full min-w-0">
      <CategoryList
        title="课程分类"
        resource={resource}
        onCreate={() => setEditing(null)}
      >
        {rows.map((row) => {
          const category = "category" in row ? row.category : undefined
          const active = selected === row.id
          const previous = "previous" in row ? row.previous : undefined
          const next = "next" in row ? row.next : undefined
          return (
            <CategoryRow
              key={row.id ?? "all"}
              row={row}
              active={active}
              onSelect={onSelect}
              divider={row.id === 0 && categories.length > 0}
              className={active ? "font-medium" : undefined}
            >
              {category && (
                <>
                  <DropdownMenuGroup>
                    <DropdownMenuItem onClick={() => setEditing(category)}>
                      重命名
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      disabled={!previous || busy || resource.loading}
                      onClick={() =>
                        previous && move(category, previous, "before")
                      }
                    >
                      上移
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      disabled={!next || busy || resource.loading}
                      onClick={() => next && move(category, next, "after")}
                    >
                      下移
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DeleteCategoryItem
                      content={`将删除分类「${category.name}」。请先移出分类下的所有课程。`}
                      onConfirm={async () => {
                        await write(
                          `${courseCategoriesURL}/${category.id}`,
                          undefined,
                          "delete"
                        )
                        if (selected === category.id) onSelect(null)
                        reload()
                        toast.add({
                          type: "success",
                          title: "分类已删除",
                        })
                      }}
                    />
                  </DropdownMenuGroup>
                </>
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
              editing
                ? `${courseCategoriesURL}/${editing.id}`
                : courseCategoriesURL,
              { name: String(form.get("name")).trim() },
              editing ? "put" : "post"
            )
            reload()
          }}
        />
      )}
    </ScrollArea>
  )
}

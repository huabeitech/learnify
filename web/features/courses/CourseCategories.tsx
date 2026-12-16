"use client"

import { toast } from "@/components/ui/toast"
import { dialog } from "@/components/dialog"
import { Fragment, useState, type Ref } from "react"
import { Ellipsis, Folder, LayoutGrid, Plus } from "lucide-react"
import { z } from "zod"

import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { ScrollArea } from "@/components/ui/scroll-area"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { write } from "@/features/exams/api"
import { useAction } from "@/features/exams/shared"
import {
  ActionDialog,
  Loading,
  ReadError,
  TextField,
} from "@/features/people/shared"
import type { useResource } from "@/hooks/use-dashboard-paged-list"
import { requiredText } from "@/lib/account-validation"
import { cn } from "@/lib/utils"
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
      <SelectContent>
        <SelectGroup>
          <SelectItem value="0">未分类</SelectItem>
          {categories.map(({ id, name }) => (
            <SelectItem key={id} value={String(id)}>
              {name}
            </SelectItem>
          ))}
        </SelectGroup>
      </SelectContent>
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
      <aside aria-label="课程分类" className="grid gap-1 p-3">
        <div className="mb-2 flex items-center justify-between px-2">
          <h2 className="font-semibold">课程分类</h2>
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
        {resource.error && <ReadError error={resource.error} retry={reload} />}
        {!data && resource.loading && <Loading />}
        {rows.map((row) => {
          const category = "category" in row ? row.category : undefined
          const active = selected === row.id
          const previous = "previous" in row ? row.previous : undefined
          const next = "next" in row ? row.next : undefined
          const Icon = row.id === null ? LayoutGrid : Folder
          return (
            <Fragment key={row.id ?? "all"}>
              <div
                className={cn(
                  "flex min-w-0 items-center rounded-md hover:bg-muted",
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
                        <DropdownMenuItem
                          variant="destructive"
                          onClick={() =>
                            void dialog.confirm({
                              type: "danger",
                              title: "删除分类？",
                              content: `将删除分类「${category.name}」。请先移出分类下的所有课程。`,
                              confirmText: "删除分类",
                              loadingText: "正在删除…",
                              onConfirm: async () => {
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
              {row.id === 0 && categories.length > 0 && (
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
              editing
                ? `${courseCategoriesURL}/${editing.id}`
                : courseCategoriesURL,
              { name: String(form.get("name")).trim() },
              editing ? "put" : "post"
            )
            reload()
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

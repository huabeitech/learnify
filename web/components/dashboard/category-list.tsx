"use client"

import type { ComponentProps, ReactNode } from "react"
import { Ellipsis, Folder, LayoutGrid, Plus } from "lucide-react"
import { z } from "zod"

import { dialog } from "@/components/dialog"
import { SelectContent, SelectGroup, SelectItem } from "@/components/ui/select"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Separator } from "@/components/ui/separator"
import {
  ActionDialog,
  Loading,
  ReadError,
  TextField,
} from "@/features/people/shared"
import type { useResource } from "@/hooks/use-dashboard-paged-list"
import { requiredText } from "@/lib/account-validation"
import { cn } from "@/lib/utils"

export function CategoryList({
  title,
  onCreate,
  resource,
  children,
}: {
  title: string
  onCreate: () => void
  resource: ReturnType<typeof useResource>
  children: ReactNode
}) {
  return (
    <aside aria-label={title} className="dashboard-list-side grid gap-1 p-3">
      <div className="mb-2 flex items-center justify-between px-2">
        <h2 className="font-semibold">{title}</h2>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="新建分类"
          title="新建分类"
          onClick={onCreate}
        >
          <Plus />
        </Button>
      </div>
      {resource.error && (
        <ReadError error={resource.error} retry={resource.reload} />
      )}
      {!resource.data && resource.loading && <Loading />}
      {children}
    </aside>
  )
}

export function CategoryRow({
  row,
  active,
  onSelect,
  divider,
  children,
  className,
  ...props
}: Omit<ComponentProps<"div">, "onSelect"> & {
  row: { id: number | null; name: string; count?: number }
  active: boolean
  onSelect: (id: number | null) => void
  divider: boolean
}) {
  const Icon = row.id === null ? LayoutGrid : Folder
  return (
    <>
      <div
        {...props}
        className={cn(
          "flex min-w-0 items-center rounded-md hover:bg-muted",
          className,
          active &&
            "bg-(--nav-selected-bg) text-(--nav-selected-text) hover:bg-(--nav-selected-bg)"
        )}
      >
        <button
          type="button"
          title={row.name}
          aria-pressed={active}
          onClick={() => onSelect(row.id)}
          className="flex min-w-0 flex-1 items-center gap-2 rounded-md p-2 text-left text-sm"
        >
          <Icon className="size-4 shrink-0" />
          <span className="truncate">{row.name}</span>
          <span className="ml-auto tabular-nums">{row.count}</span>
        </button>
        {active && children && (
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button variant="ghost" size="icon-sm" />}
              aria-label={row.name + "的分类操作"}
            >
              <Ellipsis />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">{children}</DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
      {divider && (
        <div className="mx-2 my-1">
          <Separator aria-hidden="true" />
        </div>
      )}
    </>
  )
}

export function CategoryDialog({
  category,
  close,
  action,
}: {
  category: { name: string } | null
  close: () => void
  action: (form: FormData) => Promise<void>
}) {
  return (
    <ActionDialog
      title={category ? "重命名分类" : "新建分类"}
      submit={category ? "保存" : "创建"}
      close={close}
      schema={z.object({ name: requiredText("请输入分类名称") })}
      action={action}
    >
      <TextField
        label="分类名称"
        name="name"
        defaultValue={category?.name ?? ""}
        autoFocus
        required
      />
    </ActionDialog>
  )
}

export function CategoryOptions({
  categories,
}: {
  categories: { id: number; name: string }[]
}) {
  return (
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
  )
}

export function DeleteCategoryItem({
  content,
  onConfirm,
}: {
  content: string
  onConfirm: () => Promise<void>
}) {
  return (
    <DropdownMenuItem
      variant="destructive"
      onClick={() =>
        void dialog.confirm({
          type: "danger",
          title: "删除分类？",
          content,
          confirmText: "删除分类",
          loadingText: "正在删除…",
          onConfirm,
        })
      }
    >
      删除分类
    </DropdownMenuItem>
  )
}

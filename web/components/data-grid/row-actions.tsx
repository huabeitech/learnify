"use client"

import type { RowData } from "@tanstack/react-table"
import { EllipsisIcon, LoaderCircleIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

import type { DataGridColumn } from "./data-grid"

type RowAction = {
  label: string
  onSelect: () => void
  disabled?: boolean
  destructive?: boolean
}

type RowActions = {
  label: string
  items: (RowAction | false | undefined)[]
  primary?: RowAction | false
  busy?: boolean
}

export function dataGridActionsColumn<T extends RowData>(
  getActions: (row: T) => RowActions,
  { inline = false, showSingle = true } = {}
): DataGridColumn<T> {
  const width = inline ? 112 : 64
  return {
    id: "actions",
    header: () => <span className="block text-center text-sm">操作</span>,
    size: width,
    minSize: width,
    enableHiding: false,
    enablePinning: false,
    enableResizing: false,
    cell: ({ row }) => (
      <RowActionsCell
        {...getActions(row.original)}
        showSingle={inline && showSingle}
      />
    ),
  }
}

function RowActionsCell({
  label,
  items,
  primary,
  busy,
  showSingle,
}: RowActions & { showSingle: boolean }) {
  const actions = items.filter((item): item is RowAction => Boolean(item))
  const direct = primary || (showSingle && actions.length === 1 && actions[0])
  const menu = direct && !primary ? [] : actions
  if (!direct && !menu.length)
    return <span className="w-full text-center text-muted-foreground">—</span>

  return (
    <div className="flex w-full items-center justify-center gap-0.5">
      {direct && (
        <Button
          variant={direct.destructive ? "destructive" : "ghost"}
          className={
            direct.destructive
              ? undefined
              : "text-(--nav-selected-text) hover:bg-(--nav-selected-bg)"
          }
          size="xs"
          aria-label={`${direct.label} · ${label}`}
          aria-busy={busy || undefined}
          data-slot="data-grid-row-actions-trigger"
          disabled={busy || direct.disabled}
          onClick={direct.onSelect}
        >
          {busy && (
            <LoaderCircleIcon
              aria-hidden
              className="motion-safe:animate-spin"
            />
          )}
          {direct.label}
        </Button>
      )}
      {menu.length > 0 && (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant="ghost"
                size="icon-sm"
                className="text-muted-foreground"
              />
            }
            aria-label={busy ? `${label}的操作正在处理` : `${label}的更多操作`}
            aria-busy={busy || undefined}
            data-slot="data-grid-row-actions-trigger"
            disabled={busy}
          >
            {busy ? (
              <LoaderCircleIcon
                aria-hidden
                className="motion-safe:animate-spin"
              />
            ) : (
              <EllipsisIcon aria-hidden />
            )}
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuGroup>
              {menu.map((action) => (
                <DropdownMenuItem
                  key={action.label}
                  disabled={action.disabled}
                  onClick={action.onSelect}
                  variant={action.destructive ? "destructive" : "default"}
                >
                  {action.label}
                </DropdownMenuItem>
              ))}
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      )}
    </div>
  )
}

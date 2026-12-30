"use client"

import {
  Subscribe,
  type ColumnDef,
  type ColumnPinningState,
  type RowData,
} from "@tanstack/react-table"
import { Columns3 } from "lucide-react"
import { useEffect, type DragEvent, type ReactNode } from "react"
import { cn } from "@/lib/utils"
import { Checkbox } from "@/components/ui/checkbox"

import {
  DashboardPage,
  DashboardTableSummary,
  DashboardToolbar,
} from "@/components/dashboard-page"
import { Pager, ReadError } from "@/components/dashboard/list/list-feedback"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Empty, EmptyTitle } from "@/components/ui/empty"
import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"

import { DataGrid as TablecnGrid } from "./tablecn/data-grid"
import type { DataGridFeatures } from "./tablecn/data-grid-features"
import type { RowHeightValue } from "./tablecn/data-grid-types"
import { getColumnLabel } from "./tablecn/data-grid-utils"
import { useDataGrid } from "./tablecn/use-data-grid"

export type DataGridColumn<T extends RowData> = ColumnDef<DataGridFeatures, T>

type DataGridProps<T extends RowData> = {
  label: string
  columns: DataGridColumn<T>[]
  rowKey: (row: T) => string
  list: ReturnType<typeof useDashboardPagedList<T>>
  emptyText: string
  onRowClick?: (row: T) => void
  onSelectedRowsDragStart?: (event: DragEvent, rows: T[]) => void
  onSelectedRowsDragEnd?: () => void
  initialRowHeight?: RowHeightValue
  initialColumnPinning?: Partial<ColumnPinningState>
  showColumnPicker?: boolean
  filters?: ReactNode
  actions?: ReactNode
}

function selectionColumn<T extends RowData>(): DataGridColumn<T> {
  return {
    id: "select",
    size: 42,
    minSize: 42,
    enableHiding: false,
    enableResizing: false,
    enablePinning: false,
    header: ({ table }) => (
      <Subscribe source={table.store} selector={(state) => state.rowSelection}>
        {() => (
          <Checkbox
            aria-label="选择本页全部行"
            checked={table.getIsAllRowsSelected()}
            indeterminate={
              !table.getIsAllRowsSelected() && table.getIsSomeRowsSelected()
            }
            disabled={!table.getRowModel().rows.length}
            onCheckedChange={(checked) => table.toggleAllRowsSelected(checked)}
          />
        )}
      </Subscribe>
    ),
    cell: ({ row }) => (
      <Checkbox
        aria-label={`选择第 ${row.index + 1} 行`}
        checked={row.getIsSelected()}
        onCheckedChange={(checked) => row.toggleSelected(checked)}
      />
    ),
  }
}

const emptyRows: never[] = []

// Learnify's server-paginated adapter for the Tablecn Data Grid registry.
export function DataGrid<T extends RowData>({
  label,
  columns,
  rowKey,
  list,
  emptyText,
  onRowClick,
  onSelectedRowsDragStart,
  onSelectedRowsDragEnd,
  initialRowHeight = "short",
  initialColumnPinning,
  showColumnPicker = true,
  filters,
  actions,
}: DataGridProps<T>) {
  const rows = list.rows.length ? list.rows : emptyRows
  const selectionEnabled = !!onSelectedRowsDragStart
  const grid = useDataGrid({
    data: rows,
    columns: selectionEnabled ? [selectionColumn<T>(), ...columns] : columns,
    getRowId: rowKey,
    initialState: {
      rowHeight: initialRowHeight,
      ...(initialColumnPinning && {
        columnPinning: {
          start: initialColumnPinning.start ?? [],
          end: initialColumnPinning.end ?? [],
        },
      }),
    },
    readOnly: true,
    enableSorting: false,
    enableRowSelection: selectionEnabled,
    enableSingleCellSelection: true,
    enableColumnSelection: true,
  })
  const { table } = grid
  useEffect(() => {
    if (selectionEnabled && table.getHasRowSelection())
      table.clearRowSelection()
  }, [rows, table, selectionEnabled])
  const showEmpty = !list.rows.length
  const hideableColumns = table
    .getAllLeafColumns()
    .filter((column) => column.getCanHide())

  return (
    <DashboardPage className="h-full min-h-0">
      {(filters || actions || selectionEnabled || showColumnPicker) && (
        <DashboardToolbar
          className="shrink-0"
          actions={
            <>
              {showColumnPicker && hideableColumns.length > 0 && (
                <DropdownMenu>
                  <DropdownMenuTrigger render={<Button variant="outline" />}>
                    <Columns3 data-icon="inline-start" />
                    显示列
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuGroup>
                      {hideableColumns.map((column) => (
                        <DropdownMenuCheckboxItem
                          key={column.id}
                          checked={column.getIsVisible()}
                          disabled={
                            column.getIsVisible() &&
                            table.getVisibleLeafColumns().length === 1
                          }
                          closeOnClick={false}
                          onCheckedChange={(visible) =>
                            column.toggleVisibility(visible)
                          }
                        >
                          {getColumnLabel(column)}
                        </DropdownMenuCheckboxItem>
                      ))}
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
              {actions}
            </>
          }
        >
          {filters}
          {selectionEnabled && (
            <Subscribe
              source={table.store}
              selector={(state) => Object.keys(state.rowSelection).length}
            >
              {(count) =>
                count > 0 && (
                  <span className="text-sm text-muted-foreground">
                    已选 {count} 行，可拖动
                  </span>
                )
              }
            </Subscribe>
          )}
        </DashboardToolbar>
      )}
      {list.error ? (
        <ReadError error={list.error} retry={list.reload} />
      ) : (
        <div className="flex min-h-0 min-w-0 flex-1 flex-col overflow-hidden rounded-b-md">
          <TablecnGrid
            {...grid}
            onClick={
              onRowClick &&
              ((event) => {
                if (
                  !(event.target instanceof Element) ||
                  event.target.closest(
                    "a,button,input,select,textarea,[role=button]"
                  )
                )
                  return
                const id = event.target.closest<HTMLElement>(
                  '[data-slot="data-grid-cell"]'
                )?.dataset.rowId
                if (id) onRowClick(table.getRow(id).original)
              })
            }
            dragSelectedRows={selectionEnabled}
            onDragStart={
              onSelectedRowsDragStart &&
              ((event) => {
                const selected = table
                  .getRowModel()
                  .rows.filter((row) => row.getIsSelected())
                onSelectedRowsDragStart(
                  event,
                  selected.map((row) => row.original)
                )
              })
            }
            onDragEnd={onSelectedRowsDragEnd}
            aria-label={label}
            aria-busy={list.loading}
            stretchColumns
            className={cn(
              "min-h-0 min-w-0 [&_[data-column-id=actions]]:grow-0 [&_[data-slot=data-grid]]:rounded-none [&_[data-slot=data-grid]]:border-0",
              onRowClick && "[&_[data-slot=data-grid-cell]]:cursor-pointer",
              showEmpty ? "shrink-0" : "flex-1"
            )}
          />
          {showEmpty && (
            <Empty role="status">
              <EmptyTitle className="text-muted-foreground">
                {list.loading ? "正在加载…" : emptyText}
              </EmptyTitle>
            </Empty>
          )}
          <DashboardTableSummary>
            <Pager paging={list} compact />
          </DashboardTableSummary>
        </div>
      )}
    </DashboardPage>
  )
}

"use client"

import type { Key, ReactNode } from "react"
import type { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import {
  DashboardPage,
  DashboardTableShell,
  DashboardTableStateRow,
  DashboardToolbar,
} from "@/components/dashboard-page"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Pager, ReadError } from "./list-feedback"

type ListContent<T> =
  | {
      columns: {
        key: string
        label: ReactNode
        render: (item: T) => ReactNode
      }[]
      rowKey: (item: T) => Key
      renderContent?: never
    }
  | {
      renderContent: (items: T[]) => ReactNode
      columns?: never
      rowKey?: never
    }

export function DashboardListPage<T>(
  props: ListContent<T> & {
    list: ReturnType<typeof useDashboardPagedList<T>>
    filters?: ReactNode
    actions?: ReactNode
    emptyText: string
  }
) {
  const { list, filters, actions, emptyText } = props
  return (
    <DashboardPage>
      {(filters || actions) && (
        <DashboardToolbar actions={actions}>{filters}</DashboardToolbar>
      )}
      {list.error ? (
        <ReadError error={list.error} retry={list.reload} />
      ) : (
        <DashboardTableShell pagination={<Pager paging={list} />}>
          {props.renderContent ? (
            list.rows.length ? (
              props.renderContent(list.rows)
            ) : (
              <p
                role="status"
                className="px-4 py-12 text-center text-sm text-muted-foreground"
              >
                {list.loading ? "正在加载…" : emptyText}
              </p>
            )
          ) : (
            <Table aria-busy={list.loading}>
              <TableHeader>
                <TableRow>
                  {props.columns.map((column) => (
                    <TableHead key={column.key}>{column.label}</TableHead>
                  ))}
                </TableRow>
              </TableHeader>
              <TableBody>
                {list.rows.map((item) => (
                  <TableRow key={props.rowKey(item)}>
                    {props.columns.map((column) => (
                      <TableCell key={column.key}>
                        {column.render(item)}
                      </TableCell>
                    ))}
                  </TableRow>
                ))}
                {!list.rows.length && (
                  <DashboardTableStateRow
                    colSpan={props.columns.length}
                    loading={list.loading}
                    emptyText={emptyText}
                  />
                )}
              </TableBody>
            </Table>
          )}
        </DashboardTableShell>
      )}
    </DashboardPage>
  )
}

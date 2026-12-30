"use client"

import { useState } from "react"
import { useAdmin } from "./admin-context"
import { RefreshCw } from "lucide-react"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/components/ui/sheet"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { admin, date } from "./api"
import { col } from "./grid"
import { type Inquiry, RequestDecision } from "./service-requests"

type Row = Inquiry & {
  organizationId: number
  organizationName: string
  operator: string
}
const statuses = {
  pending: "待处理",
  approved: "已通过",
  returned: "未通过",
  followed: "已跟进",
}
const kind = (r: Row) => (r.trial ? "专业版试用" : "购买咨询")
const status = (r: Row) =>
  !r.resolvedAt
    ? "pending"
    : !r.accepted
      ? "returned"
      : r.trial
        ? "approved"
        : "followed"
function Status({ row }: { row: Row }) {
  return (
    <Badge
      variant={
        !row.resolvedAt ? "outline" : row.accepted ? "secondary" : "destructive"
      }
      className={
        !row.resolvedAt
          ? "border-primary/25 bg-primary/5 text-primary"
          : undefined
      }
    >
      {statuses[status(row)]}
    </Badge>
  )
}

function RequestSheet({
  row,
  close,
  done,
}: {
  row: Row
  close: () => void
  done: () => void
}) {
  const { openOrganization } = useAdmin()
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) close()
      }}
    >
      <SheetContent className="data-[side=right]:w-full data-[side=right]:sm:max-w-lg">
        <SheetHeader className="border-b pr-12">
          <SheetTitle className="flex items-center gap-3">
            {kind(row)}
            <Status row={row} />
          </SheetTitle>
          <SheetDescription>
            申请 #{row.id} · {date(row.createdAt)}
          </SheetDescription>
        </SheetHeader>
        <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 pb-6 text-sm wrap-anywhere">
          <dl className="grid grid-cols-[5rem_minmax(0,1fr)] gap-y-4">
            <dt className="text-muted-foreground">所属组织</dt>
            <dd>
              <button
                type="button"
                className="font-medium text-primary hover:underline"
                onClick={() => openOrganization(row.organizationId)}
              >
                {row.organizationName || "组织 #" + row.organizationId}
              </button>
            </dd>
            {Object.entries({
              联系人: row.contact,
              联系电话: row.phone,
              联系邮箱: row.email,
              ...(row.members > 0 ? { 意向人数: row.members + " 人" } : {}),
              需求说明: row.note || "未填写",
            }).map(([label, value]) => (
              <div key={label} className="contents">
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="whitespace-pre-wrap">{value}</dd>
              </div>
            ))}
          </dl>
          <section className="space-y-3 border-t pt-5">
            <h3 className="font-semibold">
              {row.resolvedAt
                ? "处理记录"
                : row.trial
                  ? "审核试用申请"
                  : "跟进购买咨询"}
            </h3>
            {row.resolvedAt ? (
              <>
                <p className="text-muted-foreground">
                  {row.operator || "—"} · {date(row.resolvedAt)}
                </p>
                <p className="whitespace-pre-wrap">
                  {row.feedback || "未填写处理说明"}
                </p>
              </>
            ) : (
              <RequestDecision
                row={row}
                org={String(row.organizationId)}
                reload={done}
              />
            )}
          </section>
        </div>
      </SheetContent>
    </Sheet>
  )
}

const initial = "status=pending"
const select = "h-9 rounded-md border bg-background px-2 text-sm"
export function ServiceRequestList() {
  const [query, setQuery] = useState(initial)
  const [selected, selectRow] = useState<Row>()
  const list = useDashboardPagedList<Row>(
    "service-requests?" + query,
    10,
    admin
  )
  function apply(next: string) {
    setQuery(next)
    list.setPage(1)
    list.reload()
  }
  return (
    <div className="h-full min-h-[400px]">
      <DataGrid<Row>
        label="服务申请"
        list={list}
        rowKey={(r) => String(r.id)}
        emptyText={query === initial ? "暂无待处理申请" : "没有匹配的服务申请"}
        filters={
          <form
            className="flex min-w-0 flex-wrap items-center gap-2"
            onReset={() => apply(initial)}
            onSubmit={(e) => {
              e.preventDefault()
              const params = new URLSearchParams()
              new FormData(e.currentTarget).forEach((v, k) => {
                if (String(v).trim()) params.set(k, String(v).trim())
              })
              apply(params.toString())
            }}
          >
            <Input
              className="w-full sm:w-60"
              name="keyword"
              aria-label="搜索服务申请"
              placeholder="组织、联系人、电话或邮箱"
            />
            <select className={select} aria-label="申请类型" name="kind">
              <option value="">全部类型</option>
              <option value="trial">专业版试用</option>
              <option value="purchase">购买咨询</option>
            </select>
            <select
              className={select}
              aria-label="处理状态"
              name="status"
              defaultValue="pending"
            >
              <option value="">全部状态</option>
              {Object.entries(statuses).map(([v, label]) => (
                <option key={v} value={v}>
                  {label}
                </option>
              ))}
            </select>
            <div className="flex min-w-0 items-center gap-1">
              <Input
                type="date"
                name="start"
                aria-label="申请开始日期"
                className="w-36"
              />
              <span>至</span>
              <Input
                type="date"
                name="end"
                aria-label="申请结束日期"
                className="w-36"
              />
            </div>
            <Button type="submit">查询</Button>
            <Button type="reset" variant="outline">
              重置
            </Button>
            <Button
              type="button"
              size="icon"
              variant="outline"
              aria-label="刷新"
              onClick={list.reload}
            >
              <RefreshCw />
            </Button>
          </form>
        }
        columns={[
          {
            id: "organization",
            header: "所属组织",
            size: 190,
            accessorFn: (r) =>
              r.organizationName || "组织 #" + r.organizationId,
            cell: ({ row, getValue }) => (
              <button
                type="button"
                className="min-h-11 truncate text-left font-medium text-primary hover:underline focus-visible:underline"
                title="查看申请"
                onClick={() => selectRow(row.original)}
              >
                {String(getValue())}
              </button>
            ),
          },
          col<Row>("kind", "申请类型", kind, 126),
          {
            ...col<Row>("status", "处理状态", (r) => statuses[status(r)], 110),
            cell: ({ row }) => <Status row={row.original} />,
          },
          col<Row>("contact", "联系人", (r) => r.contact, 110),
          col<Row>("phone", "联系电话", (r) => r.phone, 148),
          col<Row>(
            "members",
            "意向人数",
            (r) => (r.members ? r.members + " 人" : "—"),
            100
          ),
          col<Row>("created", "申请时间", (r) => date(r.createdAt), 182),
          dataGridActionsColumn<Row>(
            (r) => ({
              label: r.organizationName,
              items: [
                {
                  label: r.resolvedAt ? "详情" : r.trial ? "审核" : "跟进",
                  onSelect: () => selectRow(r),
                },
              ],
            }),
            { inline: true }
          ),
        ]}
      />
      {selected && (
        <RequestSheet
          row={selected}
          close={() => selectRow(undefined)}
          done={() => {
            selectRow(undefined)
            list.reload()
          }}
        />
      )}
    </div>
  )
}

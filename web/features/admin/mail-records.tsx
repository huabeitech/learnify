"use client"

import {
  MailStatus,
  MailStatusLabels,
  MailType,
  MailTypeLabels,
} from "@/src/generated/enums"
import { useEffect, useRef, useState } from "react"
import { useAdmin } from "./admin-context"
import { RefreshCw } from "lucide-react"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { dialog } from "@/components/dialog/dialog"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { toast } from "@/components/ui/toast"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { admin, date } from "./api"
import { col } from "./grid"

type Row = {
  id: number
  organizationId: number
  organizationName: string
  recipient: string
  subject: string
  type: MailType
  status: MailStatus
  attempts: number
  createdAt: string
  sentAt: string | null
  canResend: boolean
}
type Detail = Row & {
  sender: string
  operator: string
  pending: boolean
  nextAttemptAt: string
  lastError: string
  preview: string
  history: {
    number: number
    success: boolean
    error: string
    startedAt: string
    finishedAt: string
    duration: number
  }[]
}

function Status({ status }: { status: Row["status"] }) {
  return (
    <span
      className={
        "inline-flex items-center gap-1.5 rounded-md bg-muted px-2 py-1 text-xs whitespace-nowrap " +
        (status === MailStatus.Sent
          ? "text-success"
          : status === MailStatus.Failed
            ? "text-destructive"
            : "text-muted-foreground")
      }
    >
      <span aria-hidden className="size-1.5 rounded-full bg-current" />
      {MailStatusLabels[status]}
    </span>
  )
}
function useDetail(id: number) {
  const r = useResource<Detail>(id ? "mail-records/" + id : "", admin)
  const { data, reload } = r
  useEffect(() => {
    if (
      !data ||
      ![MailStatus.Pending, MailStatus.Sending, MailStatus.Retrying].includes(
        data.status
      )
    )
      return
    const t = setInterval(
      reload,
      data.status === MailStatus.Retrying ? 15000 : 2500
    )
    return () => clearInterval(t)
  }, [data, reload])
  return r
}
async function resend(row: Row, done: (id: number) => void) {
  let recordId = 0
  const confirmed = await dialog.confirm({
    title: "重新发送激活邮件",
    content: `确认向 ${row.recipient} 重新发送激活邮件？之前的激活链接将立即失效。`,
    confirmText: "重新发送",
    loadingText: "正在提交…",
    type: "warning",
    onConfirm: async () => {
      const result = await admin<{ mailRecordId: number }>(
        "mail-records/" + row.id + "/resend",
        { method: "POST", body: "{}" }
      )
      recordId = result.mailRecordId
    },
  })
  if (confirmed) {
    done(recordId)
    toast.add({ type: "success", title: "已重新提交激活邮件" })
  }
}

function Resend({ row, done }: { row: Row; done: (id: number) => void }) {
  if (!row.canResend) return null
  return (
    <Button size="sm" variant="outline" onClick={() => void resend(row, done)}>
      重新发送
    </Button>
  )
}
export function MailReceipt({
  id,
  created,
  close,
}: {
  id: number
  created: boolean
  close: () => void
}) {
  const { openOrganization } = useAdmin()
  const [current, setCurrent] = useState(id)
  const { data: r, error, reload } = useDetail(current)
  return (
    <div className="grid gap-4 text-sm">
      <h3 className="font-semibold">
        {created ? "组织创建成功" : "激活邮件已提交"}
      </h3>
      {error ? (
        <ReadError error={error} retry={reload} />
      ) : r ? (
        <>
          <div className="flex flex-wrap items-center gap-3">
            <Status status={r.status} />
            <span className="wrap-anywhere">{r.recipient}</span>
          </div>
          <p className="text-muted-foreground">
            {r.status === MailStatus.Sent
              ? "请提醒管理员在 72 小时内通过邮件设置密码。"
              : r.status === MailStatus.Failed
                ? r.lastError
                : r.status === MailStatus.Retrying
                  ? r.lastError +
                    "，将在 " +
                    date(r.nextAttemptAt) +
                    " 自动重试。"
                  : r.status === MailStatus.Cancelled
                    ? "此邮件已取消。"
                    : "可在邮件记录中查看发送结果。"}
          </p>
          <div className="flex items-center gap-4">
            <button
              type="button"
              className="text-foreground underline underline-offset-4"
              onClick={() => {
                close()
                openOrganization(r.organizationId)
              }}
            >
              查看组织
            </button>
            <Resend row={r} done={setCurrent} />
          </div>
        </>
      ) : (
        "正在查询发送结果…"
      )}
    </div>
  )
}
function MailDrawer({
  id,
  close,
  returnFocus,
  done,
}: {
  id: number
  close: () => void
  returnFocus: () => void
  done: (id: number) => void
}) {
  const { data: r, error, reload } = useDetail(id)
  return (
    <Sheet
      open={id > 0}
      onOpenChange={(open) => {
        if (!open) close()
      }}
      onOpenChangeComplete={(open) => {
        if (!open) returnFocus()
      }}
    >
      <SheetContent
        className="data-[side=right]:w-full data-[side=right]:sm:max-w-xl"
        finalFocus={false}
      >
        <SheetHeader className="border-b">
          <SheetTitle>邮件详情 #{id}</SheetTitle>
        </SheetHeader>
        <div className="min-h-0 flex-1 overflow-y-auto px-5 pb-6">
          {error ? (
            <ReadError error={error} retry={reload} />
          ) : !r ? (
            "加载中…"
          ) : (
            <div className="grid min-w-0 gap-5">
              <div className="flex items-center justify-between gap-2">
                <Status status={r.status} />
                <Resend row={r} done={done} />
              </div>
              <dl className="grid grid-cols-[5rem_minmax(0,1fr)] gap-y-2">
                {Object.entries({
                  邮件主题: r.subject,
                  所属组织: r.organizationName,
                  发件人: r.sender,
                  收件邮箱: r.recipient,
                  ...(r.type === MailType.Activation
                    ? { 账号激活: r.pending ? "待激活" : "已开通" }
                    : {}),
                  操作人: r.operator,
                  创建时间: date(r.createdAt),
                  发送次数: r.attempts,
                  ...(r.status === MailStatus.Retrying
                    ? { 下次重试: date(r.nextAttemptAt) }
                    : {}),
                }).map(([k, v]) => (
                  <div className="contents" key={k}>
                    <dt className="text-muted-foreground">{k}</dt>
                    <dd className="wrap-anywhere">{v}</dd>
                  </div>
                ))}
              </dl>
              <section className="border-t pt-4">
                <h3 className="mb-3 font-medium">发送历史</h3>
                {!r.history.length && (
                  <p className="text-muted-foreground">暂无发送记录</p>
                )}
                {r.history.map((h) => (
                  <div
                    key={h.number}
                    className="mb-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm"
                  >
                    <span className="text-muted-foreground">
                      {date(h.startedAt)}
                    </span>
                    <span>
                      第 {h.number} 次 ·{" "}
                      {h.success ? "已发送" : h.error || "发送中"}
                    </span>
                    {h.finishedAt && (
                      <span className="text-muted-foreground">
                        {h.duration} ms
                      </span>
                    )}
                  </div>
                ))}
              </section>
              <details>
                <summary className="cursor-pointer font-medium">
                  邮件预览
                </summary>
                <iframe
                  title="邮件预览"
                  sandbox=""
                  srcDoc={r.preview}
                  className="rounded-lg mt-3 h-[780px] w-full border"
                  tabIndex={-1}
                />
              </details>
            </div>
          )}
        </div>
      </SheetContent>
    </Sheet>
  )
}
export function MailRecords() {
  const { openOrganization } = useAdmin()
  const [query, setQuery] = useState("")
  const [id, setId] = useState(0)
  const gridContainer = useRef<HTMLDivElement>(null)
  const sourceRow = useRef(0)
  const list = useDashboardPagedList<Row>(
    query ? "mail-records?" + query : "mail-records",
    10,
    admin
  )
  const { rows, reload } = list

  useEffect(() => {
    if (
      !rows.some(
        (row) =>
          row.status === MailStatus.Pending || row.status === MailStatus.Sending
      )
    )
      return
    const timer = setTimeout(reload, 3000)
    return () => clearTimeout(timer)
  }, [rows, reload])

  function applyFilters(next: string) {
    setQuery(next)
    list.setPage(1)
    if (next === query && list.page === 1) reload()
  }

  function openDetail(recordId: number) {
    sourceRow.current = recordId
    setId(recordId)
  }

  function restoreFocus() {
    const trigger = gridContainer.current?.querySelector<HTMLElement>(
      `[role="gridcell"][data-row-id="${sourceRow.current}"][data-column-id="actions"] [data-slot="data-grid-row-actions-trigger"]`
    )
    trigger?.focus({ preventScroll: true })
  }

  function handleResent(recordId: number) {
    setId(recordId)
    reload()
  }

  const columns: DataGridColumn<Row>[] = [
    {
      id: "status",
      header: "发送状态",
      size: 112,
      accessorFn: (row) => MailStatusLabels[row.status],
      cell: ({ row }) => <Status status={row.original.status} />,
    },
    col("recipient", "收件邮箱", (row) => row.recipient, 168),
    col("time", "创建时间", (row) => date(row.createdAt), 156),
    col("type", "邮件类型", (row) => MailTypeLabels[row.type], 104),
    {
      id: "organization",
      header: "所属组织",
      size: 114,
      accessorFn: (row) => row.organizationName,
      cell: ({ row: { original } }) => (
        <button
          type="button"
          className="truncate text-foreground hover:underline"
          title={original.organizationName}
          onClick={() => openOrganization(original.organizationId)}
        >
          {original.organizationName}
        </button>
      ),
    },
    col("subject", "邮件主题", (row) => row.subject, 122),
    col("attempts", "次数", (row) => row.attempts, 64),
    col("sent", "发送成功时间", (row) => date(row.sentAt ?? undefined), 156),
    dataGridActionsColumn<Row>(
      (row) => ({
        label: row.recipient,
        primary: { label: "详情", onSelect: () => openDetail(row.id) },
        items: [
          row.canResend && {
            label: "重新发送",
            onSelect: () =>
              void resend(row, (recordId) => {
                sourceRow.current = row.id
                handleResent(recordId)
              }),
          },
        ],
      }),
      { inline: true }
    ),
  ]

  return (
    <div ref={gridContainer} className="h-full min-h-[400px]">
      <DataGrid
        label="邮件记录"
        list={list}
        rowKey={(row) => String(row.id)}
        columns={columns}
        emptyText={query ? "没有匹配的邮件记录" : "暂无邮件记录"}
        filters={
          <form
            className="flex min-w-0 flex-wrap items-center gap-2"
            onReset={() => applyFilters("")}
            onSubmit={(event) => {
              event.preventDefault()
              const fields = new URLSearchParams()
              for (const [key, value] of new FormData(event.currentTarget)) {
                const text = String(value).trim()
                if (text) fields.set(key, text)
              }
              applyFilters(fields.toString())
            }}
          >
            <Input
              className="w-full sm:w-52"
              aria-label="搜索邮件"
              name="keyword"
              type="search"
              placeholder="收件邮箱、组织名称、主题"
            />
            <select
              name="type"
              aria-label="邮件类型"
              className="h-8 rounded-sm border border-input bg-background px-2"
            >
              <option value="">全部类型</option>
              {Object.entries(MailTypeLabels).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
            <select
              name="status"
              aria-label="发送状态"
              className="h-8 rounded-sm border border-input bg-background px-2"
            >
              <option value="">全部状态</option>
              {Object.entries(MailStatusLabels).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
            <div className="flex max-w-full flex-wrap items-center gap-2">
              <label className="flex items-center gap-1">
                开始日期
                <Input type="date" name="start" className="w-32" />
              </label>
              <label className="flex items-center gap-1">
                结束日期
                <Input type="date" name="end" className="w-32" />
              </label>
            </div>
            <Button type="submit">查询</Button>
            <Button type="reset" variant="outline">
              重置
            </Button>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label="刷新"
              onClick={reload}
            >
              <RefreshCw />
            </Button>
          </form>
        }
      />
      <MailDrawer
        id={id}
        close={() => setId(0)}
        returnFocus={restoreFocus}
        done={handleResent}
      />
    </div>
  )
}

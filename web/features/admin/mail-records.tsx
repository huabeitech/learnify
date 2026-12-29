"use client"

import {
  MailStatus,
  MailStatusLabels,
  MailType,
  MailTypeLabels,
} from "@/src/generated/enums"
import { useEffect, useState } from "react"
import Link from "next/link"
import { RefreshCw } from "lucide-react"
import { DashboardListPage } from "@/components/dashboard/list/dashboard-list-page"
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

type Row = {
  id: number
  organizationId: number
  organizationName: string
  recipient: string
  subject: string
  status: MailStatus
  attempts: number
  createdAt: string
  updatedAt: string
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
        "inline-flex items-center gap-1.5 rounded-md bg-muted px-2 py-1 text-xs " +
        (status === MailStatus.Sent
          ? "text-success"
          : status === MailStatus.Failed
            ? "text-destructive"
            : "text-muted-foreground")
      }
    >
      <span className="size-1.5 rounded-full bg-current" />
      {MailStatusLabels[status]}
    </span>
  )
}
function useDetail(id: number) {
  const r = useResource<Detail>("mail-records/" + id, admin)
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
function Resend({ row, done }: { row: Row; done: (id: number) => void }) {
  const [busy, setBusy] = useState(false)
  if (!row.canResend) return null
  return (
    <Button
      size="sm"
      variant="outline"
      disabled={busy}
      onClick={async () => {
        if (
          !window.confirm(
            "确认向 " +
              row.recipient +
              " 重新发送激活邮件？之前的激活链接将立即失效。"
          )
        )
          return
        setBusy(true)
        try {
          const r = await admin<{ mailRecordId: number }>(
            "mail-records/" + row.id + "/resend",
            { method: "POST", body: "{}" }
          )
          done(r.mailRecordId)
          toast.add({ type: "success", title: "已重新提交激活邮件" })
        } catch (e) {
          toast.add({
            type: "error",
            title: e instanceof Error ? e.message : "重发失败",
          })
        } finally {
          setBusy(false)
        }
      }}
    >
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
            <Link
              className="text-foreground underline underline-offset-4"
              onClick={close}
              href={"/admin/organizations/" + r.organizationId}
            >
              查看组织
            </Link>
            <Resend row={r} done={setCurrent} />
          </div>
        </>
      ) : (
        "正在查询发送结果…"
      )}
    </div>
  )
}
function MailDrawer({ id, done }: { id: number; done: (id: number) => void }) {
  const { data: r, error, reload } = useDetail(id)
  return (
    <Sheet
      open
      onOpenChange={(v) => {
        if (!v) done(0)
      }}
    >
      <SheetContent className="data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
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
                  账号激活: r.pending ? "待激活" : "已开通",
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
  const [query, setQuery] = useState(""),
    [id, setId] = useState(0),
    [subject, showSubject] = useState(false)
  const list = useDashboardPagedList<Row>("mail-records?" + query, 10, admin)
  const { rows, reload } = list
  useEffect(() => {
    if (
      !rows.some(
        (r) =>
          r.status === MailStatus.Pending || r.status === MailStatus.Sending
      )
    )
      return
    const timer = setTimeout(reload, 3000)
    return () => clearTimeout(timer)
  }, [rows, reload])
  const select = "h-9 rounded-md border bg-background px-2 text-sm"
  function done(id: number) {
    setId(id)
    list.reload()
  }
  return (
    <>
      <DashboardListPage
        list={list}
        rowKey={(r) => r.id}
        emptyText="暂无邮件记录"
        filters={
          <form
            className="flex min-w-0 flex-wrap items-center gap-2"
            onReset={() => {
              setQuery("")
              list.setPage(1)
            }}
            onSubmit={(e) => {
              e.preventDefault()
              setQuery(
                new URLSearchParams(
                  Array.from(new FormData(e.currentTarget), ([k, v]) => [
                    k,
                    String(v),
                  ])
                ).toString()
              )
              list.setPage(1)
              list.reload()
            }}
          >
            <Input
              className="w-full sm:w-60"
              aria-label="搜索邮件"
              name="keyword"
              placeholder="收件邮箱、组织名称、主题"
            />
            <select name="type" aria-label="邮件类型" className={select}>
              <option value="">全部类型</option>
              <option value={MailType.Activation}>
                {MailTypeLabels[MailType.Activation]}
              </option>
            </select>
            <select name="status" aria-label="发送状态" className={select}>
              <option value="">全部状态</option>
              {Object.entries(MailStatusLabels).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            <div className="flex flex-wrap items-center gap-1">
              <Input
                type="date"
                name="start"
                aria-label="开始日期"
                className="w-36"
              />
              <span>至</span>
              <Input
                type="date"
                name="end"
                aria-label="结束日期"
                className="w-36"
              />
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
              onClick={list.reload}
            >
              <RefreshCw />
            </Button>
            <label className="flex items-center gap-1">
              <input
                type="checkbox"
                checked={subject}
                onChange={(e) => showSubject(e.target.checked)}
              />
              显示主题
            </label>
          </form>
        }
        columns={[
          { key: "time", label: "创建时间", render: (r) => date(r.createdAt) },
          { key: "type", label: "邮件类型", render: () => "账号激活" },
          {
            key: "org",
            label: "所属组织",
            render: (r) => (
              <Link
                className="text-foreground hover:underline"
                href={"/admin/organizations/" + r.organizationId}
              >
                {r.organizationName}
              </Link>
            ),
          },
          { key: "recipient", label: "收件邮箱", render: (r) => r.recipient },
          ...(subject
            ? [
                {
                  key: "subject",
                  label: "邮件主题",
                  render: (r: Row) => r.subject,
                },
              ]
            : []),
          {
            key: "status",
            label: "发送状态",
            render: (r) => <Status status={r.status} />,
          },
          { key: "attempts", label: "次数", render: (r) => r.attempts },
          {
            key: "last",
            label: "最近发送时间",
            render: (r) => (r.attempts ? date(r.updatedAt) : "—"),
          },
          {
            key: "actions",
            label: "操作",
            render: (r) => (
              <div className="flex gap-1">
                <Button variant="ghost" size="sm" onClick={() => setId(r.id)}>
                  详情
                </Button>
                <Resend row={r} done={done} />
              </div>
            ),
          },
        ]}
      />
      {id > 0 && <MailDrawer key={id} id={id} done={done} />}
    </>
  )
}

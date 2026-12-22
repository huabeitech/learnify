import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { OptionCombobox } from "@/components/option-combobox"
import { useState } from "react"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { admin, date, type Person, type Log, type Org } from "./api"
import type { Actions } from "./platform"

function State({ enabled }: { enabled: boolean }) {
  return (
    <span
      className={
        enabled
          ? "text-emerald-700 dark:text-emerald-400"
          : "text-muted-foreground"
      }
    >
      {enabled ? "已启用" : "已停用"}
    </span>
  )
}
function col<T extends object>(
  id: string,
  header: string,
  read: (item: T) => string | number,
  size = 156
): DataGridColumn<T> {
  return {
    id,
    header,
    accessorFn: read,
    size,
    cell: ({ row }) => (
      <span className="truncate" title={String(read(row.original))}>
        {read(row.original)}
      </span>
    ),
  }
}
export function Directory({
  organizations,
  orgId,
  open,
  edit,
  revision,
}: Actions & { organizations?: boolean; orgId?: string }) {
  const [search, setSearch] = useState(""),
    [filter, setFilter] = useState("")
  const title = organizations ? "单位管理" : "用户管理"
  const list = useDashboardPagedList<Org | Person>(
    (organizations ? "organizations?" : "users?userType=user&") +
      (orgId ? "organizationId=" + orgId + "&" : "") +
      filter,
    10,
    admin
  )
  const [seen, setSeen] = useState(revision)
  if (seen !== revision) {
    setSeen(revision)
    list.reload()
  }
  const [selectedOrg, selectOrg] = useState("")
  const orgs = useResource<{ items: Org[] }>(
    !orgId && !organizations ? "organization-options?v=" + revision : "",
    admin
  )
  const orgColumns: DataGridColumn<Org>[] = [
    col("name", "单位名称", (o) => o.name, 184),
    col("code", "单位编码", (o) => o.code),
    col("admins", "管理员", (o) => o.admins?.join("、") || "—"),
    col("users", "用户", (o) => o.users, 82),
    col("courses", "课程", (o) => o.courses, 82),
    col("exams", "考试", (o) => o.exams, 82),
    {
      id: "state",
      header: "状态",
      size: 92,
      cell: ({ row }) => <State enabled={row.original.enabled} />,
    },
    col("created", "开通时间", (o) => date(o.createdAt), 188),
    dataGridActionsColumn<Org>(
      (org) => ({
        label: org.name,
        primary: {
          label: "详情",
          onSelect: () => open("/admin/organizations/" + org.id),
        },
        items: [
          { label: "编辑", onSelect: () => edit({ kind: "rename", org }) },
          {
            label: org.enabled ? "停用" : "启用",
            destructive: org.enabled,
            onSelect: () => edit({ kind: "orgStatus", org }),
          },
        ],
      }),
      { inline: true }
    ),
  ]
  const users: DataGridColumn<Person>[] = [
    col("name", "姓名", (u) => u.displayName),
    col("username", "用户名", (u) => u.username),
    col("org", "所属单位", (u) => u.organizationName),
    col(
      "phone",
      "手机号",
      (u) => u.phone?.replace(/^(\d{3})\d{4}/, "$1****") || "—"
    ),
    {
      id: "state",
      header: "状态",
      size: 92,
      cell: ({ row }) => <State enabled={row.original.status === 1} />,
    },
    col("last", "最近登录", (u) => date(u.lastLoginAt), 188),
    dataGridActionsColumn<Person>(
      (user) => ({
        label: user.username,
        primary: {
          label: "详情",
          onSelect: () => edit({ kind: "member", user }),
        },
        items: [
          { label: "重置密码", onSelect: () => edit({ kind: "reset", user }) },
          {
            label: user.status === 1 ? "停用" : "启用",
            destructive: user.status === 1,
            onSelect: () => edit({ kind: "userStatus", user }),
          },
        ],
      }),
      { inline: true }
    ),
  ]
  const reset = () => {
    selectOrg("")
    setFilter("")
    setSearch("")
    list.setPage(1)
    list.reload()
  }
  return (
    <div className="rounded-lg flex h-full min-h-[400px] flex-col gap-3 border bg-background p-3 md:p-4">
      {!orgId && (
        <div className="flex items-center justify-between">
          <h1 className="text-lg font-semibold">{title}</h1>
          {organizations && (
            <Button onClick={() => edit({ kind: "create" })}>开通单位</Button>
          )}
        </div>
      )}
      <DataGrid<Org | Person>
        label={title}
        columns={
          (organizations ? orgColumns : users) as DataGridColumn<Org | Person>[]
        }
        rowKey={(x) => String(x.id)}
        list={list}
        emptyText={filter ? "没有匹配的记录" : "暂无记录"}
        filters={
          <form
            className="flex flex-wrap gap-2"
            onReset={reset}
            onSubmit={(e) => {
              e.preventDefault()
              const fields = new URLSearchParams()
              new FormData(e.currentTarget).forEach((v, k) => {
                if (String(v).trim()) fields.set(k, String(v).trim())
              })
              setFilter(fields.toString())
              list.setPage(1)
              list.reload()
            }}
          >
            <Input
              className="w-52"
              name="keyword"
              type="search"
              placeholder={
                organizations ? "单位名称、编码" : "用户名、姓名、邮箱、手机号"
              }
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            {!orgId && !organizations && (
              <div className="w-40">
                <input
                  type="hidden"
                  name="organizationId"
                  value={selectedOrg}
                />
                <OptionCombobox
                  placeholder="全部单位"
                  searchPlaceholder="搜索单位名称或编码"
                  options={[
                    { label: "全部单位", value: "" },
                    ...(orgs.data?.items ?? []).map((o) => ({
                      label: o.name + " · " + o.code,
                      value: String(o.id),
                    })),
                  ]}
                  value={selectedOrg}
                  onChange={selectOrg}
                />
                {orgs.error && (
                  <button type="button" onClick={orgs.reload}>
                    重新加载单位
                  </button>
                )}
              </div>
            )}
            <select
              name="status"
              aria-label="状态"
              className="h-9 rounded-md border bg-background px-2"
            >
              <option value="">全部状态</option>
              <option value={organizations ? "enabled" : 1}>已启用</option>
              <option value={organizations ? "disabled" : 2}>已停用</option>
            </select>
            <Button type="submit">查询</Button>
            <Button type="reset" variant="outline">
              重置
            </Button>
          </form>
        }
      />
    </div>
  )
}
export function Unit({ id, ...props }: Actions & { id: string }) {
  const {
    data: o,
    error,
    reload,
  } = useResource<Org>("organizations/" + id + "?v=" + props.revision, admin)
  const [logs, setLogs] = useState(false)
  if (!o) return error ? <ReadError error={error} retry={reload} /> : "加载中…"
  return (
    <div className="flex h-full flex-col gap-3">
      <div className="rounded-lg grid gap-3 border bg-background p-4">
        <div className="flex flex-wrap items-center gap-3">
          <h1 className="mr-auto text-lg font-semibold break-all">{o.name}</h1>
          <State enabled={o.enabled} />
          <Button
            variant="outline"
            onClick={() => props.edit({ kind: "rename", org: o })}
          >
            编辑
          </Button>
          <Button
            variant="outline"
            onClick={() => props.edit({ kind: "orgStatus", org: o })}
          >
            {o.enabled ? "停用单位" : "启用单位"}
          </Button>
        </div>
        <p className="break-all text-muted-foreground">
          编码 {o.code} · 开通于 {date(o.createdAt)} · 管理员{" "}
          {o.admins?.join("、") || "—"}
        </p>
        <p>
          用户 {o.users}　课程 {o.courses}　正式考试 {o.exams}
        </p>
      </div>
      <div className="flex gap-2">
        {["单位用户", "操作记录"].map((v, i) => (
          <Button
            key={v}
            variant={logs === !!i ? "default" : "outline"}
            onClick={() => setLogs(!!i)}
          >
            {v}
          </Button>
        ))}
      </div>
      <div className="min-h-0 flex-1">
        {logs ? (
          <Audit orgId={id} revision={props.revision} />
        ) : (
          <Directory orgId={id} {...props} />
        )}
      </div>
    </div>
  )
}
const actions: Record<string, string> = {
  "organization:create": "开通单位",
  "organization:update": "修改单位",
  "organization:enable": "启用单位",
  "organization:disable": "停用单位",
  "user:reset-password": "重置密码",
  "user:enable": "启用用户",
  "user:disable": "停用用户",
  "profile:update": "修改资料",
  "password:change": "修改密码",
  login: "登录平台",
  logout: "退出平台",
}
export function Audit({
  revision,
  orgId,
  recent,
}: {
  revision: number
  orgId?: string
  recent?: boolean
}) {
  const [keyword, setKeyword] = useState("")
  const list = useDashboardPagedList<Log>(
    "logs?organizationId=" +
      (orgId || "") +
      "&keyword=" +
      encodeURIComponent(keyword) +
      "&v=" +
      revision,
    10,
    admin
  )
  const columns: DataGridColumn<Log>[] = [
    col("time", "操作时间", (x) => date(x.createdAt), 188),
    col("operator", "操作人", (x) => x.operatorName),
    col("action", "操作内容", (x) => actions[x.action] || x.action),
    col("result", "结果", (x) => (x.success ? "成功" : "失败"), 90),
    col("org", "单位 ID", (x) => x.organizationId || "—", 100),
    col("target", "对象 ID", (x) => x.target),
    col("ip", "来源 IP", (x) => x.clientIp),
  ]
  return (
    <div className="rounded-lg flex h-full min-h-[360px] flex-col gap-3 border bg-background p-4">
      <h2 className="text-base font-semibold">
        {recent ? "最近操作" : "操作日志"}
      </h2>
      <DataGrid
        label="平台日志"
        columns={columns}
        rowKey={(x) => String(x.id)}
        list={list}
        emptyText="暂无操作记录"
        filters={
          !recent && (
            <form
              className="flex gap-2"
              onSubmit={(e) => {
                e.preventDefault()
                setKeyword(
                  String(new FormData(e.currentTarget).get("name")).trim()
                )
                list.reload()
              }}
            >
              <Input name="name" placeholder="搜索操作人" />
              <Button type="submit">查询</Button>
            </form>
          )
        }
      />
    </div>
  )
}

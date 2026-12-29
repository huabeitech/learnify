import { userStatusLabels } from "@/lib/user-status"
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
import { col, EnabledSwitch } from "./grid"

import {
  updateStatus,
  admin,
  date,
  type Person,
  type Log,
  type Org,
} from "./api"
import type { Actions } from "./platform"

function StatusSwitch({
  target,
  disabled,
  reload,
}: {
  target: Org | Person
  disabled: boolean
  reload: () => void
}) {
  if ("status" in target && target.status === 3)
    return <span>{userStatusLabels[target.status]}</span>
  const checked = "enabled" in target ? target.enabled : target.status === 1
  const label =
    "enabled" in target
      ? target.name + "的组织状态"
      : target.username + "的账号状态"
  return (
    <EnabledSwitch
      checked={checked}
      disabled={disabled}
      label={label}
      reload={reload}
      update={(enabled) => updateStatus(target, enabled)}
    />
  )
}

function State({ enabled }: { enabled: boolean }) {
  return (
    <span className={enabled ? "text-success" : "text-muted-foreground"}>
      <span
        aria-hidden
        className="mr-1.5 inline-block size-1.5 rounded-full bg-current align-middle"
      />
      {enabled ? "已启用" : "已停用"}
    </span>
  )
}
export function Directory({
  organizations,
  currentAdminId,
  orgId,
  open,
  edit,
  refresh,
  revision,
}: Actions & {
  organizations?: boolean
  currentAdminId?: string
  orgId?: string
}) {
  const [search, setSearch] = useState(""),
    [filter, setFilter] = useState("")
  const administrators = !!currentAdminId
  const title = administrators
    ? "平台管理员"
    : organizations
      ? "组织管理"
      : "用户管理"
  const list = useDashboardPagedList<Org | Person>(
    (organizations
      ? "organizations?"
      : administrators
        ? "users?userType=admin&"
        : "users?userType=user&") +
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
    !orgId && !organizations && !administrators
      ? "organization-options?v=" + revision
      : "",
    admin
  )
  const orgColumns: DataGridColumn<Org>[] = [
    col("name", "组织名称", (o) => o.name, 184),
    col("code", "组织编码", (o) => o.code),
    col("admins", "管理员", (o) => o.admins?.join("、") || "—"),
    col("planName", "套餐", (o) => o.planName || "—"),
    col("serviceStatus", "服务状态", (o) => o.serviceStatus || "—"),
    col("serviceEnd", "服务到期", (o) => o.serviceEnd || "永久有效", 126),
    col(
      "users",
      "启用学员",
      (o) => (o.memberLimit > 0 ? o.users + " / " + o.memberLimit : o.users),
      102
    ),
    col("courses", "课程", (o) => o.courses, 82),
    col("exams", "考试", (o) => o.exams, 82),
    {
      id: "state",
      header: "状态",
      size: 92,
      accessorFn: (org) => (org.enabled ? "启用" : "停用"),
      cell: ({ row }) => (
        <StatusSwitch
          target={row.original}
          disabled={list.loading}
          reload={refresh}
        />
      ),
    },
    col("created", "创建时间", (o) => date(o.createdAt), 188),
    dataGridActionsColumn<Org>(
      (org) => ({
        label: org.name,
        primary: {
          label: "详情",
          onSelect: () => open("/admin/organizations/" + org.id),
        },
        items: [
          { label: "编辑", onSelect: () => edit({ kind: "rename", org }) },
        ],
      }),
      { inline: true }
    ),
  ]
  const users: DataGridColumn<Person>[] = [
    col("name", "姓名", (u) => u.displayName, administrators ? 112 : undefined),
    col(
      "username",
      "用户名",
      (u) => u.username,
      administrators ? 120 : undefined
    ),
    administrators
      ? col<Person>("email", "登录邮箱", (u) => u.email || "—", 200)
      : col<Person>("org", "所属组织", (u) => u.organizationName),
    col(
      "phone",
      "手机号",
      (u) => u.phone?.replace(/^(\d{3})\d{4}/, "$1****") || "—",
      administrators ? 124 : undefined
    ),
    {
      id: "state",
      header: "状态",
      size: 92,
      accessorFn: (u) => userStatusLabels[u.status],
      cell: ({ row }) => (
        <StatusSwitch
          target={row.original}
          disabled={row.original.id === currentAdminId || list.loading}
          reload={list.reload}
        />
      ),
    },
    col("last", "最近登录", (u) => date(u.lastLoginAt), 188),
    dataGridActionsColumn<Person>(
      (user) => ({
        label: user.username,
        primary: {
          label: user.status === 3 ? "重发邮件" : "编辑",
          onSelect: () =>
            edit({
              kind:
                user.status === 3
                  ? "resend"
                  : administrators
                    ? "adminEdit"
                    : "memberEdit",
              user,
            }),
        },
        items: [
          user.status === 3 && {
            label: "修改激活邮箱",
            onSelect: () => edit({ kind: "activationEmail", user }),
          },
          user.status === 3 && {
            label: "设置初始密码",
            onSelect: () => edit({ kind: "activationPassword", user }),
          },
          !administrators && {
            label: "详情",
            onSelect: () => edit({ kind: "member", user }),
          },
          user.status !== 3 &&
            user.id !== currentAdminId && {
              label: "重置密码",
              onSelect: () =>
                edit({ kind: administrators ? "adminReset" : "reset", user }),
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
    <div className="h-full min-h-[400px]">
      <DataGrid<Org | Person>
        actions={
          administrators ? (
            <Button onClick={() => edit({ kind: "adminCreate" })}>
              新增管理员
            </Button>
          ) : (
            organizations && (
              <Button onClick={() => edit({ kind: "create" })}>创建组织</Button>
            )
          )
        }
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
              className="w-full sm:w-52"
              name="keyword"
              type="search"
              placeholder={
                organizations ? "组织名称、编码" : "用户名、姓名、邮箱、手机号"
              }
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
            {!orgId && !organizations && !administrators && (
              <div className="w-full sm:w-40">
                <input
                  type="hidden"
                  name="organizationId"
                  value={selectedOrg}
                />
                <OptionCombobox
                  placeholder="全部组织"
                  searchPlaceholder="搜索组织名称或编码"
                  options={[
                    { label: "全部组织", value: "" },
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
                    重新加载组织
                  </button>
                )}
              </div>
            )}
            <select
              name="status"
              aria-label="状态"
              className="h-8 rounded-sm border border-input bg-background px-2"
            >
              <option value="">全部状态</option>
              <option value={organizations ? "enabled" : 1}>已启用</option>
              <option value={organizations ? "disabled" : 2}>已停用</option>
              {!organizations && !administrators && (
                <option value={3}>{userStatusLabels[3]}</option>
              )}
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
import { Billing } from "./billing"
export function Unit({ id, ...props }: Actions & { id: string }) {
  const {
    data: o,
    error,
    reload,
  } = useResource<Org>("organizations/" + id + "?v=" + props.revision, admin)
  const [logs, setLogs] = useState(0)
  if (!o) return error ? <ReadError error={error} retry={reload} /> : "加载中…"
  return (
    <div className="flex h-full min-w-0 flex-col gap-3 md:gap-4">
      <div className="workspace-panel workspace-form shrink-0">
        <div className="flex flex-wrap items-center gap-2">
          <div className="mr-auto flex min-w-0 flex-wrap items-center gap-2">
            <h1 className="text-base font-semibold wrap-anywhere">{o.name}</h1>
            <State enabled={o.enabled} />
          </div>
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
            {o.enabled ? "停用组织" : "启用组织"}
          </Button>
        </div>
        <div className="mt-3 flex flex-wrap items-center justify-between gap-4">
          <div className="flex min-w-0 flex-wrap gap-x-5 gap-y-2 wrap-anywhere">
            <span>
              <span className="text-muted-foreground">编码 </span>
              {o.code}
            </span>
            <span>
              <span className="text-muted-foreground">创建于 </span>
              {date(o.createdAt)}
            </span>
            <span>
              <span className="text-muted-foreground">管理员 </span>
              {o.admins?.join("、") || "—"}
            </span>
          </div>
          <dl className="workspace-stats grid grid-cols-3 max-sm:w-full">
            <div>
              <dt>用户</dt>
              <dd>{o.users}</dd>
            </div>
            <div>
              <dt>课程</dt>
              <dd>{o.courses}</dd>
            </div>
            <div>
              <dt>正式考试</dt>
              <dd>{o.exams}</dd>
            </div>
          </dl>
        </div>
        <div className="workspace-section-tabs mt-3 flex">
          {["组织用户", "操作记录", "服务与权益"].map((v, i) => (
            <Button
              key={v}
              variant="ghost"
              aria-pressed={logs === i}
              onClick={() => setLogs(i)}
            >
              {v}
            </Button>
          ))}
        </div>
      </div>
      <div className="min-h-[400px] flex-1">
        {logs === 2 ? (
          <Billing id={id} />
        ) : logs ? (
          <Audit orgId={id} revision={props.revision} />
        ) : (
          <Directory orgId={id} {...props} />
        )}
      </div>
    </div>
  )
}
const actions: Record<string, string> = {
  "organization:create": "创建组织",
  "organization:update": "修改组织",
  "organization:enable": "启用组织",
  "organization:disable": "停用组织",
  "user:update": "编辑用户",
  "activation:resend": "重发激活邮件",
  "activation:email": "修改激活邮箱",
  "activation:password": "改用初始密码",
  "user:reset-password": "重置密码",
  "user:enable": "启用用户",
  "user:disable": "停用用户",
  "admin:create": "新增平台管理员",
  "admin:update": "编辑平台管理员",
  "admin:reset-password": "重置平台管理员密码",
  "admin:disable": "停用平台管理员",
  "admin:enable": "启用平台管理员",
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
    col("org", "组织 ID", (x) => x.organizationId || "—", 100),
    col("target", "对象 ID", (x) => x.target),
    col("ip", "来源 IP", (x) => x.clientIp),
  ]
  return (
    <div className="h-full min-h-[360px]">
      <DataGrid
        label="平台日志"
        columns={columns}
        rowKey={(x) => String(x.id)}
        list={list}
        emptyText={keyword ? "没有匹配的记录" : "暂无操作记录"}
        filters={
          recent ? (
            <h2 className="text-base font-semibold">最近操作</h2>
          ) : (
            <form
              className="flex min-w-0 gap-2"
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

"use client"
import { useState } from "react"
import { useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { col, EnabledSwitch } from "./grid"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { admin, write, date } from "./api"
import { toast } from "@/components/ui/toast"

const names: Record<string, string> = {
  ai_question_generation: "AI 智能出题",
  ai_paper_import: "AI 试卷导入",
  ai_courseware: "AI 智能课件",
  ai_grading: "AI 智能阅卷",
  scorm: "SCORM 课件",
}
const schema = z.object({
  name: z.string().trim().min(1),
  code: z.string(),
  members: z
    .number()
    .int()
    .min(-1)
    .refine((x) => x !== 0),
  storageMB: z.number().int().min(-1),
  features: z.array(z.string()),
  mode: z.string(),
  tokens: z.number().int().nonnegative(),
  enabled: z.boolean(),
  start: z.string(),
  end: z.string(),
  trial: z.boolean(),
  planId: z.number(),
  reason: z.string(),
  gift: z.number().int().nonnegative(),
  until: z.string(),
})
type Values = z.infer<typeof schema>
type Plan = Values & { id: number; version: number }
type Row = {
  id: number
  name: string
  feature: string
  input: number
  output: number
  calls: number
  pending: number
  created_at: string
  task_id: number
  settled: boolean
  model: string
  actor: string
}
type Summary = {
  next?: string
  service: Values
  version: number
  members: number
  bytes: number
  available: number
  used: number
  held: number
  active: boolean
  usage: Row[]
  logs: { actor: string; detail: string; created_at: string }[]
}
const initial: Values = {
  name: "",
  code: "",
  features: [],
  mode: "monthly",
  tokens: 5000000,
  members: 100,
  storageMB: 20480,
  enabled: true,
  start: "",
  end: "",
  trial: false,
  planId: 0,
  reason: "",
  gift: 0,
  until: "",
}
const select = "h-9 w-full rounded-md border bg-background px-2"
const grid = "grid gap-4 sm:grid-cols-2 xl:grid-cols-3"
const fmt = (v: number) =>
  v === -1 ? "不限" : Number(v).toLocaleString("zh-CN")
function Failure({ error, reload }: { error?: string; reload: () => void }) {
  return error ? (
    <p>
      {error}{" "}
      <Button variant="outline" onClick={reload}>
        重试
      </Button>
    </p>
  ) : (
    <p>加载中…</p>
  )
}
export function PlanPicker() {
  const r = useResource<Plan[]>("plans", admin)
  return (
    <label className="grid gap-1.5">
      服务套餐
      <select name="planId" className={select}>
        <option value="0">自定义（永久有效，不限额度）</option>
        {r.data
          ?.filter((p) => p.enabled)
          .map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} · {fmt(p.members)} 人 ·{" "}
              {p.code === "trial" ? "14 天" : "永久有效"}
            </option>
          ))}
      </select>
      {r.error}
    </label>
  )
}
function Editor({
  plan,
  plans,
  org,
  summary,
  done,
  cancel,
}: {
  plan?: Plan
  plans: Plan[]
  org?: string
  summary?: Summary
  done: () => void
  cancel: () => void
}) {
  const {
    register,
    handleSubmit,
    control,
    setValue,
    formState: { isSubmitting },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { ...initial, ...plan, ...summary?.service },
  })
  const [mode, giftAmount] = useWatch({ control, name: ["mode", "gift"] })
  const [error, fail] = useState("")
  const [key] = useState(() => crypto.randomUUID())
  const num = { valueAsNumber: true }
  async function save(v: Values) {
    fail("")
    const { gift, reason, until, ...service } = v
    if (
      org &&
      !window.confirm(
        gift
          ? "仅追加 Token，其他修改不会保存。确认追加？"
          : "确认保存权益？超出新上限时无法新增成员或文件，原有数据保留。\n" +
              "套餐　" +
              summary?.service.name +
              " → " +
              v.name +
              "\n成员　" +
              fmt(summary!.service.members) +
              " → " +
              fmt(v.members) +
              "\n空间 MB　" +
              fmt(summary!.service.storageMB) +
              " → " +
              fmt(v.storageMB) +
              "\nToken　" +
              fmt(summary!.service.tokens) +
              " → " +
              fmt(v.tokens) +
              "\n增值功能　" +
              (v.features.map((k) => names[k]).join("、") || "无") +
              ""
      )
    )
      return
    try {
      const {
        name,
        code,
        members,
        storageMB,
        features,
        enabled,
        tokens,
        mode,
      } = v
      await write(
        org ? "organizations/" + org + "/billing" : "plans",
        "POST",
        org
          ? {
              service,
              version: summary?.version,
              gift,
              reason,
              until,
              request: key,
            }
          : {
              name,
              code,
              members,
              storageMB,
              features,
              enabled,
              tokens,
              mode,
              id: plan?.id,
              version: plan?.version,
            }
      )
      toast.add({ type: "success", title: "已保存" })
      done()
    } catch (e) {
      fail((e as Error).message)
    }
  }
  return (
    <form
      className="grid gap-5 py-4"
      onSubmit={handleSubmit(save, () =>
        fail("请核对名称与额度，成员上限不能为 0")
      )}
    >
      {org ? (
        <div className={grid}>
          <label>
            更换套餐
            <select
              className={select}
              {...register("planId", {
                valueAsNumber: true,
                onChange: (e) => {
                  const p = plans.find((i) => i.id === Number(e.target.value))
                  if (p) {
                    for (const k of [
                      "name",
                      "code",
                      "features",
                      "members",
                      "storageMB",
                      "mode",
                      "tokens",
                    ] as const)
                      setValue(k, p[k])
                  } else {
                    setValue("name", "自定义")
                    setValue("code", "")
                  }
                },
              })}
            >
              <option value="0">自定义</option>
              {plans
                .filter((p) => p.enabled || p.id === summary?.service.planId)
                .map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name}
                  </option>
                ))}
            </select>
          </label>
          <label>
            服务开始
            <Input type="date" required {...register("start")} />
          </label>
          <label>
            服务结束（留空永久）
            <Input type="date" {...register("end")} />
          </label>
          <label>
            <input type="checkbox" {...register("trial")} />{" "}
            试用服务（取消勾选转正式）
          </label>
        </div>
      ) : (
        <div className={grid}>
          <label>
            套餐名称
            <Input required {...register("name")} />
          </label>
          <label>
            套餐编码
            <Input required readOnly={!!plan?.id} {...register("code")} />
          </label>
          <label className="self-end">
            <input type="checkbox" {...register("enabled")} /> 启用套餐
          </label>
        </div>
      )}
      <div className={grid}>
        <label>
          成员上限（-1 不限）
          <Input type="number" {...register("members", num)} />
        </label>
        <label>
          存储空间 MB（-1 不限）
          <Input type="number" {...register("storageMB", num)} />
        </label>
      </div>
      <fieldset>
        <legend className="mb-3 font-medium">增值功能</legend>
        <div className="flex flex-wrap gap-4">
          {Object.entries(names).map(([k, v]) => (
            <label key={k}>
              <input type="checkbox" value={k} {...register("features")} /> {v}
            </label>
          ))}
        </div>
      </fieldset>
      <div className={grid}>
        <label>
          Token 发放方式
          <select className={select} {...register("mode")}>
            <option value="once">一次性</option>
            <option value="monthly">每个服务月</option>
            <option value="unlimited">不限</option>
          </select>
        </label>
        {mode !== "unlimited" && (
          <label>
            Token 数量
            <Input type="number" {...register("tokens", num)} />
          </label>
        )}
      </div>
      {org ? (
        <div className={grid}>
          <label>
            单独追加 Token
            <Input type="number" {...register("gift", num)} />
          </label>
          <label>
            追加有效至（留空永久）
            <Input type="date" {...register("until")} />
          </label>
          <label>
            调整原因
            <Input required={giftAmount > 0} {...register("reason")} />
          </label>
        </div>
      ) : (
        <p className="text-muted-foreground">修改套餐不会影响已开通的组织。</p>
      )}
      {error && (
        <p role="alert" className="text-destructive">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={isSubmitting}>
          {giftAmount ? "追加 Token" : "保存"}
        </Button>
        <Button type="button" variant="outline" onClick={cancel}>
          取消
        </Button>
      </div>
    </form>
  )
}
function Filters({
  stats = false,
  apply,
}: {
  stats?: boolean
  apply: (s: string) => void
}) {
  return (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(e) => {
        e.preventDefault()
        const data = new FormData(e.currentTarget)
        const q = new URLSearchParams()
        data.forEach((v, k) => {
          if (String(v).trim()) q.set(k, String(v).trim())
        })
        apply(q.toString())
      }}
      onReset={() => apply("")}
    >
      <Input
        name="keyword"
        type="search"
        className="w-full sm:w-52"
        aria-label={stats ? "组织名称或编码" : "套餐名称或编码"}
        placeholder={stats ? "组织名称、编码" : "套餐名称、编码"}
      />
      <select
        className="h-8 rounded-sm border border-input bg-background px-2"
        aria-label={stats ? "功能" : "状态"}
        name={stats ? "feature" : "status"}
      >
        {stats ? (
          <>
            <option value="">全部功能</option>
            {Object.entries(names)
              .filter(([k]) => k !== "scorm")
              .map(([k, v]) => (
                <option value={k} key={k}>
                  {v}
                </option>
              ))}
          </>
        ) : (
          <>
            <option value="">全部状态</option>
            <option value="true">已启用</option>
            <option value="false">已停用</option>
          </>
        )}
      </select>
      <Button type="submit">查询</Button>
      <Button type="reset" variant="outline">
        重置
      </Button>
    </form>
  )
}
export function Plans() {
  const [filters, set] = useState("")
  const list = useDashboardPagedList<Plan>("plans?" + filters, 10, admin)
  const [editing, edit] = useState<Plan>()
  if (editing)
    return (
      <section className="workspace-panel workspace-form">
        <h2 className="font-semibold">
          {editing.id ? "编辑套餐" : "新增套餐"}
        </h2>
        <Editor
          plans={list.rows}
          plan={editing}
          cancel={() => edit(undefined)}
          done={() => {
            edit(undefined)
            list.reload()
          }}
        />
      </section>
    )
  return (
    <div className="h-full min-h-[400px]">
      <DataGrid<Plan>
        label="套餐管理"
        list={list}
        rowKey={(p) => String(p.id)}
        emptyText={filters ? "没有匹配的套餐" : "暂无套餐"}
        filters={
          <Filters
            apply={(v) => {
              set(v)
              list.setPage(1)
              list.reload()
            }}
          />
        }
        actions={
          <Button onClick={() => edit({ ...initial, id: 0, version: 0 })}>
            新增套餐
          </Button>
        }
        columns={[
          col<Plan>("name", "套餐名称", (p) => p.name, 160),
          col<Plan>("code", "套餐编码", (p) => p.code, 132),
          col<Plan>("members", "成员上限", (p) => fmt(p.members), 98),
          col<Plan>(
            "storage",
            "存储空间",
            (p) => (p.storageMB === -1 ? "不限" : fmt(p.storageMB) + " MB"),
            128
          ),
          col<Plan>(
            "tokens",
            "Token 额度",
            (p) =>
              p.mode === "unlimited"
                ? "不限"
                : fmt(p.tokens) +
                  (p.mode === "monthly" ? " / 月" : " · 一次性"),
            176
          ),
          col<Plan>(
            "features",
            "增值功能",
            (p) => p.features.map((k) => names[k]).join("、") || "无",
            240
          ),
          {
            id: "state",
            header: "状态",
            size: 92,
            accessorFn: (p) => (p.enabled ? "启用" : "停用"),
            cell: ({ row: { original: p } }) => (
              <EnabledSwitch
                label={p.name + "的套餐状态"}
                disabled={list.loading}
                checked={p.enabled}
                reload={list.reload}
                update={(enabled) => write("plans", "POST", { ...p, enabled })}
              />
            ),
          },
          dataGridActionsColumn<Plan>(
            (p) => ({
              label: p.name,
              primary: { label: "编辑", onSelect: () => edit(p) },
              items: [
                {
                  label: "复制",
                  onSelect: () =>
                    edit({
                      ...p,
                      id: 0,
                      version: 0,
                      code: "",
                      name: p.name + "副本",
                    }),
                },
              ],
            }),
            { inline: true }
          ),
        ]}
      />
    </div>
  )
}
function Usage({ rows }: { rows: Row[] }) {
  if (!rows?.length)
    return <p className="py-4 text-muted-foreground">暂无模型调用记录</p>
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left whitespace-nowrap">
        <thead>
          <tr>
            {[
              "调用时间",
              "功能",
              "任务",
              "输入",
              "输出",
              "状态",
              "模型",
              "发起账号 ID",
            ].map((v) => (
              <th className="p-2" key={v}>
                {v}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.id} className="border-t">
              {[
                date(r.created_at),
                names[r.feature] || r.feature,
                r.task_id,
                fmt(r.input),
                fmt(r.output),
                r.settled ? "已结算" : "预占中",
                r.model,
                r.actor,
              ].map((v, j) => (
                <td key={j} className="p-2">
                  {v}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
export function Stats() {
  const [filters, set] = useState("")
  const list = useDashboardPagedList<Row>("token-stats?" + filters, 10, admin)
  return (
    <div className="h-full min-h-[400px]">
      <DataGrid<Row>
        label="AI 用量"
        list={list}
        rowKey={(r) => r.id + "-" + r.feature}
        emptyText={filters ? "没有匹配的调用记录" : "近 30 天暂无模型调用"}
        filters={
          <Filters
            stats
            apply={(v) => {
              set(v)
              list.setPage(1)
              list.reload()
            }}
          />
        }
        actions={<span className="text-muted-foreground">近 30 天</span>}
        columns={[
          col<Row>("org", "组织名称", (r) => r.name, 200),
          col<Row>(
            "feature",
            "AI 功能",
            (r) => names[r.feature] || r.feature,
            164
          ),
          col<Row>("calls", "调用次数", (r) => fmt(r.calls), 116),
          col<Row>("input", "输入 Token", (r) => fmt(r.input)),
          col<Row>("output", "输出 Token", (r) => fmt(r.output)),
          col<Row>("total", "合计 Token", (r) =>
            fmt(Number(r.input) + Number(r.output))
          ),
          col<Row>("pending", "未结算", (r) => fmt(r.pending), 102),
        ]}
      />
    </div>
  )
}
function Overview({ data: d }: { data: Summary }) {
  const p = d.service
  return (
    <div className="grid gap-4">
      <strong>
        {p.name} ·{" "}
        {d.active ? (p.trial ? "试用中" : "服务中") : "服务未生效或已到期"} ·{" "}
        {p.end ? "有效至 " + p.end : "永久有效"}
      </strong>
      <div className={grid}>
        {[
          ["成员", fmt(d.members) + " / " + fmt(p.members) + " 人"],
          [
            "存储空间",
            (d.bytes / 1048576).toFixed(2) + " / " + fmt(p.storageMB) + " MB",
          ],
          ["可用 Token", p.mode === "unlimited" ? "不限" : fmt(d.available)],
        ].map(([k, v]) => (
          <div key={k} className="border-l-2 border-primary pl-3">
            <p className="text-muted-foreground">{k}</p>
            <p className="mt-1 text-lg font-medium">{v}</p>
          </div>
        ))}
      </div>
      {d.next && d.active && <p>本周期结束时间　{date(d.next)}</p>}
      <p>增值功能　{p.features.map((k) => names[k]).join("、") || "无"}</p>
      {p.mode !== "unlimited" && (
        <p>
          {p.mode === "monthly" ? "每月" : "一次性"} {fmt(p.tokens)} Token　已用{" "}
          {fmt(d.used)}　预占 {fmt(d.held)}{" "}
          {d.available <= p.tokens * 0.2 && (
            <strong className="text-destructive">额度不足 20%</strong>
          )}
        </p>
      )}
      <details>
        <summary className="cursor-pointer">AI 用量明细（最近 50 次）</summary>
        <Usage rows={d.usage} />
      </details>
    </div>
  )
}
export function Billing({ id }: { id: string }) {
  const r = useResource<Summary>("organizations/" + id + "/billing", admin)
  const plans = useResource<Plan[]>("plans", admin)
  const [editing, edit] = useState(false)
  if (!r.data) return <Failure {...r} />
  return (
    <section className="workspace-panel workspace-form grid gap-4">
      <Overview data={r.data} />
      {r.data.usage
        ?.filter((u) => !u.settled)
        .map((u) => (
          <Reconcile key={u.id} row={u} org={id} reload={r.reload} />
        ))}
      {editing && plans.data ? (
        <Editor
          org={id}
          summary={r.data}
          plans={plans.data}
          done={() => {
            edit(false)
            r.reload()
          }}
          cancel={() => edit(false)}
        />
      ) : (
        <Button className="justify-self-start" onClick={() => edit(true)}>
          调整权益
        </Button>
      )}
      <details>
        <summary>权益变更记录</summary>
        {r.data.logs?.map((l, i) => {
          const a = JSON.parse(l.detail)
          return (
            <p key={i} className="border-t py-2">
              {date(l.created_at)} · {l.actor} ·{" "}
              {a.reconcile
                ? "核对调用 #" + a.reconcile + " · " + fmt(a.tokens) + " Token"
                : a.gift
                  ? "追加 " + fmt(a.gift) + " Token"
                  : a.before.name +
                    " → " +
                    a.after.name +
                    " · " +
                    fmt(a.after.members) +
                    " 人 · " +
                    fmt(a.after.tokens) +
                    " Token"}
              　{a.reason}
            </p>
          )
        })}
      </details>
    </section>
  )
}
export function MyService() {
  const r = useResource<Summary>("/billing")
  return (
    <details
      className="workspace-panel workspace-form"
      open={r.data && !r.data.active}
    >
      <summary className="cursor-pointer font-medium">
        服务与用量　{r.data?.service.name}
      </summary>
      <div className="pt-4">
        {r.data ? <Overview data={r.data} /> : <Failure {...r} />}
      </div>
    </details>
  )
}
const reconcileSchema = z.object({
  input: z.number().int().nonnegative(),
  output: z.number().int().nonnegative(),
  reason: z.string().trim().min(1),
})
function Reconcile({
  row,
  org,
  reload,
}: {
  row: Row
  org: string
  reload: () => void
}) {
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<z.infer<typeof reconcileSchema>>({
    resolver: zodResolver(reconcileSchema),
  })
  return (
    <details>
      <summary>
        核对未结算调用 #{row.id} · {date(row.created_at)}
      </summary>
      <p className="py-2">
        预占超过一小时后可核对。请确认请求已结束，按供应方记录填写实际用量。
      </p>
      <form
        className={grid}
        onSubmit={handleSubmit(async (v) => {
          if (!window.confirm("确认按填写的用量结算并释放剩余预占？")) return
          try {
            await write("organizations/" + org + "/reconcile", "POST", {
              id: row.id,
              ...v,
            })
            reload()
          } catch {
            toast.add({
              type: "error",
              title: "核对失败，请检查预占时间与状态",
            })
          }
        })}
      >
        <label>
          输入 Token
          <Input
            required
            type="number"
            min={0}
            {...register("input", { valueAsNumber: true })}
          />
        </label>
        <label>
          输出 Token
          <Input
            required
            min={0}
            type="number"
            {...register("output", { valueAsNumber: true })}
          />
        </label>
        <label>
          核对依据
          <Input required {...register("reason")} />
        </label>
        <Button type="submit" disabled={isSubmitting}>
          确认结算
        </Button>
      </form>
    </details>
  )
}

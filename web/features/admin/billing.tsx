"use client"
import { useEffect, useState } from "react"
import { ApiError, errorMessage } from "@/api/client"
import {
  CreditEntryType,
  CreditEntryTypeLabels,
  CreditMode,
  CreditModeLabels,
  PlanEdition,
  PlanEditionLabels,
} from "@/src/generated/enums"
import { useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { Button } from "@/components/ui/button"
import {
  BadgeCheck,
  ChevronRight,
  Users,
  HardDrive,
  Sparkles,
  FileQuestion,
  FileInput,
  Presentation,
  ClipboardCheck,
  Package,
  type LucideIcon,
} from "lucide-react"
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogTrigger,
  DialogDescription,
} from "@/components/ui/dialog"
import { Tabs, TabsList, TabsTrigger, TabsContent } from "@/components/ui/tabs"
import { Input } from "@/components/ui/input"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { col, EnabledSwitch } from "./grid"
import { OrganizationFilter } from "./organization-filter"
import {
  type PageResult,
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
const featureIcons: Record<string, LucideIcon> = {
  ai_question_generation: FileQuestion,
  ai_paper_import: FileInput,
  ai_courseware: Presentation,
  ai_grading: ClipboardCheck,
  scorm: Package,
}
const unit = 10000
const credits = (units: number) =>
  (units / unit).toLocaleString("zh-CN", { maximumFractionDigits: 4 })

const duration = (p: Values) =>
  p.edition === PlanEdition.Trial
    ? "14 天"
    : p.months
      ? p.months + " 个月"
      : "长期有效"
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
  mode: z.nativeEnum(CreditMode),
  creditUnits: z.number().nonnegative(),
  edition: z.nativeEnum(PlanEdition),
  price: z.number().int().nonnegative(),
  months: z.number().int().min(0).max(120),
  purchased: z.boolean(),
  enabled: z.boolean(),
  start: z.string(),
  end: z.string(),
  planId: z.number(),
  reason: z.string(),
  gift: z.number(),
  until: z.string(),
})
type Values = z.infer<typeof schema>
type Plan = Values & { id: number; version: number }
type Row = {
  creditUnits: number
  inputRate: number
  outputRate: number
  id: number
  name: string
  feature: string
  input: number
  output: number
  calls: number
  pending: number
  createdAt: string
  taskId: number
  settled: boolean
  model: string
  actor: string
}
import {
  CloudService,
  FirstTraining,
  type ServiceInfo,
} from "./service-requests"

type Summary = ServiceInfo & {
  graceEnd?: string
  batches?: { source: string; available: number; end?: string }[]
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
  logs: { actor: string; detail: string; createdAt: string }[]
}
const initial: Values = {
  name: "",
  code: "",
  features: [],
  mode: CreditMode.Monthly,
  creditUnits: 1000 * unit,
  edition: PlanEdition.Pro,
  price: 1999,
  months: 12,
  purchased: false,
  members: 100,
  storageMB: 51200,
  enabled: true,
  start: "",
  end: "",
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
  const r = useResource<PageResult<Plan>>("plans?options=true", admin)
  return (
    <label className="grid gap-1.5">
      服务套餐
      <select required name="planId" className={select} defaultValue="">
        <option disabled value="">
          请选择套餐
        </option>
        {r.data?.items
          .filter((p) => p.enabled)
          .map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} · {fmt(p.members)} 人 · {duration(p)}
            </option>
          ))}
        <option value="0">自定义（永久有效，不限额度）</option>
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
    defaultValues: {
      ...initial,
      ...plan,
      ...summary?.service,
      creditUnits:
        (summary?.service.creditUnits ??
          plan?.creditUnits ??
          initial.creditUnits) / unit,
    },
  })
  const [mode, giftAmount, purchased, edition] = useWatch({
    control,
    name: ["mode", "gift", "purchased", "edition"],
  })
  const [error, fail] = useState("")
  const [key] = useState(() => crypto.randomUUID())
  const num = { valueAsNumber: true }
  async function save(v: Values) {
    fail("")
    const { gift, reason, until, purchased, ...service } = v
    service.creditUnits = Math.round(v.creditUnits * unit)
    if (
      org &&
      !window.confirm(
        gift
          ? "仅调整积分，其他修改不会保存。确认变动 " + gift + " 积分？"
          : "确认保存权益？启用人数超出名额时，全员暂停学习。存储超额时暂停上传。已有数据保留。\n" +
              "套餐　" +
              summary?.service.name +
              " → " +
              v.name +
              "\n学员名额　" +
              fmt(summary!.service.members) +
              " → " +
              fmt(v.members) +
              "\n空间 MB　" +
              fmt(summary!.service.storageMB) +
              " → " +
              fmt(v.storageMB) +
              "\n积分　" +
              credits(summary!.service.creditUnits) +
              " → " +
              credits(service.creditUnits) +
              "\n增值功能　" +
              (v.features.map((k) => names[k]).join("、") || "无") +
              ""
      )
    )
      return
    try {
      await write(
        org ? "organizations/" + org + "/billing" : "plans",
        "POST",
        org
          ? {
              service,
              version: summary?.version,
              gift: Math.round(gift * unit),
              reason,
              until,
              purchased,
              request: key,
            }
          : { ...service, id: plan?.id, version: plan?.version }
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
        fail("请核对名称与额度，学员名额不能为 0")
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
                      "edition",
                      "price",
                      "months",
                    ] as const)
                      setValue(k, p[k])
                    setValue("creditUnits", p.creditUnits / unit)
                    setValue("start", p.start)
                    setValue("end", p.end)
                  } else {
                    setValue("edition", PlanEdition.Custom)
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
          <p className="self-end text-muted-foreground">
            {PlanEditionLabels[edition]} ·{" "}
            {edition === PlanEdition.Trial
              ? "到期转免费版"
              : edition === PlanEdition.Pro
                ? "到期宽限 7 天后转免费版"
                : "按服务期限生效"}
          </p>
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
          <label>
            所属版本
            <select
              className={select}
              {...register("edition", {
                onChange: (e) => {
                  const v = e.target.value
                  setValue(
                    "mode",
                    v === PlanEdition.Pro
                      ? CreditMode.Monthly
                      : v === PlanEdition.Private
                        ? CreditMode.Unlimited
                        : CreditMode.Once
                  )
                  setValue("months", v === PlanEdition.Pro ? 12 : 0)
                  if (v !== PlanEdition.Pro) setValue("price", 0)
                },
              })}
            >
              {Object.entries(PlanEditionLabels).map(([k, n]) => (
                <option key={k} value={k}>
                  {n}
                </option>
              ))}
            </select>
          </label>
          <label>
            套餐价格（元）
            <Input type="number" min="0" {...register("price", num)} />
          </label>
          <label>
            {edition === PlanEdition.Trial
              ? "试用期固定为 14 天"
              : "服务月数（0 为长期）"}
            <Input
              type={edition === PlanEdition.Trial ? "hidden" : "number"}
              min="0"
              max="120"
              {...register("months", num)}
            />
          </label>
          <label className="self-end">
            <input type="checkbox" {...register("enabled")} /> 启用套餐
          </label>
        </div>
      )}
      <div className={grid}>
        <label>
          学员名额（-1 不限）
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
          积分发放方式
          <select className={select} {...register("mode")}>
            <option value={CreditMode.Once}>
              {CreditModeLabels[CreditMode.Once]}
            </option>
            <option value={CreditMode.Monthly}>
              {CreditModeLabels[CreditMode.Monthly]}
            </option>
            <option value={CreditMode.Unlimited}>
              {CreditModeLabels[CreditMode.Unlimited]}
            </option>
          </select>
        </label>
        {mode !== CreditMode.Unlimited && (
          <label>
            AI 积分
            <Input
              type="number"
              min="0"
              step="0.0001"
              {...register("creditUnits", num)}
            />
          </label>
        )}
      </div>
      {org ? (
        <div className={grid}>
          <label>
            单独调整积分（负数扣减）
            <Input type="number" step="0.0001" {...register("gift", num)} />
          </label>
          <label>
            赠送有效至（留空永久）
            <Input
              type="date"
              disabled={purchased || giftAmount < 0}
              {...register("until")}
            />
          </label>
          <label>
            调整原因
            <Input required={!!giftAmount} {...register("reason")} />
          </label>
          {summary?.service.mode !== CreditMode.Unlimited &&
            summary?.service.edition !== PlanEdition.Free &&
            summary?.service.edition !== PlanEdition.Trial && (
              <label>
                <input type="checkbox" {...register("purchased")} />{" "}
                线下增购（有效期 12 个月）
              </label>
            )}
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
          {giftAmount ? "调整积分" : "保存"}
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
  const [selectedOrg, selectOrg] = useState("")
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
      onReset={() => {
        selectOrg("")
        apply("")
      }}
    >
      {stats ? (
        <OrganizationFilter value={selectedOrg} onChange={selectOrg} />
      ) : (
        <Input
          name="keyword"
          type="search"
          className="w-full sm:w-52"
          aria-label="套餐名称或编码"
          placeholder="套餐名称、编码"
        />
      )}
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
          col<Plan>(
            "edition",
            "版本",
            (p) => PlanEditionLabels[p.edition],
            125
          ),
          col<Plan>(
            "price",
            "价格",
            (p) =>
              p.price
                ? "¥" + fmt(p.price)
                : p.edition === PlanEdition.Private
                  ? "按需报价"
                  : "—",
            96
          ),
          col<Plan>("months", "服务期限", duration, 105),
          col<Plan>("code", "套餐编码", (p) => p.code, 132),
          col<Plan>("members", "学员名额", (p) => fmt(p.members), 98),
          col<Plan>(
            "storage",
            "存储空间",
            (p) => (p.storageMB === -1 ? "不限" : fmt(p.storageMB) + " MB"),
            128
          ),
          col<Plan>(
            "creditUnits",
            "AI 积分",
            (p) =>
              p.mode === CreditMode.Unlimited
                ? "不限"
                : credits(p.creditUnits) +
                  (p.mode === CreditMode.Monthly ? " / 月" : " · 一次性"),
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
                disabled={list.loading || p.code === "free"}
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
              "消耗积分",
              "费率（入 / 出）",
              "输入 Token",
              "输出 Token",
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
                date(r.createdAt),
                names[r.feature] || r.feature,
                r.taskId,
                credits(r.creditUnits),
                r.inputRate + " / " + r.outputRate,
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
          col<Row>(
            "creditUnits",
            "消耗积分",
            (r) => credits(r.creditUnits),
            120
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
type Entry = {
  id: number
  type: CreditEntryType
  taskId: number
  reason?: string
  actor?: string
  createdAt: string
  delta: number
  balance: number
}
function Entries({ org }: { org?: string }) {
  const list = useDashboardPagedList<Entry>(
    org ? "organizations/" + org + "/credits" : "/billing/credits",
    10,
    org ? admin : undefined
  )
  return (
    <div
      className={
        org
          ? "mt-3 h-[380px] min-w-0 overflow-hidden"
          : "mt-3 h-[calc(100%-0.75rem)] min-h-72 min-w-0 overflow-hidden"
      }
    >
      <DataGrid<Entry>
        list={list}
        label="积分流水"
        rowKey={(r) => String(r.id)}
        emptyText="暂无积分变动"
        columns={[
          col<Entry>("createdAt", "时间", (r) => date(r.createdAt), 184),
          col<Entry>(
            "type",
            "变动类型",
            (r) => CreditEntryTypeLabels[r.type],
            150
          ),
          col<Entry>(
            "taskId",
            "任务",
            (r) => (r.taskId ? "#" + r.taskId : "—"),
            90
          ),
          col<Entry>(
            "delta",
            "积分变动",
            (r) => (r.delta > 0 ? "+" : "") + credits(r.delta),
            110
          ),
          col<Entry>(
            "reason",
            "说明",
            (r) =>
              r.type === CreditEntryType.Usage && r.reason
                ? names[r.reason] || r.reason
                : r.reason || "—",
            170
          ),
          ...(org
            ? [
                col<Entry>("balance", "变动后余额", (r) => credits(r.balance)),
                col<Entry>("actor", "操作人", (r) => r.actor || "系统", 180),
              ]
            : []),
        ]}
      />
    </div>
  )
}
export function Billing({
  id,
  refreshOrganization,
}: {
  id: string
  refreshOrganization: () => void
}) {
  const r = useResource<Summary>("organizations/" + id + "/billing", admin)
  const [editing, edit] = useState(false)
  const plans = useResource<PageResult<Plan>>(
    editing ? "plans?options=true" : "",
    admin
  )
  const d = r.data
  if (!d)
    return (
      <div className="workspace-panel">
        <Failure {...r} />
      </div>
    )
  if (editing)
    return (
      <section className="workspace-panel workspace-form">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b pb-4">
          <h3 className="text-base font-semibold">
            调整权益 · {d.service.name}
          </h3>
          <Button variant="outline" size="sm" onClick={() => edit(false)}>
            返回概览
          </Button>
        </div>
        {plans.data ? (
          <Editor
            org={id}
            summary={d}
            plans={plans.data.items}
            done={() => {
              edit(false)
              r.reload()
              refreshOrganization()
            }}
            cancel={() => edit(false)}
          />
        ) : (
          <Failure {...plans} />
        )}
      </section>
    )
  return (
    <div className="@container">
      <div className="grid grid-cols-1 items-start gap-4 @min-[960px]:grid-cols-[minmax(380px,2fr)_minmax(0,3fr)]">
        <section className="workspace-panel">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-3 border-b pb-4">
            <ServiceHeading data={d} />
            <Button size="sm" onClick={() => edit(true)}>
              调整权益
            </Button>
          </div>
          <ServiceDetails data={d} />
        </section>
        <div className="grid min-w-0 grid-cols-1 gap-3">
          <PendingUsage key={id} org={id} reload={r.reload} />
          <section className="workspace-panel">
            <Tabs defaultValue="changes" className="min-w-0 gap-3">
              <TabsList aria-label="权益记录" className="max-w-full">
                <TabsTrigger value="changes">权益变更</TabsTrigger>
                <TabsTrigger value="credits">积分流水</TabsTrigger>
                <TabsTrigger value="usage">模型调用</TabsTrigger>
              </TabsList>
              <TabsContent value="changes" className="min-w-0">
                <Changes logs={d.logs} />
              </TabsContent>
              <TabsContent value="credits" className="min-w-0">
                <Entries key={d.version + ":" + d.held} org={id} />
              </TabsContent>
              <TabsContent value="usage" className="min-w-0">
                <p className="mb-2 text-xs text-muted-foreground">
                  最近 50 次模型调用
                </p>
                <Usage rows={d.usage} />
              </TabsContent>
            </Tabs>
          </section>
        </div>
      </div>
    </div>
  )
}

function Changes({ logs }: { logs: Summary["logs"] }) {
  if (!logs?.length)
    return (
      <p className="border-t py-12 text-center text-muted-foreground">
        暂无权益变更记录
      </p>
    )
  return (
    <ol className="border-t">
      {logs.map((l, i) => {
        const a = JSON.parse(l.detail)
        const title = a.reconcile
          ? "核对调用 #" + a.reconcile
          : a.gift
            ? "调整 AI 积分"
            : a.before.name + " → " + a.after.name
        const detail = a.reconcile
          ? fmt(a.tokens) + " Token"
          : a.gift
            ? credits(a.gift) + " 积分"
            : fmt(a.after.members) +
              " 人 · " +
              (a.after.mode === CreditMode.Unlimited
                ? "积分不限"
                : credits(a.after.creditUnits) + " 积分")
        return (
          <li
            key={i}
            className="grid gap-1.5 border-b py-4 wrap-anywhere last:border-0"
          >
            <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
              <h4 className="font-medium">{title}</h4>
              <span className="text-sm tabular-nums">{detail}</span>
            </div>
            {a.reason && <p className="whitespace-pre-wrap">{a.reason}</p>}
            <p className="flex flex-wrap gap-x-3 text-xs text-muted-foreground">
              <span>{l.actor || "系统"}</span>
              <time dateTime={l.createdAt}>{date(l.createdAt)}</time>
            </p>
          </li>
        )
      })}
    </ol>
  )
}

function serviceLabels(d: Summary) {
  const p = d.service
  const trial = p.edition === PlanEdition.Trial
  const status = d.graceEnd
    ? "宽限期"
    : !d.active
      ? "服务未生效或已到期"
      : trial
        ? "试用中"
        : "服务中"
  const expiry = d.graceEnd
    ? "宽限期至 " + d.graceEnd
    : p.end
      ? "有效至 " + p.end + (trial && d.cloud ? "，到期恢复免费版" : "")
      : "永久有效"
  return { status, expiry }
}
function ServiceHeading({ data: d }: { data: Summary }) {
  const { status, expiry } = serviceLabels(d)
  return (
    <div className="flex min-w-0 items-center gap-3">
      <span className="rounded-lg grid size-10 shrink-0 place-items-center bg-primary/10 text-primary">
        <BadgeCheck className="size-6" />
      </span>
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-base font-semibold break-all">
            {d.service.name}
          </h2>
          <span
            className={
              d.active && !d.graceEnd
                ? "rounded bg-primary/10 px-2 py-0.5 text-xs text-primary"
                : "text-xs text-destructive"
            }
          >
            {status}
          </span>
        </div>
        <p className="mt-0.5 text-xs text-muted-foreground">{expiry}</p>
      </div>
    </div>
  )
}
function ServiceAlerts({ data: d }: { data: Summary }) {
  const p = d.service
  return (
    <>
      {" "}
      {d.graceEnd && (
        <p role="alert" className="text-destructive">
          宽限期至 {d.graceEnd}，期间不发放新一期积分，到期后将转为免费版。
        </p>
      )}
      {p.members > 0 && d.members > p.members && (
        <p className="text-destructive">
          启用人数超出 {d.members - p.members}{" "}
          个名额，全员已暂停学习。请停用多余账号或升级套餐，人数符合上限后自动恢复。
        </p>
      )}
      {p.storageMB >= 0 && d.bytes > p.storageMB * 1048576 && (
        <p className="text-destructive">存储超额，原文件保留，暂停新增上传。</p>
      )}
    </>
  )
}

function serviceMetrics(d: Summary) {
  const p = d.service
  const mb = d.bytes / 1048576
  const gb = mb >= 1024
  return [
    {
      icon: Users,
      label: "启用学员",
      value: fmt(d.members),
      limit: p.members,
      used: d.members,
      unit: "人",
    },
    {
      icon: HardDrive,
      label: "存储空间",
      value: (gb ? mb / 1024 : mb).toLocaleString("zh-CN", {
        maximumFractionDigits: 2,
      }),
      limit: p.storageMB,
      used: mb,
      unit: gb ? "GB" : "MB",
    },
    {
      icon: Sparkles,
      label: "可用 AI 积分",
      value: p.mode === CreditMode.Unlimited ? "不限" : credits(d.available),
    },
  ]
}

function ServiceDetails({ data: d }: { data: Summary }) {
  const p = d.service
  return (
    <div className="grid gap-5 py-2 tabular-nums">
      <ServiceAlerts data={d} />
      {serviceMetrics(d).map(
        ({ icon: Icon, label, value, unit, limit, used }) => (
          <div key={label}>
            <div className="flex flex-wrap items-center justify-between gap-1">
              <span className="flex items-center gap-2">
                <Icon className="size-4 text-muted-foreground" />
                {label}
              </span>
              <span>
                <strong className="font-semibold">
                  {value} {unit}
                </strong>
                {limit !== undefined && (
                  <span className="text-muted-foreground">
                    {" "}
                    /{" "}
                    {limit === -1
                      ? "不限"
                      : unit === "人"
                        ? fmt(limit) + " 人"
                        : limit >= 1024 && limit % 1024 === 0
                          ? fmt(limit / 1024) + " GB"
                          : fmt(limit) + " MB"}
                  </span>
                )}
              </span>
            </div>
            {limit !== undefined && limit > 0 && (
              <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-muted">
                <div
                  className={
                    used > limit
                      ? "h-full bg-destructive"
                      : "h-full rounded-full bg-primary"
                  }
                  style={{ width: Math.min(100, (used / limit) * 100) + "%" }}
                />
              </div>
            )}
          </div>
        )
      )}
      {p.mode === CreditMode.Unlimited ? (
        d.held > 0 && <p>预占 {credits(d.held)} 积分</p>
      ) : (
        <div className="-mt-2 grid gap-2 rounded-md bg-muted/60 p-3">
          <div className="flex flex-wrap gap-x-5 gap-y-1">
            <span>
              {p.mode === CreditMode.Monthly ? "每月" : "一次性"}发放{" "}
              {credits(p.creditUnits)}
            </span>
            <span>已用 {credits(d.used)}</span>
            <span>预占 {credits(d.held)}</span>
          </div>
          {d.next && d.active && (
            <p className="text-muted-foreground">本周期结束于 {date(d.next)}</p>
          )}
          {d.batches?.map((b, i) => (
            <div
              key={i}
              className="flex flex-wrap justify-between gap-x-2 border-t pt-2"
            >
              <span>
                {b.source}剩余 {credits(b.available)} 积分
              </span>
              {b.end && (
                <span className="text-muted-foreground">
                  {date(b.end)} 到期
                </span>
              )}
            </div>
          ))}
        </div>
      )}
      <div className="border-t pt-4">
        <h3 className="font-medium">增值功能</h3>
        {p.features.length ? (
          <ul className="mt-3 flex flex-wrap gap-2">
            {p.features.map((k) => {
              const Icon = featureIcons[k] ?? Package
              return (
                <li
                  key={k}
                  className="flex items-center gap-2 rounded-md bg-muted/70 px-3 py-2 break-all"
                >
                  <Icon aria-hidden className="size-4 shrink-0 text-primary" />
                  {names[k] ?? k}
                </li>
              )
            })}
          </ul>
        ) : (
          <p className="mt-2 text-muted-foreground">暂未开通增值功能</p>
        )}
      </div>
    </div>
  )
}

export function MyService() {
  const r = useResource<Summary>("/billing")
  const d = r.data
  if (!d)
    return (
      <div className="workspace-panel">
        <Failure {...r} />
      </div>
    )
  const p = d.service
  const { status, expiry } = serviceLabels(d)
  return (
    <>
      <section
        aria-label="我的服务"
        className="workspace-panel @container grid min-w-0 gap-3 text-sm"
      >
        <div className="grid grid-cols-1 items-center gap-3 @min-[920px]:grid-cols-[auto_1fr_auto] @min-[920px]:gap-6">
          <ServiceHeading data={d} />
          <div className="grid grid-cols-3 gap-2 border-t pt-3 @min-[920px]:border-t-0 @min-[920px]:border-l @min-[920px]:pt-0 @min-[920px]:pl-6">
            {serviceMetrics(d).map(
              ({ icon: Icon, label, value, unit, limit }) => (
                <div
                  key={label}
                  className="flex min-w-0 flex-col gap-1 break-words"
                >
                  <span className="flex items-center gap-1.5 text-xs text-muted-foreground sm:text-sm">
                    <Icon className="hidden size-4 sm:block" />
                    {label}
                  </span>
                  <span className="font-medium tabular-nums">
                    {value}
                    {unit === "人" && limit !== -1
                      ? " / " + fmt(limit)
                      : ""}{" "}
                    {unit}
                  </span>
                </div>
              )
            )}
          </div>
          <div className="flex flex-wrap items-center gap-2 @min-[920px]:max-w-88">
            {d.cloud && <CloudService data={d} reload={r.reload} />}
            <Dialog>
              <DialogTrigger
                render={
                  <Button
                    variant="ghost"
                    size="sm"
                    className="ml-auto text-primary"
                  />
                }
              >
                服务详情
                <ChevronRight />
              </DialogTrigger>
              <DialogContent className="h-[640px] max-h-[90dvh] w-[calc(100%-2rem)] grid-cols-1 grid-rows-[auto_minmax(0,1fr)] gap-5 sm:max-w-[800px] sm:p-6">
                <div className="pr-7">
                  <DialogTitle className="break-all">
                    {p.name} · 服务详情
                  </DialogTitle>
                  <DialogDescription className="mt-1">
                    {status} · {expiry}
                  </DialogDescription>
                </div>
                <Tabs defaultValue="overview" className="min-h-0 min-w-0 gap-3">
                  <TabsList aria-label="服务详情" variant="line">
                    <TabsTrigger value="overview">服务概览</TabsTrigger>
                    <TabsTrigger value="credits">积分流水</TabsTrigger>
                  </TabsList>
                  <TabsContent
                    value="overview"
                    className="min-h-0 overflow-y-auto border-t pt-2"
                  >
                    <ServiceDetails data={d} />
                  </TabsContent>
                  <TabsContent
                    value="credits"
                    className="min-h-0 overflow-y-auto border-t"
                  >
                    <Entries />
                  </TabsContent>
                </Tabs>
              </DialogContent>
            </Dialog>
          </div>
        </div>
        <ServiceAlerts data={d} />
      </section>
      {d.cloud && <FirstTraining data={d} />}
    </>
  )
}
type Pending = Pick<Row, "id" | "taskId" | "model" | "createdAt"> & {
  waitSeconds: number
}

function PendingUsage({ org, reload }: { org: string; reload: () => void }) {
  const list = useDashboardPagedList<Pending>(
    "organizations/" + org + "/reconcile",
    10,
    admin
  )
  const [selected, select] = useState<Pending>()
  const { rows, reload: refresh } = list
  useEffect(() => {
    const next = rows.find((row) => row.waitSeconds > 0)
    if (!next) return
    const timer = setTimeout(refresh, next.waitSeconds * 1000)
    return () => clearTimeout(timer)
  }, [rows, refresh])
  if (list.error) return <Failure {...list} />
  if (list.data && !list.total) return null
  return (
    <details className="workspace-panel workspace-form min-w-0">
      <summary className="cursor-pointer font-medium text-primary">
        未结算调用{list.data ? `（${list.total}）` : "（加载中…）"}
      </summary>
      {selected ? (
        <Reconcile
          row={selected}
          org={org}
          cancel={() => select(undefined)}
          reload={() => {
            select(undefined)
            list.reload()
            reload()
          }}
        />
      ) : (
        <div className="mt-3 grid gap-2">
          <p className="text-muted-foreground">
            预占满 1 小时后，核对按钮会自动启用。
          </p>
          <div className="h-[380px] min-w-0 overflow-hidden">
            <DataGrid<Pending>
              label="未结算调用"
              list={list}
              rowKey={(r) => String(r.id)}
              emptyText="暂无未结算调用"
              columns={[
                col<Pending>("id", "调用", (r) => "#" + r.id, 100),
                col<Pending>(
                  "createdAt",
                  "预占时间",
                  (r) => date(r.createdAt),
                  184
                ),
                col<Pending>("taskId", "任务", (r) => "#" + r.taskId, 100),
                col<Pending>("model", "模型", (r) => r.model),
                dataGridActionsColumn<Pending>(
                  (r) => ({
                    label: "调用 #" + r.id,
                    items: [
                      {
                        label: "核对",
                        disabled: r.waitSeconds > 0,
                        onSelect: () => select(r),
                      },
                    ],
                  }),
                  { inline: true }
                ),
              ]}
            />
          </div>
        </div>
      )}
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
  cancel,
  reload,
}: {
  cancel: () => void
  row: Pending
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
    <div className="py-2">
      <strong>
        核对调用 #{row.id} · {row.model} · {date(row.createdAt)}
      </strong>
      <p className="py-2">请确认请求已结束，按供应方记录填写实际用量。</p>
      <form
        className={grid}
        onSubmit={handleSubmit(async (v) => {
          if (!window.confirm("确认按填写的用量结算并释放剩余预占？")) return
          try {
            await write("organizations/" + org + "/reconcile", "POST", {
              id: row.id,
              ...v,
            })
            toast.add({ type: "success", title: "已结算" })
            reload()
          } catch (error) {
            if (error instanceof ApiError && error.status === 409) {
              toast.add({ type: "info", title: "该调用已结算，无需重复核对" })
              reload()
              return
            }
            toast.add({
              type: "error",
              title: errorMessage(error, "核对失败，请重试"),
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
        <Button
          type="button"
          variant="outline"
          onClick={cancel}
          disabled={isSubmitting}
        >
          取消
        </Button>
      </form>
    </div>
  )
}

import { useState } from "react"
import { useForm } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { DataGrid } from "@/components/data-grid/data-grid"
import { ProjectDialog } from "@/components/project-dialog"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { admin, write, date } from "./api"
import { col } from "./grid"

const schema = z.object({
  name: z.string().trim().min(1),
  contact: z.string().trim().min(1),
  email: z.email(),
  phone: z.string().regex(/^\+?\d{7,15}$/),
  remark: z.string().max(1000),
})
const states = { pending: "待处理", opened: "已开通", closed: "已关闭" }
type Item = z.infer<typeof schema> & {
  id: number
  createdAt: string
  size: string
  description: string
  status: keyof typeof states
  organizationId?: number
  pending: boolean
}
type Plan = {
  name: string
  code: string
  enabled: boolean
  members: number
  storageMB: number
  tokens: number
  mode: string
  version: number
  features: string[]
}
const features: Record<string, string> = {
  ai_question_generation: "AI 智能出题",
  ai_grading: "AI 智能阅卷",
  ai_courseware: "AI 智能课件",
  ai_paper_import: "AI 试卷导入",
  scorm: "SCORM 课件",
}
export function Applications({ refresh }: { refresh: () => void }) {
  const [filters, set] = useState("")
  const list = useDashboardPagedList<
    Item,
    { items: Item[]; total: number; mail: boolean }
  >("trial-applications?" + filters, 10, admin)
  const [selected, select] = useState<{ row: Item; open: boolean }>()
  function filter(v: string) {
    set(v)
    list.setPage(1)
    list.reload()
  }
  return (
    <div className="h-full min-h-[400px]">
      <DataGrid<Item>
        list={list}
        label="入驻申请"
        rowKey={(r) => String(r.id)}
        emptyText={filters ? "没有匹配的申请" : "暂无入驻申请"}
        filters={
          <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(e) => {
              e.preventDefault()
              const d = new FormData(e.currentTarget)
              filter(
                new URLSearchParams({
                  keyword: String(d.get("keyword")).trim(),
                  status: String(d.get("status")),
                }).toString()
              )
            }}
            onReset={() => filter("")}
          >
            <Input
              type="search"
              className="w-full sm:w-64"
              placeholder="组织、联系人、手机或邮箱"
              name="keyword"
              aria-label="搜索申请"
            />
            <select
              className="h-8 rounded-sm border bg-background px-2"
              name="status"
              aria-label="申请状态"
            >
              <option value="">全部状态</option>
              {Object.entries(states).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            <Button type="submit">查询</Button>
            <Button type="reset" variant="outline">
              重置
            </Button>
          </form>
        }
        columns={[
          col<Item>("name", "组织名称", (r) => r.name, 240),
          col<Item>("contact", "联系人", (r) => r.contact, 100),
          col<Item>(
            "phone",
            "手机号",
            (r) => r.phone.slice(0, 3) + "****" + r.phone.slice(-3),
            128
          ),
          col<Item>(
            "email",
            "邮箱",
            (r) => r.email[0] + "***@" + r.email.split("@").at(-1)
          ),
          col<Item>("size", "预计人数", (r) => r.size || "—", 112),
          col<Item>("created", "申请时间", (r) => date(r.createdAt), 176),
          col<Item>("status", "状态", (r) => states[r.status], 96),
          {
            id: "actions",
            header: "操作",
            size: 172,
            cell: ({ row: { original: r } }) => (
              <div className="flex gap-1">
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => select({ row: r, open: false })}
                >
                  查看
                </Button>
                {r.status === "pending" && (
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => select({ row: r, open: true })}
                  >
                    开通试用
                  </Button>
                )}
                {r.organizationId && (
                  <a
                    className="self-center text-primary"
                    href={"/admin/organizations/" + r.organizationId}
                  >
                    查看组织
                  </a>
                )}
              </div>
            ),
          },
        ]}
      />
      {selected && (
        <Review
          {...selected}
          mail={!!list.data?.mail}
          close={() => select(undefined)}
          saved={() => {
            list.reload()
            refresh()
          }}
        />
      )}
    </div>
  )
}
function Review({
  row,
  open,
  mail,
  close,
  saved,
}: {
  row: Item
  open: boolean
  mail: boolean
  close: () => void
  saved: () => void
}) {
  const [opening, setOpening] = useState(open)
  const [issued, issue] = useState<{
    token?: string
    message: string
    organizationId: number
  }>()
  const [error, fail] = useState("")
  const [copied, copy] = useState(false)
  const plans = useResource<Plan[]>("plans", admin)
  const trial = plans.data?.find((p) => p.code === "trial" && p.enabled)
  const {
    register,
    handleSubmit,
    formState: { isSubmitting },
  } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: row,
  })
  const action = (action: string) =>
    handleSubmit(
      async (values) => {
        if (action === "close" && !confirm("确认关闭此申请？")) return
        if (
          ["link", "resend"].includes(action) &&
          !confirm("重新签发会使旧激活链接失效，是否继续？")
        )
          return
        fail("")
        try {
          const result = await write("trial-applications/" + row.id, "POST", {
            ...values,
            action,
            version: trial?.version,
          })
          if (["remark", "close"].includes(action)) close()
          else issue(result as typeof issued)
          saved()
        } catch (e) {
          fail((e as Error).message)
        }
      },
      () => fail("请检查联系人、手机号和邮箱格式")
    )
  const link = issued?.token
    ? location.origin + "/activate#" + issued.token
    : ""
  return (
    <ProjectDialog
      open
      onOpenChange={(v) => {
        if (!v && !isSubmitting) close()
      }}
      title={issued ? "试用已开通" : opening ? "开通试用" : "入驻申请详情"}
      size="lg"
    >
      {issued ? (
        <div className="grid gap-4">
          <p>
            {issued.message ||
              "请将激活链接单独交给申请人，链接 72 小时内有效。"}
          </p>
          {link && (
            <>
              <Input
                aria-label="激活链接"
                readOnly
                value={link}
                onFocus={(e) => e.target.select()}
              />
              <Button
                onClick={async () => {
                  try {
                    await navigator.clipboard.writeText(link)
                    copy(true)
                  } catch {
                    fail("请手动选择并复制链接")
                  }
                }}
              >
                {copied ? "已复制" : "复制激活链接"}
              </Button>
            </>
          )}
          <a
            className="text-primary"
            href={"/admin/organizations/" + issued.organizationId}
          >
            查看组织
          </a>
        </div>
      ) : (
        <div className="grid gap-4 text-sm">
          <div className="grid gap-3 sm:grid-cols-2">
            {(
              [
                ["name", "组织名称"],
                ["contact", "联系人"],
                ["phone", "手机号"],
                ["email", "邮箱"],
              ] as const
            ).map(([k, label]) => (
              <label key={k} className="grid gap-1.5">
                {label}
                <Input readOnly={!opening} {...register(k)} />
              </label>
            ))}
          </div>
          <p className="break-words">
            预计人数　{row.size || "未填写"}
            <br />
            需求描述　{row.description || "未填写"}
          </p>
          <label className="grid gap-1.5">
            平台备注
            <textarea
              className="rounded-md border p-2"
              maxLength={1000}
              {...register("remark")}
            />
          </label>
          {opening && (
            <div className="grid gap-2 rounded-md bg-muted p-4">
              {trial ? (
                <>
                  <strong>{trial.name} · 开通当天起 14 天</strong>
                  <p>
                    {trial.members < 0 ? "成员不限" : trial.members + " 人"}　
                    {trial.storageMB < 0 ? "空间不限" : trial.storageMB + " MB"}
                    　
                    {trial.mode === "unlimited"
                      ? "Token 不限"
                      : trial.tokens.toLocaleString() + " Token"}
                  </p>
                  <p>{trial.features.map((k) => features[k]).join("、")}</p>
                  <p>
                    {mail
                      ? "将自动发送激活邮件"
                      : "未配置邮件，开通后请复制激活链接"}
                  </p>
                </>
              ) : (
                plans.error || (!plans.data ? "加载套餐…" : "试用套餐未启用")
              )}
            </div>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            <Button variant="outline" onClick={close}>
              取消
            </Button>
            {!opening && (
              <Button
                variant="outline"
                disabled={isSubmitting}
                onClick={action("remark")}
              >
                保存备注
              </Button>
            )}
            {!opening && row.status === "pending" && (
              <Button
                variant="outline"
                disabled={isSubmitting}
                onClick={action("close")}
              >
                关闭申请
              </Button>
            )}
            {row.status === "pending" && (
              <Button
                disabled={isSubmitting || (opening && !trial)}
                onClick={opening ? action("open") : () => setOpening(true)}
              >
                {opening ? "确认开通" : "开通试用"}
              </Button>
            )}
            {row.pending && (
              <>
                <Button disabled={isSubmitting} onClick={action("link")}>
                  生成激活链接
                </Button>
                {mail && (
                  <Button disabled={isSubmitting} onClick={action("resend")}>
                    重发邮件
                  </Button>
                )}
              </>
            )}
          </div>
        </div>
      )}
      {error && (
        <p role="alert" className="mt-3 text-destructive">
          {error}
        </p>
      )}
    </ProjectDialog>
  )
}

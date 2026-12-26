"use client"
import { useState, useEffect } from "react"
import { useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { request, errorMessage } from "@/api/client"
import { getAllPages } from "@/features/exams/api"
import { ProjectDialog } from "@/components/project-dialog"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useResource, type PageResult } from "@/hooks/use-dashboard-paged-list"
import { type Options, type Certificate } from "./types"
import { Art } from "./art"
import { sampleIssue, control } from "./editor"

export type Rule = {
  id: number
  source: string
  title: string
  condition: string
  enabled: boolean
  certificateId: number
  certificateName: string
  certificateEnabled: boolean
  effectiveAt: string
}
type Props = {
  certificate?: Certificate
  rule?: Rule
  source?: string
  close: () => void
  saved: () => void
}
const schema = z.object({
  sources: z
    .array(z.string())
    .min(1, "请至少选择一项来源")
    .max(100, "每次最多选择 100 项"),
  certificateId: z.string().min(1, "请选择颁发证书"),
  enabled: z.boolean(),
})
export function saveRule(id: number | undefined, data: z.infer<typeof schema>) {
  return request<number[]>(
    id ? "/certificate-rules/" + id : "/certificate-rules",
    {
      method: id ? "PUT" : "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        ...data,
        certificateId: Number(data.certificateId),
      }),
    }
  )
}
export function useCertificates() {
  const [rows, set] = useState<Certificate[]>()
  const [error, fail] = useState("")
  const [version, reload] = useState(0)
  useEffect(() => {
    let active = true
    getAllPages<Certificate>("/certificates")
      .then((list) => {
        if (active) {
          set(list)
          fail("")
        }
      })
      .catch((e) => {
        if (active) fail(errorMessage(e, "加载证书失败"))
      })
    return () => {
      active = false
    }
  }, [version])
  return { rows, error, retry: () => reload((i) => i + 1) }
}
export function RuleDialog(props: Props) {
  const options = useResource<Options>("/certificates/options")
  const existing = useResource<PageResult<Rule>>(
    props.source
      ? "/certificate-rules?source=" + encodeURIComponent(props.source)
      : ""
  )
  const definitions = useCertificates()
  const rule = props.rule ?? existing.data?.items[0]
  const ready =
    options.data && definitions.rows && (!props.source || existing.data)
  if (!ready)
    return (
      <ProjectDialog
        open
        title="发放规则"
        onOpenChange={(o) => {
          if (!o) props.close()
        }}
      >
        {existing.error || options.error || definitions.error ? (
          <ReadError
            error={existing.error || options.error || definitions.error}
            retry={() => {
              options.reload()
              existing.reload()
              definitions.retry()
            }}
          />
        ) : (
          "正在加载…"
        )}
      </ProjectDialog>
    )
  return (
    <Form
      {...props}
      rule={rule}
      options={options.data!}
      definitions={definitions.rows!}
    />
  )
}
function Form({
  source,
  rule,
  certificate,
  close,
  saved,
  options,
  definitions,
}: Props & { options: Options; definitions: Certificate[] }) {
  const fixed = source ?? rule?.source
  const [kind, choose] = useState("course")
  const [keyword, search] = useState("")
  const [error, fail] = useState("")
  const {
    register,
    control: fields,
    handleSubmit,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      certificateId: String(rule?.certificateId ?? certificate?.id ?? ""),
      enabled: rule?.enabled ?? true,
      sources: fixed ? [fixed] : [],
    },
  })
  const selected = useWatch({ control: fields, name: "sources" })
  const certId = useWatch({ control: fields, name: "certificateId" })
  const def = definitions.find((x) => String(x.id) === certId)
  const current = options.sources?.find((x) => x.id === fixed)
  const choices =
    options.sources?.filter(
      (x) =>
        x.id.startsWith(kind + ":") &&
        x.name.toLowerCase().includes(keyword.trim().toLowerCase())
    ) ?? []
  const submit = handleSubmit(async (data) => {
    try {
      await saveRule(rule?.id, data)
      toast.add({
        type: "success",
        title: rule
          ? "发放规则已更新"
          : "已创建 " + data.sources.length + " 条发放规则",
      })
      saved()
    } catch (e) {
      fail(errorMessage(e, "保存失败，请重试"))
    }
  })
  return (
    <ProjectDialog
      open
      size="xl"
      title={rule ? "编辑发放规则" : "新建发放规则"}
      onOpenChange={(o) => {
        if (!o && !isSubmitting) close()
      }}
      footer={
        <>
          <Button variant="outline" onClick={close}>
            取消
          </Button>
          <Button
            disabled={isSubmitting || (!!fixed && !current)}
            type="submit"
            form="rule-form"
          >
            {isSubmitting ? "保存中…" : "保存规则"}
          </Button>
        </>
      }
    >
      <form
        id="rule-form"
        onSubmit={submit}
        className="grid items-start gap-6 text-sm md:grid-cols-[1fr_1.08fr]"
      >
        <div className="grid min-w-0 gap-4">
          {fixed ? (
            <div className="grid gap-2">
              <strong className="wrap-anywhere">
                {current?.name ?? "来源不可用"}
              </strong>
              <p className="text-muted-foreground">{current?.condition}</p>
            </div>
          ) : (
            <>
              <div className="flex gap-2">
                {[
                  ["course", "课程结业"],
                  ["exam", "考试通过"],
                ].map(([id, title]) => (
                  <Button
                    key={id}
                    type="button"
                    aria-pressed={kind === id}
                    variant={kind === id ? "default" : "outline"}
                    onClick={() => {
                      if (kind !== id) {
                        choose(id)
                        setValue("sources", [])
                        search("")
                      }
                    }}
                  >
                    {title}
                  </Button>
                ))}
              </div>
              <div className="grid gap-2">
                <Input
                  placeholder={
                    kind === "course" ? "搜索课程名称" : "搜索考试名称"
                  }
                  aria-label="搜索发放来源"
                  value={keyword}
                  onChange={(e) => search(e.target.value)}
                />
                <div className="max-h-52 divide-y overflow-y-auto rounded-md border px-3">
                  {choices.map((x) => (
                    <label
                      key={x.id}
                      className="flex items-start gap-2 py-2.5 wrap-anywhere"
                    >
                      <input
                        type="checkbox"
                        disabled={!!x.ruleId}
                        className="mt-1"
                        checked={selected.includes(x.id)}
                        onChange={(e) =>
                          setValue(
                            "sources",
                            e.target.checked
                              ? [...selected, x.id]
                              : selected.filter((v) => v !== x.id),
                            { shouldValidate: true }
                          )
                        }
                      />
                      <span>
                        {x.name.slice(5)}
                        <small className="block text-muted-foreground">
                          {x.ruleId ? "已配置规则" : x.condition}
                        </small>
                      </span>
                    </label>
                  ))}
                  {!choices.length && (
                    <p className="py-4 text-muted-foreground">
                      没有匹配的已发布来源
                    </p>
                  )}
                </div>
                <p className="text-xs text-muted-foreground">
                  已选 {selected.length} 项，每项生成一条独立规则
                </p>
                {errors.sources && (
                  <p role="alert" className="text-destructive">
                    {errors.sources.message}
                  </p>
                )}
              </div>
            </>
          )}
          <label className="grid gap-2">
            颁发证书
            <select className={control} {...register("certificateId")}>
              <option value="">请选择证书</option>
              {definitions
                .filter((d) => d.enabled || d.id === rule?.certificateId)
                .map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.name}
                    {!d.enabled && "（已停用）"}
                  </option>
                ))}
            </select>
          </label>
          {errors.certificateId && (
            <p role="alert" className="text-destructive">
              {errors.certificateId.message}
            </p>
          )}
          <label>
            <input type="checkbox" {...register("enabled")} /> 启用自动发放
          </label>
          <p className="text-xs leading-5 text-muted-foreground">
            仅对生效后新达标的学员自动发放。历史成绩请在规则列表中选择「历史补发」。
          </p>
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
        </div>
        <div className="grid min-w-0 gap-3">
          <strong>证书预览</strong>
          {def ? (
            <>
              <Art row={sampleIssue(def, options.organization)} />
              <span className="text-xs text-muted-foreground">
                {def.design.issuer} · 样例数据
              </span>
            </>
          ) : (
            <div className="grid aspect-[1.414] place-items-center rounded-md border border-dashed bg-muted/30 text-muted-foreground">
              {definitions.some((x) => x.enabled)
                ? "选择证书后可预览"
                : "请先在证书列表中创建并启用证书"}
            </div>
          )}
        </div>
      </form>
    </ProjectDialog>
  )
}

"use client"
import { useState } from "react"
import { useForm, useWatch } from "react-hook-form"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { ProjectDialog } from "@/components/project-dialog"
import { Art, Download, artwork } from "./art"
import {
  styles,
  variables,
  post,
  type Certificate,
  type Issue,
  type Options,
} from "./types"

const schema = z.object({
  name: z.string().trim().min(1).max(60),
  enabled: z.boolean(),
  public: z.boolean(),
  sources: z.array(z.string()),
  design: z.object({
    title: z.string().trim().min(1).max(40),
    issuer: z.string().trim().min(1).max(60),
    body: z.string().trim().min(1).max(180),
    style: z.string(),
    prefix: z.string().regex(/^[A-Z0-9]{1,12}$/),
    duration: z.number().int().positive(),
    unit: z.string(),
    logo: z.string(),
    seal: z.string(),
  }),
})
export const control =
  "rounded-md border bg-background px-2 py-1.5 text-sm min-w-0"
export function Editor({
  initial,
  options,
  close,
  saved,
  source,
}: {
  initial?: Certificate
  options: Options
  close: () => void
  saved: () => void
  source: string
}) {
  const [error, setError] = useState("")
  const [search, filter] = useState("")
  const {
    register,
    handleSubmit,
    control: form,
    setValue,
    formState: { isSubmitting },
  } = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: initial ?? {
      name: "",
      enabled: true,
      public: false,
      sources: source ? [source] : [],
      design: {
        issuer: options.organization,
        title: "培训合格证书",
        style: "blue",
        prefix: "LF",
        duration: 1,
        unit: "forever",
        logo: "",
        seal: "",
        body: "已完成规定的培训内容，考核合格，特发此证。",
      },
    },
  })
  const value = useWatch({ control: form }) as z.infer<typeof schema>
  const p = value.design
  const duration = Number.isFinite(p.duration)
    ? Math.min(3650, Math.max(1, p.duration))
    : 1
  const sample: Issue = {
    id: 0,
    holder: "陈雨桐",
    token: "",
    status: "样例",
    name: value.name,
    department: "产品研发部",
    number: p.prefix + "-20270115-000128",
    source: "manual",
    date: "2027-01-15",
    achieved: "2027-01-15",
    until:
      p.unit === "forever"
        ? "长期有效"
        : new Date(
            Date.UTC(
              2027 + (p.unit === "year" ? duration : 0),
              p.unit === "month" ? duration : 0,
              14 + (p.unit === "day" ? duration : 0)
            )
          )
            .toISOString()
            .slice(0, 10),
    reason: "",
    note: "",
    actor: "",
    revokedAt: null,
    revokedBy: "",
    proof: {
      ...p,
      organization: options.organization,
      course: "信息安全培训",
      exam: "信息安全考核",
      score: 95,
      pass: 80,
      confirmed: "",
    },
  }
  async function upload(key: "seal" | "logo", file?: File) {
    if (!file) return
    try {
      setValue(
        ("design." + key) as "design.logo" | "design.seal",
        await artwork(file)
      )
      setError("")
    } catch (e) {
      setError((e as Error).message)
    }
  }
  return (
    <ProjectDialog
      open
      onOpenChange={(open) => {
        if (!open && !isSubmitting) close()
      }}
      title={initial?.id ? "编辑证书" : "创建证书"}
      size="xxl"
      allowFullscreen
      footer={
        <>
          <Button variant="outline" onClick={close}>
            取消
          </Button>
          <Button type="submit" form="certificate-form" disabled={isSubmitting}>
            {isSubmitting ? "保存中…" : "保存证书"}
          </Button>
        </>
      }
    >
      <form
        id="certificate-form"
        className="grid items-start gap-6 text-sm md:grid-cols-[minmax(290px,2fr)_3fr]"
        onSubmit={handleSubmit(
          async (data) => {
            try {
              await post("/certificates", { ...data, id: initial?.id ?? 0 })
              saved()
            } catch (e) {
              setError((e as Error).message)
            }
          },
          () =>
            setError(
              "请填写名称、标题、颁发单位、正文和有效期限，编号前缀限 1–12 位大写字母或数字。"
            )
        )}
      >
        <div className="grid min-w-0 gap-3">
          <label>
            证书名称
            <Input
              {...register("name")}
              placeholder="例如：信息安全培训合格证书"
              maxLength={60}
              required
            />
          </label>
          <label>
            证书标题
            <Input {...register("design.title")} maxLength={40} required />
          </label>
          <label>
            颁发单位
            <Input {...register("design.issuer")} maxLength={60} required />
          </label>
          <label className="grid gap-1">
            证书正文
            <textarea
              {...register("design.body")}
              maxLength={180}
              rows={3}
              required
              className={control}
            />
          </label>
          <div className="flex flex-wrap gap-1">
            {variables.map((v) => (
              <Button
                key={v}
                type="button"
                variant="secondary"
                size="sm"
                onClick={() =>
                  setValue("design.body", p.body + "【" + v + "】")
                }
              >
                {v}
              </Button>
            ))}
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <label>
              有效期限{" "}
              <select {...register("design.unit")} className={control}>
                <option value="forever">长期有效</option>
                <option value="year">年</option>
                <option value="month">个月</option>
                <option value="day">天</option>
              </select>
            </label>
            {p.unit !== "forever" && (
              <Input
                className="w-24"
                aria-label="期限数值"
                type="number"
                min="1"
                max={p.unit === "year" ? 100 : p.unit === "month" ? 1200 : 3650}
                {...register("design.duration", { valueAsNumber: true })}
              />
            )}
          </div>
          <label>
            编号前缀
            <Input {...register("design.prefix")} maxLength={12} />
          </label>
          {(["logo", "seal"] as const).map((key) => (
            <div key={key} className="flex items-end gap-1">
              <label className="min-w-0 flex-1">
                {key === "logo" ? "组织 Logo" : "印章图片"}
                <Input
                  type="file"
                  accept="image/png,image/jpeg"
                  onChange={(e) => void upload(key, e.target.files?.[0])}
                />
              </label>
              {p[key] && (
                <Button
                  type="button"
                  variant="ghost"
                  onClick={() => setValue(`design.${key}`, "")}
                >
                  移除
                </Button>
              )}
            </div>
          ))}
          <fieldset className="grid gap-2 border-t pt-2">
            <legend className="font-medium">
              自动发放 · 已选 {value.sources.length} 项
            </legend>
            <p className="text-xs text-muted-foreground">
              课程结业或独立考试通过并公布成绩后发放。历史成绩需另行补发。
            </p>
            <Input
              placeholder="筛选已发布的课程、考试"
              aria-label="筛选自动发放来源"
              value={search}
              onChange={(e) => filter(e.target.value)}
            />
            <div className="grid max-h-44 gap-1 overflow-auto">
              {options.sources?.map((o) => (
                <label
                  key={o.id}
                  hidden={!o.name.includes(search)}
                  className="py-1"
                >
                  <input
                    type="checkbox"
                    value={o.id}
                    {...register("sources")}
                  />{" "}
                  {o.name}
                </label>
              ))}
              {!options.sources?.length && "暂无可关联的课程或考试"}
            </div>
          </fieldset>
          <label>
            <input type="checkbox" {...register("enabled")} /> 启用证书
          </label>
          <label>
            <input type="checkbox" {...register("public")} />{" "}
            允许持二维码者公开查验（含历史证书，姓名脱敏）
          </label>
        </div>
        <div className="grid min-w-0 gap-4 md:sticky md:top-0">
          <div className="flex flex-wrap gap-2">
            {Object.entries(styles).map(([id, title]) => (
              <Button
                key={id}
                type="button"
                variant={p.style === id ? "default" : "outline"}
                aria-pressed={p.style === id}
                onClick={() => setValue("design.style", id)}
              >
                {title}
              </Button>
            ))}
          </div>
          <Art row={sample} />
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs text-muted-foreground">
              样例数据 · A4 横版
            </span>
            <Download row={sample} />
          </div>
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
        </div>
      </form>
    </ProjectDialog>
  )
}

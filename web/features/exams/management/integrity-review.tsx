import { ExamSubmitTypeLabels } from "@/src/generated/enums"
import { useState } from "react"
import { useForm } from "react-hook-form"
import { zodResolver } from "@hookform/resolvers/zod"
import { z } from "zod"
import { errorMessage } from "@/api/client"
import { MessageDialog } from "@/components/dialog"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import { Field, FieldLabel, FieldError } from "@/components/ui/field"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  integrityLabels,
  integritySummary,
  type ExamIntegrity,
  type IntegrityStatus,
} from "../integrity"
import { examPath, examWrite, type ExamAttempt } from "./api"

type Event = {
  kind: "leave" | "takeover" | "review"
  at: string
  position: number
  durationMillis: number | null
  actorName: string
  decision: IntegrityStatus
  note: string
}
type Detail = {
  policy: ExamIntegrity
  traceCode: string
  count: number
  totalMillis: number
  longestMillis: number
  status: IntegrityStatus | ""
  revision: number
  own: boolean
  cleared: boolean
  events: Event[]
}
const schema = z.object({
  note: z
    .string()
    .trim()
    .min(1, "请填写复核意见")
    .max(500, "复核意见最多 500 字"),
})
export const seconds = (ms: number) =>
  ms > 0 && ms < 1000 ? "不足 1 秒" : Math.floor(ms / 1000) + " 秒"
function timestamp(at: string) {
  return new Date(at).toLocaleString("sv-SE")
}
function eventLabel(event: Event, policy: ExamIntegrity) {
  if (event.kind === "review")
    return `${event.actorName} · ${integrityLabels[event.decision]}　${event.note}`
  if (event.kind === "takeover") return "切换作答窗口"
  const prefix = `第 ${event.position} 题 · `
  if (event.durationMillis === null) return prefix + "离开记录不完整，不计次"
  const end = new Date(Date.parse(event.at) + event.durationMillis)
  const counted =
    policy.switching && event.durationMillis >= policy.switching.seconds * 1000
  return (
    prefix +
    `${end.toLocaleTimeString("sv-SE")} 返回 · ${seconds(event.durationMillis)} · ${counted ? "已计次" : "未满阈值"}`
  )
}
export function IntegrityReview({
  record,
  canDecide,
  close,
  onSaved,
}: {
  record: ExamAttempt & { examId: string; name: string; title: string }
  canDecide: boolean
  close: () => void
  onSaved: () => void
}) {
  const path = `/${record.examId}/attempts/${record.id}/integrity`
  const { data, error, reload } = useResource<Detail>(examPath + path)
  const [discard, setDiscard] = useState(false)
  const {
    register,
    handleSubmit,
    setError,
    reset,
    formState: { isSubmitting, errors, isDirty },
  } = useForm({ resolver: zodResolver(schema), defaultValues: { note: "" } })
  const decide = (decision: "completed" | "follow_up") =>
    handleSubmit(async ({ note }) => {
      if (!data) return
      try {
        await examWrite(path, { note, decision, revision: data.revision })
        reset()
        onSaved()
        reload()
      } catch (reason) {
        setError("root", { message: errorMessage(reason, "复核失败，请重试") })
      }
    })
  return (
    <ProjectDialog
      open
      size="lg"
      title="作答记录"
      description={`${record.name} · ${record.title} · 第 ${record.attemptNo} 次考试`}
      onOpenChange={(open) => {
        if (open || isSubmitting) return
        if (isDirty) setDiscard(true)
        else close()
      }}
    >
      {error ? (
        <ReadError error={error} retry={reload} />
      ) : !data ? (
        <p role="status">正在加载记录…</p>
      ) : (
        <div className="grid gap-4 text-sm">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span>
              作答编号　<span className="font-mono">{data.traceCode}</span>
            </span>
            <span className="font-medium">
              {data.status
                ? integrityLabels[data.status]
                : data.policy.switching
                  ? "未达阈值"
                  : "未启用切屏检测"}
            </span>
          </div>
          <p className="leading-6 text-muted-foreground">
            {integritySummary(data.policy)}
          </p>
          {data.policy.switching && (
            <dl className="grid grid-cols-3 gap-2 rounded-md bg-muted px-4 py-3">
              {[
                ["有效切屏", data.count + " 次"],
                ["累计离开", seconds(data.totalMillis)],
                ["最长离开", seconds(data.longestMillis)],
              ].map(([k, v]) => (
                <div key={k}>
                  <dt className="text-xs text-muted-foreground">{k}</dt>
                  <dd className="mt-1 font-semibold tabular-nums">{v}</dd>
                </div>
              ))}
            </dl>
          )}
          {data.cleared && <p>原始作答事件明细已清理。</p>}
          <ol className="grid gap-3 border-l pl-4">
            {[
              { at: record.startedAt, label: "开始考试" },
              ...data.events.map((e) => ({
                at: e.at,
                label: eventLabel(e, data.policy),
              })),
              {
                at: record.submittedAt!,
                label: record.submitType
                  ? ExamSubmitTypeLabels[record.submitType]
                  : "交卷",
              },
            ]
              .sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
              .map(({ at, label }, i) => (
                <li className="grid gap-1 sm:grid-cols-[10rem_1fr]" key={i}>
                  <time className="text-xs leading-5 text-muted-foreground tabular-nums">
                    {timestamp(at)}
                  </time>
                  <span className="wrap-anywhere whitespace-pre-wrap">
                    {label}
                  </span>
                </li>
              ))}
          </ol>
          {canDecide &&
            !data.own &&
            data.status &&
            data.status !== "completed" && (
              <div className="grid gap-3 border-t pt-4">
                <Field data-invalid={!!errors.note}>
                  <FieldLabel htmlFor="integrity-note">复核意见</FieldLabel>
                  <Textarea
                    id="integrity-note"
                    aria-invalid={!!errors.note}
                    aria-describedby="review-error"
                    disabled={isSubmitting}
                    maxLength={500}
                    placeholder="填写核实结果或需跟进的事项，仅管理端可见"
                    {...register("note")}
                  />
                  <FieldError id="review-error">
                    {errors.note?.message ?? errors.root?.message}
                  </FieldError>
                </Field>
                <div className="flex flex-wrap items-center justify-end gap-2">
                  <span className="mr-auto text-xs text-muted-foreground">
                    复核不改变成绩与考试次数
                  </span>
                  <Button
                    variant="outline"
                    disabled={isSubmitting}
                    onClick={decide("follow_up")}
                  >
                    标记需跟进
                  </Button>
                  <Button disabled={isSubmitting} onClick={decide("completed")}>
                    {isSubmitting ? "正在保存…" : "完成复核"}
                  </Button>
                </div>
              </div>
            )}
        </div>
      )}
      {discard && (
        <MessageDialog
          title="放弃复核意见？"
          content="关闭后将丢失尚未保存的意见。"
          type="warning"
          confirmText="放弃修改"
          onCancel={() => setDiscard(false)}
          onConfirm={close}
        />
      )}
    </ProjectDialog>
  )
}

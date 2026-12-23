"use client"

import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { ProjectDialog } from "@/components/project-dialog"
import { QuestionKindLabels } from "@/src/generated/enums"
import type { Question } from "@/features/exams/api"
import {
  practiceStatus,
  practiceStatusMeta,
  useAudienceSources,
  type AudienceSources,
  type PracticeStatus,
} from "./api"
import { deadline, type Audience, type Detail } from "./types"

export function AudienceSummary({
  audience,
  sources,
  variant = "badge",
}: {
  audience?: Audience
  sources?: AudienceSources
  variant?: "badge" | "text"
}) {
  if (audience?.all)
    return variant === "text" ? <span>所有用户</span> : <Badge>所有用户</Badge>
  if (!audience || (!audience.users.length && !audience.departments.length))
    return <span>暂未配置参与范围</span>
  const departments = new Map(
    sources?.departments.map(({ id, name }) => [id, name])
  )
  const people = new Map(sources?.people.map(({ id, name }) => [id, name]))
  const departmentName = (id: number) => departments.get(id) ?? `部门 #${id}`
  const personName = (id: string) => people.get(id) ?? `人员 ${id.slice(0, 8)}`

  if (variant === "text") {
    return (
      <span className="flex flex-col gap-1">
        {!!audience.users.length && (
          <span>{audience.users.map(personName).join("、")}</span>
        )}
        {!!audience.departments.length && (
          <span>{audience.departments.map(departmentName).join("、")}</span>
        )}
      </span>
    )
  }

  return (
    <span className="flex flex-wrap gap-1">
      {audience.departments.map((id) => (
        <Badge variant="secondary" key={`department-${id}`}>
          {departmentName(id)}
        </Badge>
      ))}
      {audience.users.map((id) => (
        <Badge variant="secondary" key={`person-${id}`}>
          {personName(id)}
        </Badge>
      ))}
    </span>
  )
}

export function PracticeSheet({
  title,
  description,
  allowStudy,
  deadlineAt,
  status,
  audience,
  sources,
  items,
}: {
  title: string
  description?: string
  allowStudy: boolean
  deadlineAt: string | null
  status?: PracticeStatus
  audience?: Audience
  sources?: AudienceSources
  items: Question[]
}) {
  return (
    <article className="workspace-panel mx-auto flex max-w-4xl flex-col gap-4">
      <header className="grid gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-base font-semibold wrap-anywhere">
            {title || "未命名练习"}
          </h2>
          {status && (
            <Badge variant="secondary">
              {practiceStatusMeta[status].label}
            </Badge>
          )}
        </div>
        {description && (
          <p className="wrap-anywhere whitespace-pre-wrap">{description}</p>
        )}
        <dl className="flex flex-wrap gap-x-6 gap-y-3 border-t pt-3 [&_dd]:mt-1 [&_dd]:font-medium">
          <div>
            <dt className="text-muted-foreground">题数</dt>
            <dd>{items.length} 题</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">截止时间</dt>
            <dd>{deadline(deadlineAt)}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">背题模式</dt>
            <dd>{allowStudy ? "允许" : "关闭"}</dd>
          </div>
          <div>
            <dt className="text-muted-foreground">参与范围</dt>
            <dd>
              <AudienceSummary audience={audience} sources={sources} />
            </dd>
          </div>
        </dl>
      </header>
      {items.length ? (
        <ol className="grid gap-4">
          {items.map((question, index) => (
            <li
              key={question.id}
              className="grid gap-2 border-t pt-4 wrap-anywhere"
            >
              <div className="flex items-center gap-2">
                <span className="font-medium">第 {index + 1} 题</span>
                <Badge variant="outline">
                  {QuestionKindLabels[question.kind]}
                </Badge>
              </div>
              <QuestionHTML html={question.stem} />
              <BlankAnswers
                ids={question.blankIds}
                settings={question.answerKey?.blanks}
              />
              {!!question.options?.length && (
                <ol type="A" className="list-[upper-alpha] pl-5">
                  {question.options.map((option) => (
                    <li key={option.id}>
                      <QuestionHTML html={option.content} />{" "}
                      {question.answerKey?.optionIds?.includes(option.id) && (
                        <Badge variant="secondary">正确答案</Badge>
                      )}
                    </li>
                  ))}
                </ol>
              )}
              {question.answerKey?.reference && (
                <div>
                  <h3 className="text-sm font-medium">参考答案</h3>
                  <QuestionHTML html={question.answerKey?.reference} />
                </div>
              )}
              {question.explanation && (
                <div className="whitespace-pre-wrap text-muted-foreground">
                  解析：
                  <QuestionHTML html={question.explanation} />
                </div>
              )}
            </li>
          ))}
        </ol>
      ) : (
        <p className="text-muted-foreground">暂未选择题目</p>
      )}
    </article>
  )
}

export function PracticeDetails({
  detail,
  onClose,
  onInvite,
  onRoster,
}: {
  detail: Detail
  onClose: () => void
  onInvite: () => void
  onRoster: () => void
}) {
  const { sources } = useAudienceSources()
  const status = practiceStatus(detail)
  return (
    <ProjectDialog
      title="练习详情"
      bodyClassName="workspace-canvas"
      open
      allowFullscreen
      defaultFullscreen
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
      footer={
        <>
          <Button variant="outline" onClick={onClose}>
            关闭
          </Button>
          <Button variant="outline" onClick={onRoster}>
            参与情况
          </Button>
          {status !== "expired" && <Button onClick={onInvite}>补邀人员</Button>}
        </>
      }
    >
      <PracticeSheet {...detail} status={status} sources={sources} />
    </ProjectDialog>
  )
}

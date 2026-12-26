import { DashboardFields } from "@/components/dashboard-content"
import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import { ArrowLeft } from "lucide-react"
import {
  ProgressLine,
  useGradingRefresh,
  PaperProgress,
} from "@/components/grading-progress"
import { useState } from "react"
import { DashboardListPage } from "@/components/dashboard/list/dashboard-list-page"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ProjectDialog } from "@/components/project-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { hasObjectiveKey } from "@/api/questions"
import { EssayReviewContent } from "./review-paper"
import { QuestionContent } from "@/features/exams/question-rows"
import { Search } from "@/features/exams/shared"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import {
  ExamAttemptStatusLabels,
  ExamRuleTypeLabels,
  ExamSubmitTypeLabels,
  QuestionKindLabels,
} from "@/src/generated/enums"
import {
  examDate,
  examGroupScore,
  examPath,
  phaseLabels,
  type ExamAttemptDetail,
  type ExamDetail,
  type ExamMember,
  type ExamRoster,
} from "./api"
import { paperScore, useSelectedPaper } from "./paper-picker"
import { ExamSelect } from "./controls"

import { integritySummary } from "../integrity"
export function ExamOverview({
  id,
  results,
}: {
  id: string
  results?: () => void
}) {
  const detail = useResource<ExamDetail>(`${examPath}/${id}`)
  const value = detail.data
  const draft = value?.phase === "draft" ? value.rule : undefined
  const { resource, outdated, paper } = useSelectedPaper(draft?.config)
  const config = value?.rule.config
  function paperDescription() {
    if (outdated) return "试卷版本已更新，请重新选择"
    if (paper) return `${paper.name} · 第 ${paper.versionNo} 版`
    if (config?.paperTitle)
      return `${config.paperTitle} · 第 ${config.paperVersionNo} 版`
    return resource.loading ? "加载中…" : "无法读取试卷"
  }
  const groups = draft?.config.groups
  let total = value?.totalScore
  if (paper) total = paperScore(paper, draft?.aiGrading)
  if (
    groups?.length &&
    groups.every(
      (g) => g.questionCount && (g.pointsPerQuestion || draft?.aiGrading)
    )
  ) {
    total = examGroupScore(groups)
  }
  return (
    <div className="grid gap-4">
      {detail.error ? (
        <ReadError error={detail.error} retry={detail.reload} />
      ) : value ? (
        <>
          {resource.error && (
            <ReadError error={resource.error} retry={resource.reload} />
          )}
          <DashboardFields
            rows={[
              ["考试阶段", phaseLabels[value.phase]],
              ["防作弊设置", integritySummary(value.integrity)],
              ...(value.phase !== "draft" && !value.enabled
                ? [["启用状态", "停用"] as [string, string]]
                : []),
              ...(value.description
                ? [["考试说明", value.description] as [string, string]]
                : []),
              [
                "开放时段",
                `${examDate(value.startAt)} 至 ${examDate(value.endAt)}`,
              ],
              [
                "时限和次数",
                `每次 ${(value.durationSeconds ?? 0) / 60} 分钟 · 每人 ${value.maxAttempts} 次`,
              ],
              [
                "参与范围",
                value.audience.all
                  ? "本组织全员"
                  : `指定 ${value.audience.departments.length} 个部门、${value.audience.users.length} 位用户`,
              ],
              ...(value.phase !== "draft"
                ? [
                    [
                      "发布名单",
                      `应考 ${value.counts?.participants ?? 0} 人`,
                    ] as [string, string],
                  ]
                : []),
              [
                "出题方式",
                value.ruleType ? ExamRuleTypeLabels[value.ruleType] : "—",
              ],
              ...(config?.paperId
                ? [["指定试卷", paperDescription()] as [string, string]]
                : []),
              ...(value.rule.config.groups ?? []).map(
                (group, index): [string, string] => [
                  `抽题组 ${index + 1}`,
                  [
                    group.questionKind
                      ? QuestionKindLabels[group.questionKind]
                      : "不限题型",
                    group.knowledgePointName,
                    `${group.questionCount} 题 ${group.pointsPerQuestion ? `× ${group.pointsPerQuestion} 分` : "· 只判对错"}`,
                  ]
                    .filter(Boolean)
                    .join(" · "),
                ]
              ),
              [
                "满分和及格线",
                total === 0
                  ? "只判对错"
                  : [
                      total == null ? "满分待确定" : `满分 ${total} 分`,
                      value.passScore
                        ? `及格 ${value.passScore} 分`
                        : "未设置及格线",
                    ].join(" · "),
              ],
            ]}
          />
          {results && (
            <Button variant="link" className="w-fit px-0" onClick={results}>
              查看成绩
            </Button>
          )}
        </>
      ) : (
        <p role="status" className="text-muted-foreground">
          正在加载…
        </p>
      )}
    </div>
  )
}

const statusOptions = {
  any: "全部参考状态",
  not_started: "未参加",
  in_progress: "作答中",
  submitted: "已交卷",
}

export function ExamResults({ id }: { id: string }) {
  const [keyword, setKeyword] = useState("")
  const [status, setStatus] = useState<keyof typeof statusOptions>("any")
  const [filter, setFilter] = useState("")
  const [member, setMember] = useState<ExamMember>()
  const [attemptID, setAttemptID] = useState<string>()
  const list = useDashboardPagedList<ExamMember, ExamRoster>(
    `${examPath}/${id}/roster?${filter}`
  )

  const counts = list.data?.grading
  useGradingRefresh(!!counts?.running && !attemptID, list.reload)
  if (attemptID)
    return (
      <AttemptDetail
        id={id}
        attemptID={attemptID}
        close={() => setAttemptID(undefined)}
      />
    )

  function search() {
    const query = new URLSearchParams()
    if (keyword.trim()) query.set("keyword", keyword.trim())
    if (status !== "any") query.set("status", status)
    const value = String(query)
    if (value === filter) {
      if (list.page === 1) list.reload()
      else list.setPage(1)
    } else setFilter(value)
  }

  return (
    <div className="grid min-w-0 gap-4">
      {list.data && (
        <dl className="workspace-stats grid grid-cols-3">
          {(
            [
              ["应考人数", list.data.participants],
              ["参考人数", list.data.started],
              ["已交卷人数", list.data.submitted],
            ] as const
          ).map(([label, count]) => (
            <div key={label}>
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="text-xl font-semibold">{count}</dd>
            </div>
          ))}
        </dl>
      )}
      {counts && counts.running > 0 && (
        <ProgressLine
          unit="份"
          done={counts.done}
          total={counts.done + counts.running + counts.manual}
          manual={counts.manual}
        />
      )}
      <DashboardListPage
        list={list}
        emptyText={filter ? "没有符合条件的学员" : "暂无应考学员"}
        rowKey={(item) => item.userId}
        filters={
          <form
            className="flex flex-wrap gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              search()
            }}
          >
            <Search
              label="搜索姓名或账号"
              value={keyword}
              onChange={setKeyword}
            />
            <ExamSelect
              label="参考状态"
              value={status}
              options={statusOptions}
              change={setStatus}
            />
            <Button type="submit" disabled={list.loading}>
              查询
            </Button>
          </form>
        }
        columns={[
          { key: "name", label: "姓名", render: (row) => row.name },
          {
            key: "department",
            label: "发布时部门",
            render: (row) => row.departmentName ?? "—",
          },
          {
            key: "status",
            label: "参考状态",
            render: (row) => (
              <Badge variant="secondary">{statusOptions[row.status]}</Badge>
            ),
          },
          {
            key: "attempts",
            label: "已考次数",
            render: (row) => row.attempts.length,
          },
          {
            key: "grade",
            label: list.data?.totalScore === 0 ? "阅卷情况" : "最高分",
            render: (row) => {
              const pending = row.attempts.filter(
                (attempt) => attempt.pendingReview
              ).length
              return (
                <div>
                  {list.data?.totalScore === 0 && row.attempts.length
                    ? `${row.attempts.filter((a) => a.gradingState === "done").length} 次已阅卷`
                    : row.highestScore == null
                      ? "—"
                      : `${row.highestScore} / ${list.data?.totalScore ?? "—"}`}
                  {pending > 0 && (
                    <p className="text-xs text-muted-foreground">
                      {pending} 次待阅卷
                    </p>
                  )}
                </div>
              )
            },
          },
          {
            key: "passed",
            label: "通过结果",
            render: (row) =>
              row.passed == null ? "—" : row.passed ? "通过" : "未通过",
          },
          {
            key: "actions",
            label: "操作",
            render: (row) =>
              row.attempts.length ? (
                <Button
                  variant="link"
                  size="sm"
                  onClick={() => {
                    if (row.attempts.length === 1)
                      setAttemptID(row.attempts[0].id)
                    else setMember(row)
                  }}
                >
                  {row.attempts.length === 1 && row.status === "submitted"
                    ? "查看答卷"
                    : "查看记录"}
                </Button>
              ) : (
                "—"
              ),
          },
        ]}
      />
      {member && (
        <ProjectDialog
          open
          title={`${member.name}的考试记录`}
          onOpenChange={(open) => {
            if (!open) setMember(undefined)
          }}
        >
          <div className="grid gap-2">
            {member.attempts.map((row) => (
              <div
                key={row.id}
                className="flex flex-wrap items-center justify-between gap-2 border-b pb-2 last:border-0"
              >
                <span>
                  第 {row.attemptNo} 次 · {ExamAttemptStatusLabels[row.status]}
                  {row.gradingState === "running"
                    ? " · AI 阅卷中"
                    : row.gradingState === "done" && row.score == null
                      ? " · 已阅卷"
                      : row.pendingReview
                        ? " · 待阅卷"
                        : row.score == null
                          ? ""
                          : ` · ${row.score} 分`}
                </span>
                <Button
                  variant="link"
                  size="sm"
                  onClick={() => {
                    setMember(undefined)
                    setAttemptID(row.id)
                  }}
                >
                  查看答卷
                </Button>
              </div>
            ))}
          </div>
        </ProjectDialog>
      )}
    </div>
  )
}

function AttemptDetail({
  id,
  attemptID,
  close,
}: {
  id: string
  attemptID: string
  close: () => void
}) {
  const detail = useResource<ExamAttemptDetail>(
    `${examPath}/${id}/attempts/${attemptID}`
  )
  const row = detail.data
  useGradingRefresh(row?.gradingState === "running", detail.reload)
  return (
    <div className="grid min-w-0 gap-4">
      <Button variant="link" className="w-fit px-0" onClick={close}>
        <ArrowLeft data-icon="inline-start" />
        返回考试成绩
      </Button>
      {detail.error ? (
        <ReadError error={detail.error} retry={detail.reload} />
      ) : row ? (
        <>
          <header className="flex flex-wrap items-start justify-between gap-3">
            <div className="grid gap-2">
              <div className="flex items-center gap-2">
                <h2 className="text-lg font-semibold">{row.name}的答卷</h2>
                <Badge variant="secondary">
                  {ExamAttemptStatusLabels[row.status]}
                </Badge>
              </div>
              <p className="text-sm text-muted-foreground">
                {row.title} · 第 {row.attemptNo} 次考试
              </p>
            </div>
            <div className="grid gap-1 text-right">
              <p className="text-xl font-semibold">
                {row.gradingState === "running"
                  ? "AI 阅卷中"
                  : row.pendingReview
                    ? "待阅卷"
                    : row.totalScore === 0
                      ? "已阅卷"
                      : `${row.score ?? "—"} / ${row.totalScore} 分`}
              </p>
              <p className="text-sm text-muted-foreground">
                {row.passed == null ? "" : row.passed ? "通过 · " : "未通过 · "}
                {row.submittedAt
                  ? `${examDate(row.submittedAt)} ${row.submitType ? ExamSubmitTypeLabels[row.submitType] : "交卷"}`
                  : `${examDate(row.startedAt)} 开考`}
              </p>
            </div>
          </header>
          {row.gradingState === "running" && (
            <PaperProgress items={row.items} />
          )}
          <h2 className="text-base font-semibold">逐题作答</h2>
          {row.items.map((item) => (
            <AttemptQuestion key={item.id} item={item} rule={row.rule} />
          ))}
        </>
      ) : (
        <p role="status" className="text-muted-foreground">
          正在加载…
        </p>
      )}
    </div>
  )
}

export function questionSource(
  item: ExamAttemptDetail["items"][number],
  rule: ExamAttemptDetail["rule"]
) {
  const group = rule.config.groups?.findIndex(
    (value) => value.id === item.ruleGroupId
  )
  return item.paperItemPosition != null
    ? `${rule.config.paperTitle} · 第 ${rule.config.paperVersionNo} 版 · 第 ${item.paperItemPosition} 题`
    : `${group != null && group >= 0 ? `抽题组 ${group + 1} · ` : ""}题库题 #${item.questionId}`
}

export function AttemptQuestion({
  item,
  rule,
}: {
  item: ExamAttemptDetail["items"][number]
  rule: ExamAttemptDetail["rule"]
}) {
  const labels = (ids: number[], empty: string) => {
    const selected = item.content.options.filter((option) =>
      ids.includes(option.id)
    )
    return selected.length
      ? selected.map((option) => (
          <QuestionHTML key={option.id} html={option.content} />
        ))
      : empty
  }
  return (
    <Card>
      <CardHeader className="flex flex-wrap items-center justify-between gap-2">
        <CardTitle>
          {item.position}. {QuestionKindLabels[item.content.kind]} ·{" "}
          {item.points ? `${item.points} 分` : "只判对错"}
        </CardTitle>
        {item.gradingStage && (
          <Badge variant="secondary">{item.gradingStage}</Badge>
        )}
        {item.awardedPoints != null && (
          <Badge variant="secondary">得 {item.awardedPoints} 分</Badge>
        )}
      </CardHeader>
      <CardContent className="grid gap-3">
        <QuestionContent
          stem={item.content.stem}
          options={item.content.options}
        />
        {item.content.kind === "essay" && <EssayReviewContent item={item} />}
        {item.reviewReason && <p>{item.reviewReason}</p>}
        {item.content.kind !== "essay" && item.reviewComment && (
          <p>{item.reviewComment}</p>
        )}
        {item.correct != null && !item.points && (
          <Badge>{item.correct ? "正确" : "错误"}</Badge>
        )}
        {!rule.aiGrading &&
          item.content.kind !== "essay" &&
          !hasObjectiveKey(item.content) && (
            <p className="text-xs text-muted-foreground">
              未设完整答案，作答即得满分，未答得 0 分。
            </p>
          )}
        <BlankAnswers
          ids={item.content.blankIds}
          settings={item.content.answerKey?.blanks}
          responses={item.answer?.blanks ?? {}}
          graded={item.awardedPoints !== null && hasObjectiveKey(item.content)}
        />
        <DashboardFields
          rows={[
            ...(item.content.kind !== "essay" && !item.content.blankIds?.length
              ? ([
                  ["学员答案", labels(item.answer?.optionIds ?? [], "未答")],
                  [
                    "标准答案",
                    labels(item.content.answerKey?.optionIds ?? [], "—"),
                  ],
                ] as [string, React.ReactNode][])
              : []),
            ...(item.content.explanation
              ? [
                  [
                    "解析",
                    <QuestionHTML
                      key="explanation"
                      html={item.content.explanation}
                    />,
                  ] as [string, React.ReactNode],
                ]
              : []),
            ["题目来源", questionSource(item, rule)],
          ]}
        />
      </CardContent>
    </Card>
  )
}

import { useState } from "react"
import { ArrowDown, ArrowUp, Plus } from "lucide-react"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { TreeSelect } from "@/components/tree-select"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Switch } from "@/components/ui/switch"
import { Checkbox } from "@/components/ui/checkbox"
import { FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { type KnowledgePoint } from "@/features/exams/api"
import { pointOptions } from "@/features/exams/shared"
import { AudiencePicker } from "@/features/practices/audience"
import type { useAudienceSources } from "@/features/practices/api"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import {
  ExamRuleType,
  QuestionKindLabels,
  type QuestionKind,
} from "@/src/generated/enums"
import {
  examPath,
  type ExamAudience,
  type ExamGroup,
  type ExamPaperOption,
  type ExamRule,
  type ExamRuleCheck,
} from "./api"
import { ExamSelect } from "./controls"
import { PaperPicker, PaperPreview, paperScore } from "./paper-picker"

export function ExamChoice({
  title,
  hint,
  name,
  selected,
  disabled,
  change,
}: {
  title: string
  hint: string
  name: string
  selected: boolean
  disabled?: boolean
  change: () => void
}) {
  return (
    <label
      className={cn(
        "flex min-w-0 items-start gap-3 rounded-md border p-3 text-sm",
        !disabled && "cursor-pointer hover:bg-muted/50",
        selected && "border-primary bg-primary/10"
      )}
    >
      <input
        type="radio"
        name={name}
        checked={selected}
        onChange={change}
        disabled={disabled}
        className="mt-1 accent-primary"
      />
      <span className="grid gap-1">
        <span className="font-medium">{title}</span>
        <span className="text-muted-foreground">{hint}</span>
      </span>
    </label>
  )
}

export function ExamAudienceStep({
  audience,
  change,
  count,
  source,
  disabled,
}: {
  audience: ExamAudience
  change: (value: ExamAudience) => void
  count: number | undefined
  source: ReturnType<typeof useAudienceSources>
  disabled: boolean
}) {
  const [picker, setPicker] = useState(false)
  return (
    <Card>
      <CardHeader>
        <CardTitle>参与范围</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-4">
        <FieldGroup className="grid gap-3 sm:grid-cols-2">
          <ExamChoice
            name="exam-audience"
            title="本单位全员"
            hint="本单位当前启用的用户"
            selected={audience.all}
            disabled={disabled}
            change={() => change({ ...audience, all: true })}
          />
          <ExamChoice
            name="exam-audience"
            title="指定部门或用户"
            hint="可同时按部门和用户选择"
            selected={!audience.all}
            disabled={disabled}
            change={() => change({ ...audience, all: false })}
          />
        </FieldGroup>
        <div className="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
          <p className="text-sm text-muted-foreground">
            预计应考{" "}
            <strong className="font-semibold text-foreground">
              {count == null ? "—" : `${count} 人`}
            </strong>
          </p>
          {!audience.all && (
            <Button
              variant="outline"
              type="button"
              disabled={disabled || !source.sources}
              onClick={() => setPicker(true)}
            >
              选择参与对象
            </Button>
          )}
        </div>
        {!audience.all && (
          <>
            {source.error && (
              <ReadError error={source.error} retry={source.reload} />
            )}
            {!source.sources && !source.error && (
              <p className="text-sm text-muted-foreground">
                正在加载人员和部门…
              </p>
            )}
            {audience.departments.length > 0 && (
              <>
                <div className="flex flex-wrap items-center gap-2">
                  <span className="text-sm">部门</span>
                  {audience.departments.map((id) => (
                    <Badge variant="secondary" key={id}>
                      {source.sources?.departments.find(
                        (item) => item.id === id
                      )?.name ?? `部门 #${id}`}
                      {audience.includeDescendants ? "（含下级）" : ""}
                    </Badge>
                  ))}
                </div>
              </>
            )}
            {audience.users.length > 0 && (
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm">用户</span>
                {audience.users.map((id) => (
                  <Badge variant="secondary" key={id}>
                    {source.sources?.people.find((item) => item.id === id)
                      ?.name ?? `用户 ${id.slice(0, 8)}`}
                  </Badge>
                ))}
              </div>
            )}
          </>
        )}
        <p className="text-sm text-muted-foreground">
          {audience.all
            ? "最终名单在发布时按本单位启用用户确认。"
            : "重复命中的用户只计一次，最终名单在发布时确认。"}
        </p>
      </CardContent>
      {picker && source.sources && (
        <AudiencePicker
          audience={audience}
          sources={source.sources}
          searchAccounts
          includeDescendants={audience.includeDescendants}
          close={() => setPicker(false)}
          confirm={(next, includeDescendants) => {
            change({
              ...audience,
              ...next,
              includeDescendants:
                includeDescendants ?? audience.includeDescendants,
            })
            setPicker(false)
          }}
        />
      )}
    </Card>
  )
}

function FixedRule({
  rule,
  change,
  disabled,
}: {
  rule: ExamRule
  change: (rule: ExamRule) => void
  disabled: boolean
}) {
  const [picker, setPicker] = useState(false)
  const [preview, setPreview] = useState(false)
  const config = rule.config
  const resource = useResource<ExamPaperOption>(
    config.paperId ? `${examPath}/papers/${config.paperId}` : ""
  )
  const isCurrentVersion =
    !config.paperVersionId || config.paperVersionId === resource.data?.versionId
  const paper = isCurrentVersion ? resource.data : undefined
  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>指定试卷</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={disabled}
              onClick={() => setPicker(true)}
            >
              {config.paperTitle ??
                paper?.name ??
                (config.paperId ? `试卷 #${config.paperId}` : "选择试卷")}
            </Button>
            {config.paperId && (
              <Button
                type="button"
                variant="ghost"
                disabled={disabled}
                onClick={() => setPicker(true)}
              >
                更换试卷
              </Button>
            )}
          </div>
          {resource.error && (
            <ReadError error={resource.error} retry={resource.reload} />
          )}
          {resource.data && !isCurrentVersion && (
            <Alert variant="destructive">
              <AlertDescription>试卷版本已更新，请重新选择。</AlertDescription>
            </Alert>
          )}
          {paper && (
            <div className="flex flex-wrap items-center justify-between gap-4 border-t pt-4 text-sm">
              <dl className="flex flex-wrap gap-6 sm:gap-12">
                <div>
                  <dt className="text-muted-foreground">已发布版本</dt>
                  <dd>第 {paper.versionNo} 版</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">题数</dt>
                  <dd>{paper.items.length} 题</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">满分</dt>
                  <dd>
                    {paperScore(paper, rule.aiGrading)
                      ? `${paperScore(paper, rule.aiGrading)} 分`
                      : "只判对错"}
                  </dd>
                </div>
              </dl>
              <Button
                type="button"
                variant="outline"
                disabled={disabled}
                onClick={() => setPreview(true)}
              >
                预览试卷
              </Button>
            </div>
          )}
        </CardContent>
      </Card>
      {picker && (
        <PaperPicker
          aiGrading={rule.aiGrading}
          selected={config.paperId}
          close={() => setPicker(false)}
          confirm={(paper) => {
            change({
              ...rule,
              config: {
                paperId: paper.id,
                paperTitle: paper.name,
                paperVersionId: paper.versionId,
                paperVersionNo: paper.versionNo,
              },
            })
            setPicker(false)
          }}
        />
      )}
      {preview && paper && (
        <PaperPreview
          aiGrading={rule.aiGrading}
          paper={paper}
          close={() => setPreview(false)}
        />
      )}
    </>
  )
}

const kinds = { any: "不限题型", ...QuestionKindLabels }

function RuleGroups({
  aiGrading,
  groups,
  change,
  check,
  checkRule,
  disabled,
}: {
  aiGrading?: boolean
  groups: ExamGroup[]
  change: (groups: ExamGroup[]) => void
  check?: ExamRuleCheck
  checkRule: () => void
  disabled: boolean
}) {
  const points = useResource<KnowledgePoint[]>(`${examPath}/knowledge-points`)
  const options = pointOptions(points.data ?? [])
  function update(index: number, part: Partial<ExamGroup>) {
    change(
      groups.map((group, i) => (i === index ? { ...group, ...part } : group))
    )
  }
  function move(index: number, offset: number) {
    const next = [...groups]
    const [row] = next.splice(index, 1)
    next.splice(index + offset, 0, row)
    change(next)
  }
  const questionCount = groups.reduce(
    (sum, group) => sum + group.questionCount,
    0
  )
  const totalScore = groups.reduce(
    (sum, group) => sum + group.questionCount * group.pointsPerQuestion,
    0
  )
  return (
    <Card>
      <CardHeader className="flex flex-wrap items-center justify-between gap-2">
        <CardTitle>抽题规则</CardTitle>
        <Button
          type="button"
          variant="outline"
          disabled={disabled || groups.length >= 1000}
          onClick={() =>
            change([
              ...groups,
              {
                id: Math.max(0, ...groups.map((group) => group.id)) + 1,
                includeDescendants: false,
                questionCount: 1,
                pointsPerQuestion: 1,
              },
            ])
          }
        >
          <Plus data-icon="inline-start" />
          添加抽题组
        </Button>
      </CardHeader>
      <CardContent className="grid gap-4">
        {points.error && (
          <ReadError error={points.error} retry={points.reload} />
        )}
        <Table>
          <TableHeader>
            <TableRow>
              {[
                "顺序",
                "题型",
                "知识点",
                "题数",
                "每题分值",
                "小计",
                "候选题",
                "操作",
              ].map((title) => (
                <TableHead key={title}>{title}</TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {groups.map((group, index) => (
              <TableRow key={group.id}>
                <TableCell>
                  <div className="flex gap-1">
                    <Button
                      type="button"
                      size="icon-xs"
                      variant="ghost"
                      disabled={disabled || index === 0}
                      aria-label={`上移第 ${index + 1} 组`}
                      onClick={() => move(index, -1)}
                    >
                      <ArrowUp />
                    </Button>
                    <Button
                      type="button"
                      size="icon-xs"
                      variant="ghost"
                      disabled={disabled || index === groups.length - 1}
                      aria-label={`下移第 ${index + 1} 组`}
                      onClick={() => move(index, 1)}
                    >
                      <ArrowDown />
                    </Button>
                  </div>
                </TableCell>
                <TableCell>
                  <ExamSelect
                    value={group.questionKind ?? "any"}
                    options={kinds}
                    label={`第 ${index + 1} 组题型`}
                    disabled={disabled}
                    change={(value) =>
                      update(index, {
                        questionKind:
                          value === "any" ? undefined : (value as QuestionKind),
                      })
                    }
                  />
                </TableCell>
                <TableCell>
                  <div className="grid min-w-40 gap-2">
                    <TreeSelect
                      options={options}
                      value={
                        group.knowledgePointId
                          ? String(group.knowledgePointId)
                          : ""
                      }
                      onChange={(value) =>
                        update(index, {
                          knowledgePointId: Number(value) || undefined,
                          includeDescendants:
                            Boolean(value) && group.includeDescendants,
                        })
                      }
                      placeholder="选择知识点"
                      searchPlaceholder="搜索知识点"
                      emptyText="暂无知识点"
                      disabled={disabled || points.loading}
                    />
                    {group.knowledgePointId && (
                      <div className="flex flex-wrap items-center gap-2">
                        <Checkbox
                          id={`exam-group-descendants-${group.id}`}
                          checked={group.includeDescendants}
                          disabled={disabled}
                          onCheckedChange={(value) =>
                            update(index, {
                              includeDescendants: value === true,
                            })
                          }
                        />
                        <FieldLabel
                          htmlFor={`exam-group-descendants-${group.id}`}
                        >
                          含下级
                        </FieldLabel>
                        <Button
                          type="button"
                          variant="link"
                          size="xs"
                          disabled={disabled}
                          onClick={() =>
                            update(index, {
                              knowledgePointId: undefined,
                              includeDescendants: false,
                            })
                          }
                        >
                          清空
                        </Button>
                      </div>
                    )}
                  </div>
                </TableCell>
                <TableCell>
                  <Input
                    className="min-w-18"
                    type="number"
                    min={1}
                    max={1000}
                    aria-label={`第 ${index + 1} 组题数`}
                    disabled={disabled}
                    value={group.questionCount || ""}
                    onChange={(e) =>
                      update(index, { questionCount: Number(e.target.value) })
                    }
                  />
                </TableCell>
                <TableCell>
                  <Input
                    className="min-w-18"
                    type="number"
                    min={1}
                    max={100000}
                    aria-label={`第 ${index + 1} 组每题分值`}
                    disabled={disabled}
                    placeholder={aiGrading ? "不计分" : undefined}
                    value={group.pointsPerQuestion || ""}
                    onChange={(e) =>
                      update(index, {
                        pointsPerQuestion: Number(e.target.value),
                      })
                    }
                  />
                </TableCell>
                <TableCell>
                  {aiGrading && !group.pointsPerQuestion
                    ? "只判对错"
                    : `${group.questionCount * group.pointsPerQuestion} 分`}
                </TableCell>
                <TableCell>
                  {check?.groups.find((item) => item.id === group.id)
                    ?.candidates ?? "—"}
                </TableCell>
                <TableCell>
                  <Button
                    type="button"
                    variant="link"
                    size="sm"
                    disabled={disabled}
                    onClick={() =>
                      change(groups.filter((row) => row.id !== group.id))
                    }
                  >
                    删除
                  </Button>
                </TableCell>
              </TableRow>
            ))}
            {!groups.length && (
              <TableRow>
                <TableCell
                  colSpan={8}
                  className="py-8 text-center text-muted-foreground"
                >
                  请添加抽题组
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-sm font-medium">
            合计 {questionCount} 题 ·{" "}
            {aiGrading && !totalScore ? "只判对错" : `满分 ${totalScore} 分`}
          </p>
          <Button
            type="button"
            variant="outline"
            disabled={disabled}
            onClick={checkRule}
          >
            校验题量
          </Button>
        </div>
        {check && (
          <Alert
            variant={
              check.matched < check.questionCount ? "destructive" : "default"
            }
          >
            <AlertDescription>
              {check.matched < check.questionCount
                ? `整份卷只能抽出 ${check.matched} 道不同题目，还差 ${check.questionCount - check.matched} 道。`
                : `可抽齐 ${check.questionCount} 道不同题目。`}
            </AlertDescription>
          </Alert>
        )}
      </CardContent>
    </Card>
  )
}

export function ExamRuleStep({
  rule,
  change,
  check,
  checkRule,
  disabled,
}: {
  rule: ExamRule
  change: (value: ExamRule) => void
  check?: ExamRuleCheck
  checkRule: () => void
  disabled: boolean
}) {
  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>出题方式</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3 sm:grid-cols-2">
          <ExamChoice
            name="exam-rule"
            title="指定试卷"
            hint="使用所选试卷的题序与分值"
            selected={rule.ruleType === ExamRuleType.FixedPaper}
            disabled={disabled}
            change={() =>
              change({ ...rule, ruleType: ExamRuleType.FixedPaper, config: {} })
            }
          />
          <ExamChoice
            name="exam-rule"
            title="按规则抽题"
            hint="按题型、知识点和配额生成个人卷"
            selected={rule.ruleType === ExamRuleType.RandomRules}
            disabled={disabled}
            change={() =>
              change({
                ...rule,
                ruleType: ExamRuleType.RandomRules,
                config: { groups: [] },
              })
            }
          />
        </CardContent>
      </Card>
      <Card>
        <CardContent className="flex items-center justify-between gap-4">
          <div>
            <FieldLabel htmlFor="ai-grading">启用 AI 阅卷</FieldLabel>
            <p
              className="mt-1 text-sm text-muted-foreground"
              id="ai-grading-note"
            >
              优先按规则判卷。开启后，AI
              可补充缺失答案、评阅问答题，可能产生费用。
            </p>
            {rule.aiGrading && (
              <p className="mt-1 text-sm text-muted-foreground">
                导入时默认赋分的题目和未填分值的抽题组只判对错，不计入总分。
              </p>
            )}
          </div>
          <Switch
            id="ai-grading"
            aria-describedby="ai-grading-note"
            checked={!!rule.aiGrading}
            disabled={disabled}
            onCheckedChange={(aiGrading) => change({ ...rule, aiGrading })}
          />
        </CardContent>
      </Card>
      {rule.ruleType === ExamRuleType.FixedPaper && (
        <FixedRule rule={rule} change={change} disabled={disabled} />
      )}
      {rule.ruleType === ExamRuleType.RandomRules && (
        <RuleGroups
          aiGrading={rule.aiGrading}
          groups={rule.config.groups ?? []}
          change={(groups) => change({ ...rule, config: { groups } })}
          check={check}
          checkRule={checkRule}
          disabled={disabled}
        />
      )}
    </>
  )
}

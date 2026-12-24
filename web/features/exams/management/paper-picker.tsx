import { useState } from "react"
import { DashboardListPage } from "@/components/dashboard/list/dashboard-list-page"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { get } from "@/features/exams/api"
import { QuestionContent } from "@/features/exams/question-rows"
import { Search, useAction, useDebouncedValue } from "@/features/exams/shared"
import {
  useDashboardPagedList,
  useResource,
} from "@/hooks/use-dashboard-paged-list"
import { examPath, type ExamRuleConfig, type ExamPaperOption } from "./api"

export function useSelectedPaper(config?: ExamRuleConfig) {
  const resource = useResource<ExamPaperOption>(
    config?.paperId ? `${examPath}/papers/${config.paperId}` : ""
  )
  const outdated = Boolean(
    resource.data &&
    config?.paperVersionId &&
    config.paperVersionId !== resource.data.versionId
  )
  return { resource, outdated, paper: outdated ? undefined : resource.data }
}

export function paperScore(paper: ExamPaperOption, aiGrading?: boolean) {
  return paper.items.reduce(
    (sum, item) => sum + (aiGrading && item.defaultPoints ? 0 : item.points),
    0
  )
}

export function PaperPicker({
  selected,
  aiGrading,
  close,
  confirm,
}: {
  selected?: number
  aiGrading?: boolean
  close: () => void
  confirm: (paper: ExamPaperOption) => void
}) {
  const [keyword, setKeyword] = useState("")
  const [id, setID] = useState(selected)
  const filter = useDebouncedValue(keyword.trim())
  const list = useDashboardPagedList<ExamPaperOption>(
    `${examPath}/papers?${new URLSearchParams({ keyword: filter })}`
  )
  const { busy, run } = useAction()

  function choose() {
    if (!id) return
    void run(async () => {
      confirm(await get<ExamPaperOption>(`${examPath}/papers/${id}`))
    })
  }

  return (
    <ProjectDialog
      open
      title="选择试卷"
      size="lg"
      closeOnEsc={!busy}
      onOpenChange={(open) => {
        if (!open && !busy) close()
      }}
      footer={
        <>
          <Button variant="outline" disabled={busy} onClick={close}>
            取消
          </Button>
          <Button disabled={busy || !id} onClick={choose}>
            {busy ? "正在读取…" : "确认选择"}
          </Button>
        </>
      }
    >
      <DashboardListPage
        list={list}
        rowKey={(row) => row.id}
        emptyText={filter ? "没有符合条件的试卷" : "暂无可用试卷"}
        filters={
          <Search label="搜索试卷名称" value={keyword} onChange={setKeyword} />
        }
        columns={[
          {
            key: "name",
            label: "试卷名称",
            render: (row) => (
              <label className="flex min-h-7 cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  name="exam-paper"
                  className="accent-primary"
                  checked={id === row.id}
                  disabled={busy}
                  onChange={() => setID(row.id)}
                />
                {row.name}
              </label>
            ),
          },
          {
            key: "version",
            label: "已发布版本",
            render: (row) => `第 ${row.versionNo} 版`,
          },
          { key: "count", label: "题数", render: (row) => row.items.length },
          {
            key: "points",
            label: "满分",
            render: (row) => paperScore(row, aiGrading) || "只判对错",
          },
        ]}
      />
    </ProjectDialog>
  )
}

export function PaperPreview({
  paper,
  aiGrading,
  close,
}: {
  paper: ExamPaperOption
  aiGrading?: boolean
  close: () => void
}) {
  const total = paperScore(paper, aiGrading)
  return (
    <ProjectDialog
      open
      title={paper.name}
      description={`第 ${paper.versionNo} 版 · ${paper.items.length} 题 · ${total ? `满分 ${total} 分` : "只判对错"}`}
      size="lg"
      onOpenChange={(open) => {
        if (!open) close()
      }}
      footer={
        <Button variant="outline" onClick={close}>
          关闭
        </Button>
      }
    >
      <ol className="grid gap-4">
        {paper.items.map((question, index) => (
          <li
            key={question.questionId}
            className="grid gap-2 border-b pb-4 last:border-0"
          >
            <div className="text-sm text-muted-foreground">
              第 {index + 1} 题 ·{" "}
              {aiGrading && question.defaultPoints
                ? "只判对错"
                : `${question.points} 分`}
            </div>
            <QuestionContent
              kind={question.kind}
              stem={question.title}
              options={question.options}
            />
          </li>
        ))}
      </ol>
    </ProjectDialog>
  )
}

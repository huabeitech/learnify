import type { BlankResponses, BlankSettings } from "@learnify/question-editor"
import { Button } from "@/components/ui/button"

type BlankAnswersProps = {
  ids?: string[]
  settings?: BlankSettings
  responses?: BlankResponses
  onEdit?: (id: string) => void
  graded?: boolean
}

export function BlankAnswers({
  ids = [],
  settings,
  responses,
  onEdit,
  graded = true,
}: BlankAnswersProps) {
  if (!ids.length) return null
  return (
    <div className="overflow-hidden rounded-md border text-sm">
      {onEdit && (
        <div
          aria-hidden
          className="hidden grid-cols-[5rem_1fr_1fr_3rem] gap-3 bg-muted px-3 py-2 text-xs text-muted-foreground sm:grid"
        >
          <span>空位</span>
          <span>标准答案</span>
          <span>其他可接受答案</span>
        </div>
      )}
      <ol aria-label="填空答案" className="divide-y">
        {ids.map((id, index) => {
          const setting =
            settings && Object.hasOwn(settings, id) ? settings[id] : undefined
          const answer = setting?.answer.trim()
          const response =
            responses && Object.hasOwn(responses, id) ? responses[id] : ""
          const accepted =
            answer === response.trim() ||
            setting?.alternatives?.includes(response.trim())
          return (
            <li
              key={id}
              className={
                onEdit
                  ? "grid grid-cols-[4rem_minmax(0,1fr)_auto] items-baseline gap-x-3 gap-y-1 px-3 py-1.5 sm:grid-cols-[5rem_minmax(0,1fr)_minmax(0,1fr)_3rem]"
                  : "flex flex-wrap items-baseline gap-x-4 gap-y-1 px-3 py-2"
              }
            >
              <strong>第 {index + 1} 空</strong>
              {responses && (
                <span className="wrap-anywhere">
                  作答　{response.trim() ? response : "未填"}
                  {graded && answer && (
                    <span
                      className={
                        accepted
                          ? "ml-2 text-success"
                          : "ml-2 text-answer-incorrect"
                      }
                    >
                      {accepted ? "正确" : "错误"}
                    </span>
                  )}
                </span>
              )}
              {settings && (
                <span aria-label="标准答案" className="min-w-0 wrap-anywhere">
                  {!onEdit && "标准答案　"}
                  {answer || (
                    <span className="text-muted-foreground">未提供</span>
                  )}
                </span>
              )}
              {(onEdit || !!setting?.alternatives?.length) && (
                <span className="min-w-0 wrap-anywhere text-muted-foreground max-sm:col-span-full max-sm:row-start-2">
                  {setting?.alternatives?.length ? (
                    <>
                      <span className={onEdit ? "sm:sr-only" : ""}>
                        其他可接受答案　
                      </span>
                      {setting.alternatives.join("、")}
                    </>
                  ) : (
                    <span className="hidden sm:inline">—</span>
                  )}
                </span>
              )}
              {onEdit && (
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  className="col-start-3 row-start-1 max-sm:min-h-11 sm:col-start-4"
                  aria-label={`${answer ? "编辑" : "填写"}第 ${index + 1} 空`}
                  onClick={() => onEdit(id)}
                >
                  {answer ? "编辑" : "填写"}
                </Button>
              )}
            </li>
          )
        })}
      </ol>
    </div>
  )
}

import { useState } from "react"
import Link from "next/link"
import { Button } from "@/components/ui/button"
import { MessageDialog } from "@/components/dialog"
import { ProjectDialog } from "@/components/project-dialog"
import { BlankAnswers } from "@/components/blank-answers"
import { QuestionHTML } from "@/components/question-html"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { answerLetters } from "../answering/workspace"
import { QuestionAnswer } from "../answering/question-answer"
import {
  path,
  changeReview,
  FavoriteButton,
  MasterButton,
  type ReviewDetail,
  type ReviewItem,
} from "./actions"

export function ReviewDialog({
  item,
  favorites,
  close,
  start,
}: {
  favorites: boolean
  item: ReviewItem
  close: () => void
  start: () => void
}) {
  const [remove, setRemove] = useState(false)
  const [favorite, setFavorite] = useState(item.favorite)
  const { data, error, reload } = useResource<ReviewDetail>(
    path + "/" + item.itemId
  )
  const latest = data?.latest
  const question = data && { id: item.itemId, question: data }
  return (
    <ProjectDialog
      open
      onOpenChange={(open) => {
        if (!open) close()
      }}
      title="试题详情"
      size="lg"
      contentClassName="learner-ui"
      footer={
        <div className="flex w-full flex-wrap items-center justify-end gap-2">
          {item.mistakes > 0 && (
            <>
              <Button
                className="learner-submit mr-auto md:h-11"
                variant="ghost"
                onClick={() => setRemove(true)}
              >
                移出错题本
              </Button>
              <MasterButton item={item} onChange={close} />
            </>
          )}
          {data?.canReview ? (
            <Button className="learner-submit md:h-11" onClick={start}>
              重练本题
            </Button>
          ) : data && !data.submitted ? (
            <Button
              className="learner-submit md:h-11"
              nativeButton={false}
              render={
                <Link
                  href={`/learn/practice/${item.practiceId}?mode=answer&item=${item.itemId}`}
                />
              }
            >
              回原练习
            </Button>
          ) : null}
        </div>
      }
    >
      {error ? (
        <p>
          {error} <Button onClick={reload}>重试</Button>
        </p>
      ) : data && question ? (
        <div className="space-y-4 wrap-anywhere">
          <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
            {data.title}
            <FavoriteButton
              item={{ ...item, favorite }}
              onChange={(value) => {
                setFavorite(value)
                if (favorites && !value) close()
              }}
            />
          </div>
          <QuestionHTML html={data.stem} />
          {!!data.options.length && (
            <QuestionAnswer
              formId="review-detail"
              mode="review"
              item={question}
              locked
              initial={latest?.answer.optionIds ?? []}
              showAnswers={data.canReview}
              busy={false}
              onDraft={() => {}}
              onAnswer={async () => {}}
            />
          )}
          {data.submitted ? (
            <>
              <div className="space-y-2 rounded-md bg-(--answer-feedback) p-4 text-sm">
                {data.answerKey?.optionIds?.length ? (
                  <strong className="block">
                    正确答案　
                    {answerLetters(question, data.answerKey.optionIds)}
                  </strong>
                ) : null}
                <BlankAnswers
                  ids={data.blankIds}
                  settings={data.answerKey?.blanks}
                  responses={latest?.answer.blanks}
                  graded={data.canReview}
                />
                {data.answerKey?.reference && (
                  <>
                    <strong className="block">参考答案</strong>
                    <QuestionHTML html={data.answerKey.reference} />
                  </>
                )}
                {data.explanation && (
                  <>
                    <strong className="block">解析</strong>
                    <QuestionHTML html={data.explanation} />
                  </>
                )}
                {!data.canReview &&
                  !data.explanation &&
                  !data.answerKey?.reference &&
                  "本题仅供自评"}
              </div>
              <h3 className="font-medium">最近一次作答</h3>
              {latest && (
                <div className="flex flex-wrap gap-2 text-sm">
                  <span className="text-muted-foreground">
                    {new Date(latest.submittedAt).toLocaleString("zh-CN")} ·{" "}
                    {latest.review ? "个人复习" : "原练习"}
                  </span>
                  {latest.answer.text ??
                    (latest.answer.blanks
                      ? data.blankIds
                          ?.map((id) => latest.answer.blanks?.[id] || "未填")
                          .join("、")
                      : answerLetters(question, latest.answer.optionIds ?? []))}
                  {latest.correct !== undefined && (
                    <span
                      className={
                        latest.correct
                          ? "text-success"
                          : "text-answer-incorrect"
                      }
                    >
                      {latest.correct ? "正确" : "错误"}
                    </span>
                  )}
                </div>
              )}
            </>
          ) : (
            <p>请先回原练习提交本题，再查看答案与解析。</p>
          )}
        </div>
      ) : (
        "正在加载试题…"
      )}
      {remove && (
        <MessageDialog
          title="移出错题本？"
          content="将删除错题次数和最近一次作答，不影响收藏和原练习记录。再次答错从 1 次开始计数。"
          confirmText="确认移出"
          type="danger"
          onCancel={() => setRemove(false)}
          onConfirm={async () => {
            await changeReview(item.itemId, "remove")
            close()
          }}
        />
      )}
    </ProjectDialog>
  )
}

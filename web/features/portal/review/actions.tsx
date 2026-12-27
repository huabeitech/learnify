import { useState } from "react"
import { Star } from "lucide-react"
import { request, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import type { Question, LearnerAnswer } from "@/api/questions"
import { notifyLearningChange } from "../use-learning-refresh"

export const path = "/practice-reviews"
export type ReviewItem = Question & {
  itemId: number
  unavailable?: boolean
  title: string
  practiceId: number
  mistakes: number
  lastWrong?: string
  favorite: boolean
  mastered: boolean
  submitted: boolean
  canReview: boolean
}
export type ReviewDetail = ReviewItem & {
  latest?: {
    answer: LearnerAnswer
    correct?: boolean
    submittedAt: string
    review: boolean
  } | null
}
export async function changeReview(
  id: number,
  action:
    | "favorite"
    | "unfavorite"
    | "discard-favorite"
    | "master"
    | "restore"
    | "remove"
) {
  await request(path + "/" + id + "/" + action, { method: "PUT" })
  notifyLearningChange(path)
}
export function FavoriteButton({
  item,
  onChange,
  variant = "ghost",
}: {
  item: { itemId: number; favorite?: boolean; unavailable?: boolean }
  onChange: (favorite: boolean) => void
  variant?: "ghost" | "link"
}) {
  const [busy, setBusy] = useState(false)
  async function save(value: boolean, undo = false) {
    setBusy(true)
    try {
      await changeReview(
        item.itemId,
        item.unavailable
          ? "discard-favorite"
          : value
            ? "favorite"
            : "unfavorite"
      )
      onChange(value)
      toast.add({
        title: value ? "已加入试题收藏" : "已取消收藏",
        type: "success",
        actionProps:
          !item.unavailable && !value && !undo
            ? { children: "撤销", onClick: () => void save(true, true) }
            : undefined,
      })
    } catch (e) {
      toast.add({
        title: errorMessage(e, "收藏操作失败，请重试"),
        type: "error",
      })
    } finally {
      setBusy(false)
    }
  }
  return (
    <Button
      variant={variant}
      className={
        variant === "link"
          ? "h-8 px-0 text-xs font-normal text-(--learner-accent) md:h-auto"
          : "learner-action px-2 md:h-11"
      }
      aria-pressed={!!item.favorite}
      disabled={busy}
      onClick={() => void save(!item.favorite)}
    >
      {variant === "ghost" && (
        <Star
          className={
            item.favorite
              ? "fill-amber-400 text-amber-500"
              : "text-muted-foreground"
          }
        />
      )}
      {busy
        ? "保存中…"
        : item.unavailable
          ? "取消收藏"
          : item.favorite
            ? "已收藏"
            : "收藏"}
    </Button>
  )
}
export function MasterButton({
  item,
  onChange,
}: {
  item: ReviewItem
  onChange: (value: boolean) => void
}) {
  const [busy, setBusy] = useState(false)
  return (
    <Button
      className="learner-submit md:h-11"
      variant="outline"
      disabled={busy}
      onClick={async () => {
        setBusy(true)
        try {
          await changeReview(item.itemId, item.mastered ? "restore" : "master")
          onChange(!item.mastered)
        } catch (e) {
          toast.add({
            title: errorMessage(e, "保存失败，请重试"),
            type: "error",
          })
        } finally {
          setBusy(false)
        }
      }}
    >
      {busy ? "保存中…" : item.mastered ? "恢复待复习" : "标记已掌握"}
    </Button>
  )
}

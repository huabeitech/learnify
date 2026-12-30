"use client"

import { useSyncExternalStore } from "react"
import type { Practice } from "@/api/practices"
import { useAccount } from "@/components/account-provider"
import { LearnerTaskList, LearnerTaskRow, learnerDate } from "../task-list"
import {
  practicePreferenceKey,
  readPracticePreferences,
  subscribePracticePreferences,
} from "./preferences"
import { PracticeAccess, progressLabel } from "./shared"

export function PracticeListPage() {
  return (
    <PracticeAccess path="/learn/practice">
      <LearnerTaskList<Practice>
        path="/practices"
        label="练习"
        activeTitle="进行中"
        renderRow={(practice, groupTitle) => (
          <PracticeRow practice={practice} groupTitle={groupTitle} />
        )}
      />
    </PracticeAccess>
  )
}

function PracticeRow({
  practice,
  groupTitle,
}: {
  practice: Practice
  groupTitle: string
}) {
  const { profile } = useAccount()
  const key = practicePreferenceKey(
    profile?.id ?? profile?.username,
    practice.id
  )
  const mode = useSyncExternalStore(
    subscribePracticePreferences,
    () => readPracticePreferences(key).mode,
    () => undefined
  )
  const status =
    !practice.canAnswer && !practice.completed
      ? "只读"
      : progressLabel(practice)
  const active = practice.started && !practice.completed && practice.canAnswer
  const { date, time } = learnerDate(practice.deadlineAt)
  let action = "开始练习"
  if (practice.completed) action = "查看结果"
  else if (!practice.canAnswer) action = "查看练习"
  else if (practice.allowStudy && mode === "study") action = "继续背题"
  else if (practice.started) action = "继续练习"
  return (
    <LearnerTaskRow
      highlightOnHover={false}
      href={`/learn/practice/${practice.id}${practice.completed ? "?mode=answer" : ""}`}
      newTab
      title={practice.title}
      status={status === groupTitle ? undefined : status}
      tone={practice.completed ? "success" : active ? "active" : undefined}
      date={date}
      time={time && `${time} 截止`}
      meta={
        practice.started
          ? `已答 ${practice.answered} / ${practice.count} 题`
          : `共 ${practice.count} 题`
      }
      progress={
        active ? { value: practice.answered, total: practice.count } : undefined
      }
      action={action}
      actionType={
        practice.completed
          ? "history"
          : practice.canAnswer
            ? "primary"
            : "entry"
      }
    />
  )
}

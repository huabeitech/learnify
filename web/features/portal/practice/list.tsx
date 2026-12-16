"use client"

import { useSyncExternalStore } from "react"
import Link from "next/link"
import { ChevronRight } from "lucide-react"
import type { Practice } from "@/api/practices"
import { useAccount } from "@/components/account-provider"
import { Button } from "@/components/ui/button"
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
        action={
          <Button
            variant="ghost"
            nativeButton={false}
            className="h-11 text-(--learner-accent)"
            render={<Link href="/learn/user/practice-records" />}
          >
            练习记录 <ChevronRight aria-hidden="true" data-icon="inline-end" />
          </Button>
        }
        renderRow={(practice) => <PracticeRow practice={practice} />}
      />
    </PracticeAccess>
  )
}

function PracticeRow({ practice }: { practice: Practice }) {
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
  const status = progressLabel(practice)
  const active = practice.started && !practice.completed && practice.canAnswer
  const { date, time } = learnerDate(practice.deadlineAt)
  let action = "开始练习"
  if (practice.completed) action = "查看结果"
  else if (!practice.canAnswer) action = "查看练习"
  else if (practice.allowStudy && mode === "study") action = "继续背题"
  else if (practice.started) action = "继续练习"
  return (
    <LearnerTaskRow
      href={`/learn/practice/${practice.id}${practice.completed ? "?mode=answer" : ""}`}
      newTab
      title={practice.title}
      status={!practice.canAnswer && !practice.completed ? "只读" : status}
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
    />
  )
}

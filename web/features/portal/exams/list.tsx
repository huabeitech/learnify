"use client"

import { PortalTaskAccess } from "../task-access"
import { LearnerTaskList, LearnerTaskRow, learnerDate } from "../task-list"
import { examPhases, formatExamMinutes, type LearnerExam } from "./api"

export function ExamListPage() {
  return (
    <PortalTaskAccess path="/learn/exams" label="考试">
      <LearnerTaskList<LearnerExam>
        path="/exams"
        label="考试"
        activeTitle="开放中"
        description="考试安排发布后会显示在这里。"
        renderRow={(exam, groupTitle) => {
          const scheduled = exam.phase === "scheduled"
          const { date, time } = learnerDate(
            scheduled ? exam.startAt : exam.endAt
          )
          return (
            <LearnerTaskRow
              href={`/learn/exams/${exam.id}`}
              newTab
              title={exam.title}
              status={
                examPhases[exam.phase] === groupTitle
                  ? undefined
                  : examPhases[exam.phase]
              }
              actionType={
                exam.phase === "closed"
                  ? "history"
                  : scheduled
                    ? "entry"
                    : "primary"
              }
              tone={
                scheduled
                  ? "warning"
                  : exam.phase === "open"
                    ? "active"
                    : undefined
              }
              date={date}
              time={time && `${time} ${scheduled ? "开放" : "截止"}`}
              meta={`单次 ${formatExamMinutes(exam.durationSeconds)} 分钟 · ${exam.passScore == null ? "只判对错" : `${exam.passScore} 分及格`}`}
              action="查看考试"
            />
          )
        }}
      />
    </PortalTaskAccess>
  )
}

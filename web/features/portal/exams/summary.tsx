import { ClipboardList } from "lucide-react"
import type { ReactNode, Ref } from "react"
import { LearnerStatus } from "../learner-section"
import type { ExamAttempt } from "./api"

export function ExamHeading({
  title,
  status,
  children,
  ref,
}: {
  title: string
  status: ReactNode
  children: ReactNode
  ref?: Ref<HTMLHeadingElement>
}) {
  return (
    <header className="grid min-w-0 gap-2 md:grid-cols-[auto_minmax(0,1fr)] md:gap-x-4">
      <span className="hidden size-14 items-center justify-center rounded-[10px] bg-(--learner-tint) text-(--learner-accent) md:row-span-2 md:flex">
        <ClipboardList className="size-6" aria-hidden="true" />
      </span>
      <h1
        ref={ref}
        tabIndex={ref ? -1 : undefined}
        className="flex min-w-0 scroll-mt-20 items-start gap-2.5 text-lg leading-7 font-semibold outline-none md:text-xl"
      >
        <span className="wrap-anywhere">{title}</span>
        {status}
      </h1>
      {children}
    </header>
  )
}

export function ExamScore({
  attempt,
  totalScore,
}: {
  attempt: ExamAttempt
  totalScore: number
}) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm">
      {attempt.score === null ? (
        <span className="font-medium">已阅卷</span>
      ) : (
        <p className="text-(--learner-muted) tabular-nums">
          <span className="text-2xl font-semibold text-foreground">
            {attempt.score}
          </span>{" "}
          / {totalScore} 分
        </p>
      )}
      {attempt.passed !== null && (
        <LearnerStatus tone={attempt.passed ? "success" : "error"}>
          {attempt.passed ? "已通过" : "未通过"}
        </LearnerStatus>
      )}
    </div>
  )
}

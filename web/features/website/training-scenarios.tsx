import Link from "next/link"
import {
  ArrowRight,
  BookOpen,
  ClipboardCheck,
  Clock3,
  File,
  FileText,
  ListChecks,
  NotebookPen,
  Target,
} from "lucide-react"

import { buttonVariants } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { cn } from "@/lib/utils"

const scenarios = [
  {
    id: "onboarding",
    name: "新员工入职",
    heading: "让新人从入职课程开始学习",
    description:
      "把员工手册和岗位说明编成课程并上架。学员自主加入课程，打开「我的课程」，就能继续上次的学习。",
    href: "/learn/courses?tab=mine",
    action: "查看我的课程",
    sample: "课程目录示例",
    title: "新员工入职课程",
    rows: [
      { icon: FileText, label: "认识团队与岗位", value: "图文" },
      { icon: File, label: "员工手册", value: "PDF" },
      { icon: FileText, label: "入职工作流程", value: "图文" },
    ],
  },
  {
    id: "practice",
    name: "岗位培训",
    heading: "用专项练习巩固岗位知识",
    description:
      "从题库中选取岗位相关试题，分配给需要培训的人员。学员可以逐题作答，也可以在背题模式下对照答案和解析复习。",
    href: "/learn/practice",
    action: "前往专项练习",
    sample: "练习设置示例",
    title: "岗位操作规范专项练习",
    rows: [
      { icon: Target, label: "练习范围", value: "岗位操作规范" },
      { icon: NotebookPen, label: "答题模式", value: "逐题自测" },
      { icon: BookOpen, label: "背题模式", value: "查看答案与解析" },
    ],
  },
  {
    id: "assessment",
    name: "制度考核",
    heading: "在制度更新后组织一次考核",
    description:
      "用题库组卷，设定考试时间、及格分和参考人员。考核结束后，培训负责人可以核对每位学员的作答记录与成绩。",
    href: "/learn/exams",
    action: "查看考试安排",
    sample: "考试安排示例",
    title: "信息安全制度考核",
    rows: [
      { icon: ListChecks, label: "使用试卷", value: "制度知识卷" },
      { icon: Clock3, label: "答题时长", value: "45 分钟" },
      { icon: ClipboardCheck, label: "及格分", value: "80 分" },
    ],
  },
]

export function TrainingScenarios() {
  return (
    <section
      id="scenarios"
      tabIndex={-1}
      aria-labelledby="scenarios-heading"
      className="scroll-mt-16 px-4 py-10 sm:px-8 md:py-14 lg:scroll-mt-20 lg:px-10 xl:scroll-mt-16"
    >
      <Tabs defaultValue="onboarding" className="gap-6 md:gap-8">
        <div className="flex flex-col items-start justify-between gap-5 sm:flex-row sm:items-center">
          <h2
            id="scenarios-heading"
            className="text-2xl font-semibold tracking-tight md:text-3xl"
          >
            培训场景
          </h2>
          <TabsList
            aria-label="培训场景"
            variant="line"
            activateOnFocus
            className="min-h-12 w-full sm:w-auto"
          >
            {scenarios.map(({ id, name }) => (
              <TabsTrigger
                value={id}
                key={id}
                className="min-h-11 px-2.5 sm:px-4"
              >
                {name}
              </TabsTrigger>
            ))}
          </TabsList>
        </div>
        {scenarios.map(
          ({ id, heading, description, href, action, sample, title, rows }) => (
            <TabsContent
              value={id}
              key={id}
              className="rounded-md focus-visible:outline-2 focus-visible:outline-offset-4"
            >
              <div className="grid items-center border-t pt-7 md:grid-cols-[0.9fr_1.1fr] md:gap-10 md:pt-9 lg:gap-16">
                <div className="max-w-[26rem]">
                  <h3 className="text-[1.5rem] leading-snug font-semibold tracking-tight lg:text-[1.875rem]">
                    {heading}
                  </h3>
                  <p className="mt-4 text-base leading-[1.85] text-muted-foreground">
                    {description}
                  </p>
                  <Link
                    href={href}
                    className={cn(
                      buttonVariants({ variant: "link" }),
                      "mt-4 h-11 gap-2 px-0 text-(--nav-selected-text)"
                    )}
                  >
                    {action}
                    <ArrowRight data-icon="inline-end" aria-hidden="true" />
                  </Link>
                </div>
                <div className="mt-5 border bg-muted/50 p-4 sm:p-6 md:mt-0 lg:p-8">
                  <figure className="mx-auto w-full max-w-[25rem] border border-border bg-card text-card-foreground">
                    <figcaption className="border-b px-4 py-4 sm:px-6 sm:py-5">
                      <p className="mb-1.5 text-xs font-medium text-muted-foreground">
                        {sample}
                      </p>
                      <p className="text-lg font-semibold">{title}</p>
                    </figcaption>
                    <ul className="px-4 sm:px-6">
                      {rows.map(({ icon: Icon, label, value }) => (
                        <li
                          key={label}
                          className="flex min-h-11 items-center gap-2.5 border-b py-2.5 last:border-0"
                        >
                          <Icon
                            aria-hidden="true"
                            className="size-4 shrink-0 text-(--nav-selected-text)"
                          />
                          <span className="flex-1">{label}</span>
                          <span className="text-right text-xs text-muted-foreground">
                            {value}
                          </span>
                        </li>
                      ))}
                    </ul>
                  </figure>
                </div>
              </div>
            </TabsContent>
          )
        )}
      </Tabs>
    </section>
  )
}

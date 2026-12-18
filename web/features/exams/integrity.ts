export type Switching = {
  seconds: number
  limit: number
  action: "warn" | "force"
}
export type ExamIntegrity = {
  shuffleQuestions: boolean
  shuffleOptions: boolean
  watermark: boolean
  switching: Switching | null
}
export const integrityLabels = {
  pending: "待复核",
  follow_up: "需跟进",
  completed: "已完成",
}
export type IntegrityStatus = keyof typeof integrityLabels

export function switchRule(rule: Switching) {
  return (
    `每次离开答题页满 ${rule.seconds} 秒记 1 次，累计第 ${rule.limit} 次` +
    (rule.action === "force"
      ? "将强制交卷，按已保存答案计分并占用本次考试机会。"
      : "将提醒并标记待复核，可继续作答。")
  )
}

export function integritySummary(policy: ExamIntegrity | null) {
  if (!policy) return "未启用"
  return (
    [
      "单窗口作答",
      policy.shuffleQuestions && "题目乱序",
      policy.shuffleOptions && "选项乱序",
      policy.watermark && "试卷水印",
    ]
      .filter(Boolean)
      .join("、") +
    (policy.switching ? "。" + switchRule(policy.switching) : "。")
  )
}

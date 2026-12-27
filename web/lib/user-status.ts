export const userStatusLabels = {
  1: "启用",
  2: "停用",
  3: "待激活",
} as const

export type UserStatus = keyof typeof userStatusLabels

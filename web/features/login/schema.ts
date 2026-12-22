import { z } from "zod"

import { requiredText } from "@/lib/account-validation"

export const loginSchema = z.object({
  account: requiredText("请输入用户名或邮箱").max(
    128,
    "账号不能超过 128 个字符"
  ),
  password: z.string().min(1, "请输入密码"),
})

export const adminLoginSchema = z.object({
  email: z.string().trim().pipe(z.email("请输入有效的管理员邮箱")),
  password: loginSchema.shape.password,
})

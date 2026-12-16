import { z } from "zod"
import {
  requiredText,
  optionalEmail,
  newPassword,
  mismatch,
} from "@/lib/account-validation"

export const profileSchema = z.object({
  displayName: requiredText("请输入姓名").max(64, "姓名不能超过 64 个字符"),
  email: optionalEmail,
  phone: z.string().trim().max(32, "手机号不能超过 32 个字符"),
})

export const profilePasswordSchema = z
  .object({
    currentPassword: z.string().min(1, "请输入当前密码"),
    newPassword,
    confirmPassword: z.string().min(1, "请再次输入密码"),
  })
  .refine((v) => v.newPassword === v.confirmPassword, mismatch)

import { z } from "zod"

export const requiredText = (message: string) =>
  z.string().trim().min(1, message)
export const emailAddress = z.email({
  pattern: z.regexes.html5Email,
  error: "请输入有效的邮箱地址",
})
export const optionalEmail = z.union([z.literal(""), emailAddress])
export const newPassword = z
  .string()
  .min(8, "密码至少需要 8 位")
  .regex(/[A-Za-z]/, "密码需包含字母和数字")
  .regex(/[0-9]/, "密码需包含字母和数字")
  .refine(
    (value) => new TextEncoder().encode(value).length <= 72,
    "密码不能超过 72 字节"
  )
export const passwordFields = {
  password: newPassword,
  confirmPassword: z.string().min(1, "请再次输入密码"),
}
export const passwordMatch = (values: {
  password: string
  confirmPassword: string
}) => values.password === values.confirmPassword
export const mismatch = {
  path: ["confirmPassword"],
  message: "两次输入的密码不一致",
}
export const passwordSchema = z
  .object(passwordFields)
  .refine(passwordMatch, mismatch)

export const usernameHint =
  "4–32 位英文字母、数字、下划线或短横线，字母自动转为小写"
export const loginUsername = z
  .string()
  .trim()
  .regex(/^[A-Za-z0-9_-]{4,32}$/, usernameHint)
  .toLowerCase()

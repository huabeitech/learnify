"use client"

import { useEffect, useRef, useState } from "react"
import { z } from "zod"
import { errorMessage, request } from "@/api/client"
import { EmailVerificationPurpose as Purpose } from "@/src/generated/enums"

export const emailVerificationCode = z
  .string()
  .regex(/^\d{6}$/, "请输入 6 位验证码")

type VerificationOptions =
  | { purpose: Purpose.Register | Purpose.ChangeEmail | Purpose.ResetPassword }
  | { purpose: Purpose.Invitation; token: string }

const endpoints = {
  [Purpose.ResetPassword]: "/auth/password-reset/request",
  [Purpose.Register]: "/auth/registration/code",
  [Purpose.Invitation]: "/auth/join/code",
  [Purpose.ChangeEmail]: "/auth/email/code",
}

const cooldownSeconds = 60

export function useEmailVerification(options: VerificationOptions) {
  const [email, setEmail] = useState("")
  const [sentAt, setSentAt] = useState(0)
  const [wait, setWait] = useState(0)
  const [sending, setSending] = useState(false)
  const pending = useRef(false)
  useEffect(() => {
    if (!sentAt) return
    const timer = setInterval(() => {
      const remaining = Math.max(
        0,
        cooldownSeconds - Math.floor((Date.now() - sentAt) / 1000)
      )
      setWait(remaining)
      if (!remaining) clearInterval(timer)
    }, 1000)
    return () => clearInterval(timer)
  }, [sentAt])

  function sentTo(raw: string) {
    return email !== "" && email.toLowerCase() === raw.trim().toLowerCase()
  }

  async function send(raw: string) {
    if (pending.current) throw new Error("验证码正在发送")
    if (wait && (options.purpose === Purpose.ChangeEmail || sentTo(raw)))
      throw new Error("请在 " + wait + " 秒后重新发送")
    const address = raw.trim()
    pending.current = true
    setSending(true)
    try {
      await request(
        endpoints[options.purpose],
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            email: address,
            token:
              options.purpose === Purpose.Invitation
                ? options.token
                : undefined,
          }),
        },
        35000
      )
      setEmail(address)
      setSentAt(Date.now())
      setWait(cooldownSeconds)
    } finally {
      pending.current = false
      setSending(false)
    }
  }
  return { email, wait, sending, sentTo, send, sentAt }
}

// 邀请入组和换绑在同一张表单中填写邮箱与验证码。
export function emailCodeFields(
  form: {
    trigger(field: "email", options: { shouldFocus: boolean }): Promise<boolean>
    getValues(field: "email"): string
    resetField(field: "code"): void
    setFocus(field: "code"): void
    setError(
      field: "email",
      error: { message: string },
      options: { shouldFocus: boolean }
    ): void
  },
  send: (address: string) => Promise<void>
) {
  function clearCode() {
    form.resetField("code")
  }
  async function getCode() {
    if (!(await form.trigger("email", { shouldFocus: true }))) return
    try {
      await send(form.getValues("email").trim())
      clearCode()
      form.setFocus("code")
    } catch (e) {
      form.setError(
        "email",
        { message: errorMessage(e, "验证码发送失败，请稍后重试") },
        { shouldFocus: true }
      )
    }
  }
  return { getCode, clearCode }
}

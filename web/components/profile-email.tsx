"use client"

import { useId, useState } from "react"
import { z } from "zod"
import {
  useEmailVerification,
  emailVerificationCode,
  emailCodeFields,
} from "@/hooks/use-email-verification"
import { EmailVerificationPurpose } from "@/src/generated/enums"
import { useFormContext } from "react-hook-form"
import { request } from "@/api/client"
import { ProjectDialog } from "@/components/project-dialog"
import { ValidatedForm, ValidatedField } from "@/components/validated-form"
import { Button } from "@/components/ui/button"
import { Field, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { emailAddress } from "@/lib/account-validation"
import { profileUpdatedEvent } from "@/lib/profile"

const schema = z.object({
  email: z.string().trim().pipe(emailAddress.max(128, "邮箱过长")),
  currentPassword: z.string().min(1, "请输入当前密码"),
  code: emailVerificationCode,
})

function EmailFields({
  busy,
  send,
  seconds,
}: {
  busy: boolean
  send: (email: string) => Promise<void>
  seconds: number
}) {
  const { getCode, clearCode } = emailCodeFields(
    useFormContext<{ email: string; code: string }>(),
    send
  )
  return (
    <>
      <ValidatedField name="email">
        {(input) => (
          <>
            <FieldLabel htmlFor="new-email">新邮箱</FieldLabel>
            <Input
              {...input}
              id="new-email"
              type="email"
              maxLength={128}
              autoComplete="email"
              readOnly={busy}
              onChange={(event) => {
                void input.onChange(event)
                clearCode()
              }}
            />
          </>
        )}
      </ValidatedField>
      <ValidatedField name="code">
        {(input) => (
          <>
            <FieldLabel htmlFor="email-code">邮箱验证码</FieldLabel>
            <div className="flex min-w-0 gap-2">
              <Input
                {...input}
                id="email-code"
                inputMode="numeric"
                maxLength={6}
                autoComplete="one-time-code"
                placeholder="6 位验证码"
                readOnly={busy}
              />
              <Button
                type="button"
                variant="outline"
                className="w-26 tabular-nums"
                disabled={busy || seconds > 0}
                onClick={getCode}
              >
                {seconds > 0 ? seconds + " 秒后重发" : "获取验证码"}
              </Button>
            </div>
          </>
        )}
      </ValidatedField>
      <ValidatedField name="currentPassword">
        {(input) => (
          <>
            <FieldLabel htmlFor="email-password">当前密码</FieldLabel>
            <Input
              {...input}
              id="email-password"
              type="password"
              autoComplete="current-password"
              readOnly={busy}
            />
          </>
        )}
      </ValidatedField>
    </>
  )
}

export function ProfileEmail({
  email,
  disabled,
  onSaved,
}: {
  email?: string | null
  disabled: boolean
  onSaved?: (email: string) => void
}) {
  const formId = useId()
  const [open, setOpen] = useState(false)
  const {
    wait: seconds,
    sending,
    send: sendCode,
  } = useEmailVerification({ purpose: EmailVerificationPurpose.ChangeEmail })
  const [saving, setSaving] = useState(false)
  const pending = sending || saving
  const title = email ? "修改邮箱" : "绑定邮箱"
  async function send(address: string) {
    await sendCode(address)
    toast.add({ type: "success", title: "验证码已发送，10 分钟内有效" })
  }
  async function save(form: FormData) {
    if (pending) return
    setSaving(true)
    try {
      const input = schema.parse(Object.fromEntries(form))
      await request(
        "/auth/email",
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(input),
        },
        35000
      )
      setOpen(false)
      onSaved?.(input.email)
      window.dispatchEvent(new Event(profileUpdatedEvent))
      toast.add({
        type: "success",
        title: email ? "邮箱修改成功" : "邮箱绑定成功",
      })
    } finally {
      setSaving(false)
    }
  }
  return (
    <>
      <Field>
        <FieldLabel>邮箱</FieldLabel>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="min-w-0 wrap-anywhere">{email || "未绑定"}</span>
          <Button
            type="button"
            variant="link"
            className="px-0"
            disabled={disabled}
            onClick={() => setOpen(true)}
          >
            {title}
          </Button>
        </div>
      </Field>
      <ProjectDialog
        open={open}
        onOpenChange={(value) => {
          if (!pending) setOpen(value)
        }}
        footer={
          <div className="flex justify-end gap-2">
            <Button
              variant="outline"
              type="button"
              disabled={pending}
              onClick={() => setOpen(false)}
            >
              取消
            </Button>
            <Button form={formId} type="submit" disabled={pending}>
              {saving
                ? "正在提交…"
                : sending
                  ? "正在发送…"
                  : email
                    ? "确认修改"
                    : "确认绑定"}
            </Button>
          </div>
        }
        size="sm"
        title={title}
        description={
          email ? (
            <span className="wrap-anywhere">
              当前邮箱为 {email}，修改后请使用新邮箱登录。
            </span>
          ) : (
            "验证通过后，可使用邮箱登录。"
          )
        }
      >
        <ValidatedForm
          id={formId}
          method="post"
          schema={schema}
          save={save}
          className="grid min-w-0 gap-4 md:gap-5"
        >
          <EmailFields busy={pending} send={send} seconds={seconds} />
        </ValidatedForm>
      </ProjectDialog>
    </>
  )
}

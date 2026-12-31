"use client"

import { useState } from "react"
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
                className="min-h-11"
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
}: {
  email?: string | null
  disabled: boolean
}) {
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
      await request(
        "/auth/email",
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(schema.parse(Object.fromEntries(form))),
        },
        35000
      )
      setOpen(false)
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
        <div className="flex items-center justify-between gap-2">
          <span className="min-w-0 break-all">{email || "未绑定"}</span>
          <Button
            type="button"
            variant="outline"
            className="min-h-11"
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
        size="sm"
        title={title}
        description={
          email ? (
            <span className="break-all">
              当前邮箱为 {email}，修改后请使用新邮箱登录。
            </span>
          ) : (
            "验证通过后，可使用邮箱登录。"
          )
        }
      >
        <ValidatedForm
          method="post"
          schema={schema}
          save={save}
          className="grid min-w-0 gap-4"
        >
          <EmailFields busy={pending} send={send} seconds={seconds} />
          <div className="flex justify-end gap-2">
            <Button
              className="min-h-11"
              variant="outline"
              type="button"
              disabled={pending}
              onClick={() => setOpen(false)}
            >
              取消
            </Button>
            <Button className="min-h-11" type="submit" disabled={pending}>
              {saving
                ? "正在提交…"
                : sending
                  ? "正在发送…"
                  : email
                    ? "确认修改"
                    : "确认绑定"}
            </Button>
          </div>
        </ValidatedForm>
      </ProjectDialog>
    </>
  )
}

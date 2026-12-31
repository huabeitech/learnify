"use client"

import { useEffect, useId, useState } from "react"
import { useWatch } from "react-hook-form"
import { z } from "zod"
import { getAccessToken, request } from "@/api/client"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { ValidatedField, ValidatedForm } from "@/components/validated-form"
import { loginUsername, usernameHint } from "@/lib/account-validation"
import { profileUpdatedEvent } from "@/lib/profile"

function Availability({ current }: { current: string }) {
  const result = loginUsername.safeParse(useWatch({ name: "username" }))
  const name = result.data
  const [checked, setChecked] = useState<{ name: string; available: boolean }>()
  useEffect(() => {
    if (!name || name === current) return
    const controller = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const available = await request<boolean>(
          "/auth/username-available?username=" + encodeURIComponent(name),
          { signal: controller.signal, cache: "no-store" }
        )
        if (!controller.signal.aborted) setChecked({ name, available })
      } catch {
        // 查重失败时仍可提交，由服务端最终校验。
        if (!controller.signal.aborted) setChecked(undefined)
      }
    }, 350)
    return () => {
      clearTimeout(timer)
      controller.abort()
    }
  }, [current, name])
  if (!name || name === current || checked?.name !== name) return null
  return (
    <p
      role="status"
      className={
        checked.available
          ? "text-sm text-muted-foreground"
          : "text-sm text-destructive"
      }
    >
      {checked.available ? "该登录账号可用" : "该登录账号已被使用"}
    </p>
  )
}

export function ProfileUsername({
  username,
  disabled,
  onSaved,
}: {
  username: string
  disabled: boolean
  onSaved?: (value: string) => void
}) {
  const formId = useId()
  const [open, setOpen] = useState(false)
  const [saving, setSaving] = useState(false)
  const action = username ? "修改" : "设置"
  const schema = z.object({
    username: loginUsername.refine(
      (value) => value !== username,
      "新登录账号与当前账号相同"
    ),
    currentPassword: z.string().min(1, "请输入当前密码"),
  })
  async function save(data: FormData) {
    const token = getAccessToken()
    const input = schema.parse(Object.fromEntries(data))
    setSaving(true)
    try {
      await request("/auth/username", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(input),
      })
      if (token !== getAccessToken()) return
      setOpen(false)
      onSaved?.(input.username)
      window.dispatchEvent(new Event(profileUpdatedEvent))
      toast.add({ type: "success", title: "登录账号已" + action })
    } finally {
      setSaving(false)
    }
  }
  return (
    <>
      <Field>
        <FieldLabel>登录账号</FieldLabel>
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <span className="min-w-0 wrap-anywhere">{username || "未设置"}</span>
          <Button
            type="button"
            variant="link"
            className="px-0"
            disabled={disabled}
            onClick={() => setOpen(true)}
          >
            {action}登录账号
          </Button>
        </div>
      </Field>
      <ProjectDialog
        open={open}
        onOpenChange={(value) => {
          if (!saving) setOpen(value)
        }}
        size="sm"
        title={action + "登录账号"}
        description={
          username ? (
            <span className="wrap-anywhere">
              当前登录账号为 {username}，修改后原账号将无法登录。
            </span>
          ) : (
            "设置后，可以使用登录账号和密码登录。"
          )
        }
        footer={
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={saving}
              onClick={() => setOpen(false)}
            >
              取消
            </Button>
            <Button type="submit" form={formId} disabled={saving}>
              {saving ? "正在提交…" : "确认" + action}
            </Button>
          </div>
        }
      >
        <ValidatedForm
          id={formId}
          method="post"
          schema={schema}
          save={save}
          className="grid min-w-0 gap-4 md:gap-5"
        >
          <ValidatedField name="username" descriptionId={formId + "-hint"}>
            {(input) => (
              <>
                <FieldLabel htmlFor={formId + "-name"}>
                  {username ? "新登录账号" : "登录账号"}
                </FieldLabel>
                <Input
                  {...input}
                  id={formId + "-name"}
                  readOnly={saving}
                  autoComplete="username"
                  autoCapitalize="none"
                  spellCheck={false}
                  maxLength={32}
                />
                <FieldDescription id={formId + "-hint"}>
                  {usernameHint}
                </FieldDescription>
                <Availability current={username} />
              </>
            )}
          </ValidatedField>
          <ValidatedField name="currentPassword">
            {(input) => (
              <>
                <FieldLabel htmlFor={formId + "-password"}>当前密码</FieldLabel>
                <Input
                  {...input}
                  id={formId + "-password"}
                  type="password"
                  readOnly={saving}
                  autoComplete="current-password"
                />
              </>
            )}
          </ValidatedField>
        </ValidatedForm>
      </ProjectDialog>
    </>
  )
}

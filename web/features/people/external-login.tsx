"use client"

import { MessageDialog } from "@/components/dialog"
import { z } from "zod"
import { requiredText } from "@/lib/account-validation"

import { toast } from "@/components/ui/toast"
import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import {
  ActionDialog,
  formText,
  Loading,
  ReadDialog,
  ReadError,
  TextField,
  useResource,
} from "./shared"
import { memberName, write, type Member } from "./api"

const providers = {
  wecom: { label: "企业微信", fields: ["corpId", "agentId", "secret"] },
  dingtalk: { label: "钉钉", fields: ["corpId", "clientId", "clientSecret"] },
  feishu: { label: "飞书", fields: ["tenantKey", "appId", "appSecret"] },
} as const

type Provider = keyof typeof providers
type Option = {
  provider: Provider
  enabled: boolean
  config?: Record<string, string>
}
const platforms = (Object.keys(providers) as Provider[]).map((value) => ({
  value,
  label: providers[value].label,
}))

export function ExternalLoginSettings({
  close,
  saved,
}: {
  close: () => void
  saved: () => void
}) {
  const configs = useResource<Option[]>("/login-providers")
  const [provider, setProvider] = useState<Provider>("wecom")
  if (configs.loading || configs.error) {
    return (
      <ReadDialog title="第三方登录配置" close={close}>
        {configs.error ? (
          <ReadError error={configs.error} retry={configs.reload} />
        ) : (
          <Loading />
        )}
      </ReadDialog>
    )
  }

  const current = configs.data?.find((item) => item.provider === provider)
  const fields = providers[provider].fields
  const secretField = fields[2]
  return (
    <ActionDialog
      schema={z
        .object(
          Object.fromEntries(
            fields.map((field) => [
              field,
              field === secretField
                ? z.string()
                : requiredText("请输入 " + field),
            ])
          )
        )
        .superRefine((values, ctx) => {
          const changed = fields
            .slice(0, 2)
            .some((field) => values[field]?.trim() !== current?.config?.[field])
          if ((!current || changed) && !values[secretField]?.trim())
            ctx.addIssue({
              code: "custom",
              path: [secretField],
              message: "设置应用标识时请输入应用密钥",
            })
        })}
      key={provider}
      title="第三方登录配置"
      close={close}
      action={async (form) => {
        const config = Object.fromEntries(
          fields.map((field) => [field, formText(form, field).trim()])
        )
        await write(`/login-providers/${provider}`, "PUT", {
          enabled: form.has("provider-enabled"),
          config: config[secretField] ? JSON.stringify(config) : "",
        })
        saved()
      }}
    >
      <Field>
        <FieldLabel htmlFor="login-platform">登录平台</FieldLabel>
        <Select
          items={platforms}
          value={provider}
          onValueChange={(value) => {
            if (value) setProvider(value)
          }}
        >
          <SelectTrigger id="login-platform">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              {platforms.map(({ value, label }) => (
                <SelectItem key={value} value={value}>
                  {label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </Field>
      <TextField
        name="callback"
        label="授权回调地址"
        value={window.location.origin + "/api/v1/org/auth/external/callback"}
        readOnly
      />
      {fields.map((field) => (
        <div key={field}>
          <TextField
            name={field}
            revalidate={field === secretField ? undefined : [secretField]}
            label={field}
            type={secretField === field ? "password" : "text"}
            defaultValue={secretField === field ? "" : current?.config?.[field]}
            autoComplete={secretField === field ? "new-password" : undefined}
            required={secretField !== field || !current}
          />
          {secretField === field && current && (
            <FieldDescription>
              已配置密钥，留空可保留现有密钥。
            </FieldDescription>
          )}
        </div>
      ))}
      <Field orientation="horizontal">
        <Switch
          id="provider-enabled"
          name="provider-enabled"
          defaultChecked={current?.enabled ?? false}
        />
        <FieldLabel htmlFor="provider-enabled">启用登录</FieldLabel>
      </Field>
    </ActionDialog>
  )
}

export function ExternalIdentityManagement({
  user,
  close,
}: {
  user: Member
  close: () => void
}) {
  const path = `/users/${user.id}/external-identities`
  const bindings = useResource<Provider[]>(path)
  const [selection, setSelection] = useState<Provider>()
  return (
    <>
      <ReadDialog title={`${memberName(user)}的第三方身份`} close={close}>
        {bindings.error ? (
          <ReadError error={bindings.error} retry={bindings.reload} />
        ) : bindings.loading ? (
          <Loading />
        ) : (
          <div className="grid gap-3">
            {!bindings.data?.length && (
              <p className="text-muted-foreground">暂无绑定</p>
            )}
            {bindings.data?.map((provider) => (
              <div
                key={provider}
                className="flex items-center justify-between gap-2"
              >
                <span>{providers[provider]?.label ?? provider}</span>
                <Button
                  variant="destructive"
                  size="sm"
                  onClick={() => setSelection(provider)}
                >
                  解除绑定
                </Button>
              </div>
            ))}
          </div>
        )}
        {selection && (
          <MessageDialog
            type="danger"
            title="解除第三方身份绑定？"
            content={`解除「${memberName(user)}」的${providers[selection]?.label ?? selection}绑定后，通过此绑定登录的会话将同时失效。`}
            confirmText="解除绑定"
            loadingText="正在解除…"
            onCancel={() => setSelection(undefined)}
            onConfirm={async () => {
              await write(`${path}/${selection}`, "DELETE")
              toast.add({ type: "success", title: "已解除第三方身份绑定" })
              setSelection(undefined)
              bindings.reload()
            }}
          />
        )}
      </ReadDialog>
    </>
  )
}

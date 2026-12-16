"use client"

import { useRef, useState, type ComponentProps } from "react"
import { useRouter } from "next/navigation"
import { Eye, EyeOff, UserRound } from "lucide-react"
import {
  clearAccessToken,
  errorMessage,
  getAccessToken,
  request,
} from "@/api/client"
import { useAccount } from "@/components/account-provider"
import { ValidatedForm, ValidatedField } from "@/components/validated-form"
import { Avatar, AvatarImage, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Field,
  FieldGroup,
  FieldLabel,
  FieldDescription,
} from "@/components/ui/field"
import { toast } from "@/components/ui/toast"
import {
  avatarFileTypes,
  uploadAvatar,
  profileUpdatedEvent,
  type CurrentUser,
} from "@/lib/profile"
import { currentPagePath, loginHref } from "@/lib/login-redirect"
import { profileSchema, profilePasswordSchema } from "./schemas"

export type FormStateProps = {
  busy: boolean
  setBusy: (value: boolean) => void
  setDirty: (value: boolean) => void
}

export function PortalProfileForm({
  user,
  busy,
  setBusy,
  setDirty,
}: FormStateProps & { user: CurrentUser }) {
  const { avatar } = useAccount()
  const picker = useRef<HTMLInputElement>(null)
  const [uploading, setUploading] = useState(false)
  const uploadLock = useRef(false)

  async function changeAvatar(file?: File) {
    if (!file || busy || uploadLock.current) return
    const token = getAccessToken()
    uploadLock.current = true
    setBusy(true)
    setUploading(true)
    try {
      await uploadAvatar(file)
      if (token !== getAccessToken()) return
      window.dispatchEvent(new Event(profileUpdatedEvent))
      toast.add({ type: "success", title: "头像已更新" })
    } catch (error) {
      toast.add({
        type: "error",
        title: error instanceof Error ? error.message : "头像上传失败",
      })
    } finally {
      uploadLock.current = false
      setBusy(false)
      setUploading(false)
    }
  }

  async function save(form: FormData) {
    if (busy) return
    const token = getAccessToken()
    setBusy(true)
    try {
      await request("/auth/profile", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username: user.username,
          displayName: String(form.get("displayName")).trim(),
          email: String(form.get("email")).trim(),
          phone: String(form.get("phone")).trim(),
        }),
      })
      if (token !== getAccessToken()) return
      setDirty(false)
      window.dispatchEvent(new Event(profileUpdatedEvent))
      toast.add({ type: "success", title: "个人资料已保存" })
    } catch (error) {
      throw new Error(errorMessage(error, "个人资料保存失败"))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="portal-profile-form m-4 space-y-6">
      <Field>
        <FieldLabel>头像</FieldLabel>
        <div className="flex flex-wrap items-center gap-4">
          <Avatar className="size-20">
            <AvatarImage src={avatar} alt="当前头像" />
            <AvatarFallback>
              <UserRound className="size-8" aria-hidden="true" />
            </AvatarFallback>
          </Avatar>
          <input
            ref={picker}
            type="file"
            hidden
            aria-label="选择头像"
            accept={avatarFileTypes}
            onChange={(event) => {
              const file = event.currentTarget.files?.[0]
              event.currentTarget.value = ""
              void changeAvatar(file)
            }}
          />
          <Button
            variant="outline"
            disabled={busy}
            onClick={() => picker.current?.click()}
          >
            {uploading ? "正在上传…" : "更换头像"}
          </Button>
        </div>
        <FieldDescription>支持 JPG、PNG、WebP，最大 8 MB</FieldDescription>
      </Field>
      <ValidatedForm
        schema={profileSchema}
        method="post"
        save={save}
        onChange={() => setDirty(true)}
      >
        <FieldGroup className="gap-6">
          <Field>
            <FieldLabel htmlFor="portal-username">登录账号</FieldLabel>
            <Input
              id="portal-username"
              value={user.username}
              readOnly
              autoComplete="username"
            />
          </Field>
          <ValidatedField name="displayName">
            {(input) => (
              <>
                <FieldLabel htmlFor="portal-displayName">姓名</FieldLabel>
                <Input
                  {...input}
                  id="portal-displayName"
                  defaultValue={user.displayName}
                  maxLength={64}
                  autoComplete="name"
                  disabled={busy}
                  required
                />
              </>
            )}
          </ValidatedField>
          <ValidatedField name="email">
            {(input) => (
              <>
                <FieldLabel htmlFor="portal-email">邮箱</FieldLabel>
                <Input
                  {...input}
                  id="portal-email"
                  type="email"
                  defaultValue={user.email ?? ""}
                  maxLength={128}
                  autoComplete="email"
                  disabled={busy}
                />
              </>
            )}
          </ValidatedField>
          <ValidatedField name="phone">
            {(input) => (
              <>
                <FieldLabel htmlFor="portal-phone">手机号</FieldLabel>
                <Input
                  {...input}
                  id="portal-phone"
                  type="tel"
                  defaultValue={user.phone}
                  maxLength={32}
                  autoComplete="tel"
                  disabled={busy}
                />
              </>
            )}
          </ValidatedField>
          <div className="flex justify-end pt-4">
            <Button
              className="portal-profile-submit"
              type="submit"
              disabled={busy}
            >
              {busy && !uploading ? "正在保存…" : "保存资料"}
            </Button>
          </div>
        </FieldGroup>
      </ValidatedForm>
    </div>
  )
}

export function PortalPasswordForm({
  busy,
  setBusy,
  setDirty,
}: FormStateProps) {
  const router = useRouter()
  async function save(form: FormData) {
    if (busy) return
    const token = getAccessToken()
    setBusy(true)
    try {
      await request("/auth/password", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          currentPassword: form.get("currentPassword"),
          newPassword: form.get("newPassword"),
        }),
      })
      if (token !== getAccessToken()) return
      setDirty(false)
      clearAccessToken()
      toast.add({ type: "success", title: "密码已修改，请重新登录" })
      router.replace(loginHref(currentPagePath()))
    } catch (error) {
      throw new Error(errorMessage(error, "修改密码失败"))
    } finally {
      setBusy(false)
    }
  }
  return (
    <ValidatedForm
      className="portal-profile-form m-4"
      schema={profilePasswordSchema}
      method="post"
      save={save}
      onChange={() => setDirty(true)}
    >
      <FieldGroup className="gap-6">
        <ValidatedField name="currentPassword">
          {(input) => (
            <>
              <FieldLabel htmlFor="portal-currentPassword">当前密码</FieldLabel>
              <PasswordInput
                {...input}
                id="portal-currentPassword"
                autoComplete="current-password"
                disabled={busy}
                required
              />
            </>
          )}
        </ValidatedField>
        <ValidatedField
          name="newPassword"
          revalidate={["confirmPassword"]}
          descriptionId="portal-password-rule"
        >
          {(input) => (
            <>
              <FieldLabel htmlFor="portal-newPassword">新密码</FieldLabel>
              <PasswordInput
                {...input}
                id="portal-newPassword"
                autoComplete="new-password"
                disabled={busy}
                required
              />
              <FieldDescription id="portal-password-rule">
                至少 8 位，包含字母和数字
              </FieldDescription>
            </>
          )}
        </ValidatedField>
        <ValidatedField name="confirmPassword">
          {(input) => (
            <>
              <FieldLabel htmlFor="portal-confirmPassword">
                确认新密码
              </FieldLabel>
              <PasswordInput
                {...input}
                id="portal-confirmPassword"
                autoComplete="new-password"
                disabled={busy}
                required
              />
            </>
          )}
        </ValidatedField>
        <div className="flex justify-end pt-4">
          <Button
            className="portal-profile-submit"
            type="submit"
            disabled={busy}
          >
            {busy ? "正在提交…" : "修改密码"}
          </Button>
        </div>
      </FieldGroup>
    </ValidatedForm>
  )
}

function PasswordInput(props: ComponentProps<typeof Input>) {
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOff : Eye
  return (
    <div className="relative">
      <Input
        {...props}
        type={visible ? "text" : "password"}
        className="pr-12"
      />
      <Button
        type="button"
        variant="ghost"
        size="icon"
        className="absolute inset-y-0 right-1 my-auto"
        aria-label={visible ? "隐藏密码" : "显示密码"}
        aria-controls={props.id}
        disabled={props.disabled}
        onClick={() => setVisible(!visible)}
      >
        <Icon aria-hidden="true" />
      </Button>
    </div>
  )
}

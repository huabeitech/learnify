"use client"

import { dialog } from "@/components/dialog"
import { currentPagePath, loginHref } from "@/lib/login-redirect"

import { ValidatedForm, ValidatedField } from "@/components/validated-form"
import { z } from "zod"
import {
  requiredText,
  optionalEmail,
  newPassword as passwordRule,
  mismatch,
} from "@/lib/account-validation"

import { useWorkspaceGuard } from "@/hooks/use-workspace-guard"
import { toast } from "@/components/ui/toast"
import { EyeIcon, EyeOffIcon, UserRoundIcon } from "lucide-react"
import { useRouter } from "next/navigation"
import { useEffect, useRef, useState } from "react"

import {
  clearAccessToken,
  errorMessage,
  getAccessToken,
  request,
  requestAvatar,
} from "@/api/client"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import {
  Field,
  FieldError,
  FieldDescription,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import {
  avatarFileTypes,
  profileUpdatedEvent,
  uploadAvatar,
  type CurrentUser,
} from "@/lib/profile"

type Section = "basic" | "security"
type Busy = "avatar" | "profile" | "password" | undefined
const tabClass =
  "h-full flex-none border-0 px-0 font-normal text-foreground after:bottom-[-1px]! after:bg-primary data-active:text-primary"
const profileInputClass = "border-input bg-background dark:bg-input/30"
const submitClass = "h-8 self-start px-[15px]"

export function ProfileSettings() {
  const router = useRouter()
  const [user, setUser] = useState<CurrentUser>()
  const [error, setError] = useState("")
  const [attempt, setAttempt] = useState(0)
  const [section, setSection] = useState<Section>("basic")
  const [busy, setBusy] = useState<Busy>()
  const [dirty, setDirty] = useState(false)
  useWorkspaceGuard(dirty || Boolean(busy))

  useEffect(() => {
    if (!dirty && !busy) return
    const confirmLeave = (event: BeforeUnloadEvent) => event.preventDefault()
    window.addEventListener("beforeunload", confirmLeave)
    return () => window.removeEventListener("beforeunload", confirmLeave)
  }, [dirty, busy])

  async function selectSection(next: Section) {
    if (busy || section === next) return
    if (
      dirty &&
      !(await dialog.confirm({
        type: "warning",
        destructive: true,
        title: "放弃资料修改？",
        content: "切换后，当前未保存的个人资料修改将丢失。",
        cancelText: "继续编辑",
        confirmText: "放弃修改",
      }))
    )
      return
    setDirty(false)
    setSection(next)
  }

  useEffect(() => {
    if (!getAccessToken()) {
      router.replace(loginHref(currentPagePath()))
      return
    }

    const controller = new AbortController()
    request<CurrentUser>("/auth/me", {
      signal: controller.signal,
      cache: "no-store",
    })
      .then((user) => {
        if (!controller.signal.aborted) setUser(user)
      })
      .catch((error: unknown) => {
        if (!controller.signal.aborted && getAccessToken()) {
          setError(errorMessage(error, "无法加载个人资料"))
        }
      })
    return () => controller.abort()
  }, [attempt, router])

  return (
    <section
      aria-label="个人设置"
      className="workspace-form min-w-0 p-1 md:p-2"
    >
      {error ? (
        <div className="grid gap-3">
          <FieldError>{error}</FieldError>
          <Button
            className="justify-self-start"
            variant="outline"
            onClick={() => {
              setError("")
              setAttempt((attempt) => attempt + 1)
            }}
          >
            重试
          </Button>
        </div>
      ) : !user ? (
        <Skeleton className="h-40 w-full" aria-label="正在加载个人资料" />
      ) : (
        <>
          <Tabs value={section} onValueChange={selectSection} className="gap-0">
            <TabsList
              variant="line"
              className="w-full justify-start gap-8 border-b border-sidebar-border p-0 group-data-horizontal/tabs:h-[46px]"
            >
              <TabsTrigger value="basic" className={tabClass}>
                基本资料
              </TabsTrigger>
              <TabsTrigger value="security" className={tabClass}>
                账号安全
              </TabsTrigger>
            </TabsList>
            <TabsContent value="basic" className="w-full max-w-[640px] pt-6">
              {section === "basic" && (
                <ProfileForm
                  user={user}
                  onUpdate={setUser}
                  busy={busy}
                  setBusy={setBusy}
                  setDirty={setDirty}
                />
              )}
            </TabsContent>
            <TabsContent value="security" className="w-full max-w-[640px] pt-6">
              {section === "security" && (
                <PasswordForm busy={busy} setBusy={setBusy} />
              )}
            </TabsContent>
          </Tabs>
        </>
      )}
    </section>
  )
}

function ProfileForm({
  user,
  onUpdate,
  busy,
  setBusy,
  setDirty,
}: {
  user: CurrentUser
  onUpdate: (user: CurrentUser) => void
  busy: Busy
  setBusy: (busy: Busy) => void
  setDirty: (dirty: boolean) => void
}) {
  const picker = useRef<HTMLInputElement>(null)
  const [avatar, setAvatar] = useState<{ source: string; url: string }>()
  const { avatarUrl } = user

  useEffect(() => {
    if (!avatarUrl) return

    const controller = new AbortController()
    let objectUrl: string | undefined
    requestAvatar(avatarUrl, controller.signal)
      .then((image) => {
        if (!image || controller.signal.aborted) return
        objectUrl = URL.createObjectURL(image)
        setAvatar({ source: avatarUrl, url: objectUrl })
      })
      .catch(() => null)

    return () => {
      controller.abort()
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    }
  }, [avatarUrl])

  function update(fields: Partial<CurrentUser>, message: string) {
    onUpdate({ ...user, ...fields })
    window.dispatchEvent(new Event(profileUpdatedEvent))
    toast.add({ type: "success", title: message })
  }

  async function changeAvatar(file?: File) {
    if (!file || busy) return
    setBusy("avatar")
    try {
      update({ avatarUrl: await uploadAvatar(file) }, "头像已更新")
    } catch (error) {
      toast.add({
        type: "error",
        title: error instanceof Error ? error.message : "头像上传失败",
      })
    } finally {
      setBusy(undefined)
    }
  }

  async function save(form: FormData) {
    if (busy) return
    const displayName = String(form.get("displayName")).trim()
    const email = String(form.get("email")).trim()
    const phone = String(form.get("phone")).trim()

    setBusy("profile")
    try {
      await request("/auth/profile", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          username: user.username,
          displayName,
          email,
          phone,
        }),
      })
      update({ displayName, email, phone }, "个人资料已保存")
      setDirty(false)
    } catch (error) {
      throw new Error(errorMessage(error, "个人资料保存失败"))
    } finally {
      setBusy(undefined)
    }
  }

  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center gap-4">
        <Avatar className="size-16">
          <AvatarImage
            src={avatar?.source === avatarUrl ? avatar.url : undefined}
            alt=""
          />
          <AvatarFallback>
            <UserRoundIcon className="size-7" aria-hidden="true" />
          </AvatarFallback>
        </Avatar>
        <input
          ref={picker}
          type="file"
          aria-label="选择头像"
          accept={avatarFileTypes}
          hidden
          onChange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ""
            void changeAvatar(file)
          }}
        />
        <Button
          variant="outline"
          disabled={!!busy}
          onClick={() => picker.current?.click()}
        >
          {busy === "avatar" ? "正在上传…" : "更换头像"}
        </Button>
      </div>
      <ValidatedForm
        schema={z.object({
          displayName: requiredText("请输入姓名"),
          email: optionalEmail,
        })}
        method="post"
        save={save}
        onChange={() => setDirty(true)}
      >
        <FieldGroup className="gap-6 [&_[data-slot=field-label]]:leading-[22px] [&_[data-slot=field-label]]:font-normal">
          <Field>
            <FieldLabel htmlFor="profile-username">登录账号</FieldLabel>
            <Input
              id="profile-username"
              className={profileInputClass}
              value={user.username}
              readOnly
            />
          </Field>
          <ValidatedField name="displayName">
            {(input) => (
              <>
                <FieldLabel htmlFor="displayName">姓名</FieldLabel>
                <Input
                  id="displayName"
                  {...input}
                  className={profileInputClass}
                  defaultValue={user.displayName}
                  maxLength={64}
                  autoComplete="name"
                  disabled={busy === "profile"}
                  required
                />
              </>
            )}
          </ValidatedField>
          <ValidatedField name="email">
            {(input) => (
              <>
                <FieldLabel htmlFor="profile-email">邮箱</FieldLabel>
                <Input
                  id="profile-email"
                  {...input}
                  className={profileInputClass}
                  type="email"
                  defaultValue={user.email ?? ""}
                  maxLength={128}
                  autoComplete="email"
                  disabled={busy === "profile"}
                />
              </>
            )}
          </ValidatedField>
          <Field>
            <FieldLabel htmlFor="phone">手机号</FieldLabel>
            <Input
              id="phone"
              name="phone"
              className={profileInputClass}
              type="tel"
              defaultValue={user.phone}
              maxLength={32}
              autoComplete="tel"
              disabled={busy === "profile"}
            />
          </Field>
          <Button type="submit" className={submitClass} disabled={!!busy}>
            {busy === "profile" ? "正在保存…" : "保存资料"}
          </Button>
        </FieldGroup>
      </ValidatedForm>
    </div>
  )
}

function PasswordForm({
  busy,
  setBusy,
}: {
  busy: Busy
  setBusy: (busy: Busy) => void
}) {
  const router = useRouter()

  async function save(form: FormData) {
    if (busy) return
    const currentPassword = String(form.get("currentPassword"))
    const newPassword = String(form.get("newPassword"))
    setBusy("password")
    try {
      await request("/auth/password", {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ currentPassword, newPassword }),
      })
      clearAccessToken()
      toast.add({ type: "success", title: "密码已修改，请重新登录" })
      router.replace(loginHref(currentPagePath()))
    } catch (error) {
      setBusy(undefined)
      throw new Error(errorMessage(error, "修改密码失败"))
    }
  }

  return (
    <ValidatedForm
      schema={z
        .object({
          currentPassword: z.string().min(1, "请输入当前密码"),
          newPassword: passwordRule,
          confirmPassword: z.string().min(1, "请再次输入密码"),
        })
        .refine((v) => v.newPassword === v.confirmPassword, mismatch)}
      method="post"
      save={save}
    >
      <FieldGroup className="gap-6 [&_[data-slot=field-label]]:leading-[22px] [&_[data-slot=field-label]]:font-normal">
        <ValidatedField name="currentPassword">
          {(input) => (
            <>
              <FieldLabel htmlFor="currentPassword">当前密码</FieldLabel>
              <PasswordInput
                id="currentPassword"
                {...input}
                disabled={Boolean(busy)}
                autoComplete="current-password"
                required
              />
            </>
          )}
        </ValidatedField>
        <ValidatedField
          name="newPassword"
          revalidate={["confirmPassword"]}
          descriptionId="password-rule"
        >
          {(input) => (
            <>
              <FieldLabel htmlFor="newPassword">新密码</FieldLabel>
              <PasswordInput
                id="newPassword"
                {...input}
                disabled={Boolean(busy)}
                autoComplete="new-password"
                minLength={8}
                required
              />
              <FieldDescription id="password-rule">
                至少 8 位，包含字母和数字
              </FieldDescription>
            </>
          )}
        </ValidatedField>
        <ValidatedField name="confirmPassword">
          {(input) => (
            <>
              <FieldLabel htmlFor="confirmPassword">确认新密码</FieldLabel>
              <PasswordInput
                id="confirmPassword"
                {...input}
                disabled={Boolean(busy)}
                autoComplete="new-password"
                required
              />
            </>
          )}
        </ValidatedField>
        <Button type="submit" className={submitClass} disabled={Boolean(busy)}>
          {busy ? "正在提交…" : "修改密码"}
        </Button>
      </FieldGroup>
    </ValidatedForm>
  )
}

function PasswordInput(props: React.ComponentProps<typeof Input>) {
  const [visible, setVisible] = useState(false)
  const Icon = visible ? EyeOffIcon : EyeIcon
  return (
    <div className="relative">
      <Input
        {...props}
        type={visible ? "text" : "password"}
        className={`${profileInputClass} pr-9`}
      />
      <Button
        type="button"
        variant="ghost"
        size="icon-sm"
        className="absolute inset-y-0 right-1 my-auto"
        aria-label={visible ? "隐藏密码" : "显示密码"}
        aria-controls={props.id}
        disabled={props.disabled}
        onClick={() => setVisible((value) => !value)}
      >
        <Icon />
      </Button>
    </div>
  )
}

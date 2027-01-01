import { MailReceipt } from "./mail-records"
import { PlanPicker } from "./billing"
import { AvatarEditor } from "@/components/avatar-editor"
import { DashboardFields } from "@/components/dashboard-content"
import { useEffect, useState, type FormEvent } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { ProjectDialog } from "@/components/project-dialog"
import { toast } from "@/components/ui/toast"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import {
  accountPath,
  adminAvatarSrc,
  updateStatus,
  admin,
  write,
  date,
  type Person,
  type Org,
} from "./api"
export type Edit =
  | { kind: "create" | "password" | "adminCreate" }
  | { kind: "rename" | "orgStatus"; org: Org }
  | {
      kind:
        | "adminEdit"
        | "adminReset"
        | "memberEdit"
        | "activationEmail"
        | "activationPassword"
        | "resend"
        | "member"
        | "reset"
        | "profile"
      user: Person
    }
function Member({ url }: { url: string }) {
  const { data: u, error, reload } = useResource<Person>(url, admin)
  if (!u) return error ? <Button onClick={reload}>重试</Button> : "加载中…"
  return (
    <DashboardFields
      rows={[
        ["姓名", u.displayName || "—"],
        ["用户名", u.username || "—"],
        ["所属组织", u.organizationName || "—"],
        ["所属部门", u.departmentName || "—"],
        ["角色", u.roleNames?.join("、") || "—"],
        ["邮箱", u.email || "—"],
        ["手机号", u.phone || "—"],
        ["最近登录", date(u.lastLoginAt) || "—"],
        ["创建时间", date(u.createdAt) || "—"],
      ]}
    />
  )
}
function randomPassword() {
  return "A7" + crypto.randomUUID().replaceAll("-", "").slice(0, 16)
}
function Password({
  single = false,
  generate,
  platform,
}: {
  single?: boolean
  generate: boolean
  platform: boolean
}) {
  const [password, set] = useState(() => (single ? randomPassword() : "")),
    [repeat, confirm] = useState(""),
    [show, toggle] = useState(false)
  return (
    <div className="grid gap-3">
      <div className="flex items-center justify-between">
        <span className="text-[13px] font-medium">
          {generate ? "初始密码" : "新密码"}
          <span className="text-destructive"> *</span>
        </span>
        <div>
          {generate && (
            <Button
              type="button"
              size="sm"
              variant="ghost"
              onClick={() => {
                const p = randomPassword()
                set(p)
                confirm(p)
                toggle(true)
              }}
            >
              随机生成
            </Button>
          )}
          {single && (
            <Button
              type="button"
              size="sm"
              variant="ghost"
              disabled={!password}
              onClick={async () => {
                await navigator.clipboard.writeText(password)
                toast.add({ type: "success", title: "已复制初始密码" })
              }}
            >
              复制
            </Button>
          )}
          <Button
            type="button"
            size="sm"
            variant="ghost"
            onClick={() => toggle(!show)}
          >
            {show ? "隐藏" : "显示"}
          </Button>
        </div>
      </div>
      <Input
        name="password"
        aria-label={generate ? "初始密码" : "新密码"}
        required
        minLength={8}
        type={show ? "text" : "password"}
        placeholder="至少 8 位，包含字母和数字"
        autoComplete="new-password"
        value={password}
        onChange={(e) => set(e.target.value)}
      />
      {!single && (
        <Input
          name="repeat"
          required
          type={show ? "text" : "password"}
          placeholder="确认密码"
          autoComplete="new-password"
          value={repeat}
          onChange={(e) => confirm(e.target.value)}
        />
      )}
      {generate && (
        <p className="text-xs text-muted-foreground">
          {platform
            ? "请通过安全渠道交付密码，并提醒管理员登录后修改。"
            : "登录后需先修改初始密码。"}
        </p>
      )}
    </div>
  )
}
export function Editor({
  edit,
  close,
  saved,
}: {
  edit: Edit
  close: () => void
  saved: () => void
}) {
  const [working, busy] = useState(false),
    [error, setError] = useState(""),
    [receipt, setReceipt] = useState(""),
    [visible, show] = useState(false)
  const [croppedAvatar, setCroppedAvatar] = useState<{
    image: Blob
    url: string
  }>()
  const croppedUrl = croppedAvatar?.url
  useEffect(() => {
    return () => {
      if (croppedUrl) URL.revokeObjectURL(croppedUrl)
    }
  }, [croppedUrl])
  const [mode, setMode] = useState("email")
  const [mailId, setMailId] = useState(0)
  const { kind } = edit
  const org = "org" in edit ? edit.org : undefined,
    user = "user" in edit ? edit.user : undefined
  const platform = kind.startsWith("admin")
  const accountForm =
    kind === "adminCreate" || kind === "adminEdit" || kind === "memberEdit"
  const creating = kind === "create" || kind === "adminCreate"
  const resetting = kind === "reset" || kind === "adminReset"
  const url = user ? accountPath(user) : ""
  const status = kind === "orgStatus"
  const disable = org?.enabled
  const action = disable ? "停用" : "启用"
  const single = kind === "activationPassword" || kind === "create"
  const title = mailId
    ? "激活邮件"
    : receipt
      ? "操作成功"
      : {
          resend: "重新发送激活邮件",
          activationEmail: "修改激活邮箱",
          activationPassword: "设置初始密码",
          adminCreate: "新增平台管理员",
          adminEdit: "编辑平台管理员",
          adminReset: "重置管理员密码",
          memberEdit: "编辑用户",
          create: "创建组织",
          rename: "编辑组织",
          reset: "重置密码",
          password: "修改密码",
          profile: "编辑资料",
          member: "用户详情",
          orgStatus: action + "组织",
        }[kind]
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (working) return
    const f = new FormData(e.currentTarget)
    const v = Object.fromEntries([...f].map(([k, x]) => [k, String(x)]))
    if (!single && v.password !== v.repeat)
      return setError("两次输入的密码不一致")
    if (
      v.password &&
      (!/\p{L}/u.test(v.password) ||
        !/\p{Nd}/u.test(v.password) ||
        new TextEncoder().encode(v.password).length > 72)
    )
      return setError("密码需包含字母和数字且不超过 72 字节")
    if (kind === "memberEdit" && !v.username.trim() && !v.email.trim())
      return setError("登录账号和邮箱至少填写一项")
    busy(true)
    setError("")
    try {
      switch (kind) {
        case "adminCreate":
        case "adminEdit":
        case "memberEdit":
          await write(
            creating ? "administrators" : url,
            creating ? "POST" : "PUT",
            {
              displayName: v.displayName,
              email:
                kind === "memberEdit" && v.email === (user?.email ?? "")
                  ? undefined
                  : v.email,
              phone: v.phone,
              username:
                kind === "memberEdit" &&
                v.username.trim() === (user?.username ?? "")
                  ? undefined
                  : v.username.trim(),
              ...(creating ? { password: v.password } : {}),
            }
          )
          break
        case "activationEmail":
        case "activationPassword":
        case "resend": {
          const action =
            kind === "activationEmail"
              ? "email"
              : kind === "activationPassword"
                ? "password"
                : "resend"
          const result = await admin<{ mailRecordId: number }>(
            url + "/activation/" + action,
            {
              method: action === "email" ? "PUT" : "POST",
              body: JSON.stringify({ email: v.email, password: v.password }),
            }
          )
          if (result.mailRecordId) {
            saved()
            setMailId(result.mailRecordId)
            return
          }
          break
        }
        case "create": {
          const result = await admin<{ mailRecordId?: number }>(
            "organizations",
            {
              method: "POST",
              body: JSON.stringify({
                activationMode: mode,
                planId: Number(v.planId),
                name: v.name,
                admin: {
                  username: v.username.trim(),
                  displayName: v.displayName,
                  email: v.email,
                  phone: v.phone,
                  password: v.password,
                },
              }),
            }
          )
          if (result.mailRecordId) {
            saved()
            setMailId(result.mailRecordId)
            return
          }
          break
        }
        case "rename":
          await write("organizations/" + org!.id, "PATCH", { name: v.name })
          break
        case "orgStatus":
          await updateStatus(org!, !disable)
          break
        case "adminReset":
        case "reset":
          await write(url + "/reset-password", "POST", {
            password: v.password,
          })
          break
        case "password":
          await write("auth/password", "PUT", {
            currentPassword: v.currentPassword,
            newPassword: v.password,
          })
          location.replace("/admin/login")
          return
        case "profile": {
          if (croppedAvatar) {
            await admin("auth/avatar", {
              method: "PUT",
              body: croppedAvatar.image,
            })
          }
          await write("auth/profile", "PUT", {
            displayName: v.displayName,
            phone: v.phone,
          })
          break
        }
      }
      saved()
      if (creating || resetting || kind === "activationPassword")
        setReceipt(
          [
            platform ? "平台管理员" : v.name || user?.organizationName,
            location.origin + (platform ? "/admin/login" : "/login"),
            platform || !(v.username?.trim() || user?.username)
              ? "登录邮箱 " + (v.email || user?.email)
              : "用户名 " + (v.username?.trim() || user?.username),
            "初始密码 " + v.password,
          ].join("\n")
        )
      else {
        toast.add({ type: "success", title: title + "成功" })
        close()
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "操作失败，请重试")
    } finally {
      busy(false)
    }
  }
  const field = (
    key: string,
    label: string,
    required = false,
    value = "",
    type = "text",
    maxLength = 64
  ) => (
    <label className="grid min-w-0 gap-1.5">
      <span className="font-medium">
        {label}
        {required && <span className="text-destructive"> *</span>}
      </span>
      <Input
        name={key}
        required={required}
        defaultValue={value}
        type={type}
        maxLength={maxLength}
        autoComplete={type === "password" ? "current-password" : "off"}
      />
    </label>
  )
  return (
    <ProjectDialog
      open
      title={title}
      size={kind === "create" ? "lg" : accountForm && !receipt ? "md" : "sm"}
      onOpenChange={(open) => {
        if (!open && !working) close()
      }}
      footer={
        <>
          <Button variant="outline" disabled={working} onClick={close}>
            {mailId || receipt || kind === "member" ? "关闭" : "取消"}
          </Button>
          {mailId ? null : receipt ? (
            <Button
              onClick={async () => {
                await navigator.clipboard.writeText(receipt)
                toast.add({ type: "success", title: "已复制登录信息" })
              }}
            >
              复制登录信息
            </Button>
          ) : (
            kind !== "member" && (
              <Button
                type="submit"
                form="platform-editor"
                disabled={working}
                variant={status && disable ? "destructive" : "default"}
              >
                {working
                  ? "提交中…"
                  : status
                    ? "确认" + action
                    : creating
                      ? "确认创建"
                      : resetting
                        ? "确认重置"
                        : kind === "resend"
                          ? "确认重发"
                          : kind === "activationEmail"
                            ? "保存并发送"
                            : "保存"}
              </Button>
            )
          )}
        </>
      }
    >
      {mailId ? (
        <MailReceipt close={close} id={mailId} created={kind === "create"} />
      ) : receipt ? (
        <div className="grid gap-3 text-sm">
          <pre className="break-all whitespace-pre-wrap">
            {visible
              ? receipt
              : receipt.replace(/初始密码 .+$/, "初始密码 ••••••••")}
          </pre>
          <Button variant="outline" onClick={() => show(!visible)}>
            {visible ? "隐藏" : "显示初始密码"}
          </Button>
          关闭后无法再次查看初始密码。
        </div>
      ) : kind === "member" ? (
        <Member url={url} />
      ) : (
        <form
          id="platform-editor"
          onSubmit={submit}
          className="grid min-w-0 gap-4 text-[13px]"
        >
          {kind === "activationEmail" && (
            <>
              {field("email", "新邮箱", true, "", "email", 128)}
              <p>
                当前邮箱为 {user?.email}
                。保存后将向新邮箱发送激活邮件，原链接立即失效。
              </p>
            </>
          )}
          {kind === "resend" && (
            <p className="wrap-anywhere">
              确认向 {user?.email} 重新发送激活邮件？之前的激活链接将立即失效。
            </p>
          )}
          {kind === "activationPassword" && (
            <p>
              为 {user?.username} 设置初始密码后将立即启用账号，原激活链接失效。
            </p>
          )}
          {kind === "create" && (
            <>
              <PlanPicker />
              <h3 className="font-semibold">组织信息</h3>
              {field("name", "组织名称", true, "", "text", 128)}
              <h3 className="border-t pt-4 font-semibold">首位组织管理员</h3>
              <div className="grid gap-3 sm:grid-cols-2">
                {field("username", "用户名", true, "", "text", 32)}
                {field("displayName", "姓名")}
                {field("email", "邮箱", mode === "email", "", "email", 128)}
                {field("phone", "手机号", false, "", "tel", 32)}
              </div>
              <fieldset className="grid gap-2">
                <legend className="mb-2 font-medium">账号开通方式</legend>
                <div className="flex flex-wrap gap-x-6">
                  {[
                    ["email", "发送激活邮件"],
                    ["password", "设置初始密码"],
                  ].map(([value, label]) => (
                    <label
                      key={value}
                      className="flex cursor-pointer items-center gap-2 max-sm:min-h-11"
                    >
                      <input
                        type="radio"
                        name="activationMode"
                        value={value}
                        checked={mode === value}
                        onChange={() => {
                          setMode(value)
                          setError("")
                        }}
                        className="accent-primary"
                      />
                      {label}
                    </label>
                  ))}
                </div>
                {mode === "email" && (
                  <p className="text-muted-foreground">
                    管理员将在邮箱中收到激活链接，需在 72
                    小时内自行设置登录密码。
                  </p>
                )}
              </fieldset>
            </>
          )}
          {accountForm && (
            <div className="grid gap-4 sm:grid-cols-2 sm:gap-x-5">
              {field(
                "username",
                kind === "memberEdit" ? "登录账号" : "用户名",
                kind !== "memberEdit",
                user?.username,
                "text",
                32
              )}
              {field(
                "email",
                kind === "memberEdit" ? "邮箱" : "登录邮箱",
                kind !== "memberEdit",
                user?.email ?? "",
                "email",
                128
              )}
              {field("displayName", "姓名", true, user?.displayName)}
              {field("phone", "手机号", false, user?.phone, "tel", 32)}
            </div>
          )}
          {kind === "rename" &&
            field("name", "组织名称", true, org?.name, "text", 128)}
          {kind === "profile" && (
            <>
              {field("displayName", "姓名", true, user?.displayName)}
              {field("phone", "手机号", false, user?.phone, "tel", 32)}
              <div className="grid gap-2">
                <span className="font-medium">头像</span>
                <AvatarEditor
                  src={croppedUrl ?? adminAvatarSrc(user?.avatarUrl)}
                  disabled={working}
                  deferred
                  onConfirm={(image) => {
                    setCroppedAvatar({ image, url: URL.createObjectURL(image) })
                  }}
                />
                {croppedAvatar && (
                  <p className="text-muted-foreground">
                    头像将在保存资料时更新。
                  </p>
                )}
              </div>
            </>
          )}
          {status && (
            <p className="break-all">
              确定{action}「{org?.name || user?.username || user?.displayName}
              」吗？
              {disable
                ? "现有登录会话将失效，相关业务数据将保留。"
                : "启用后允许重新登录。"}
            </p>
          )}
          {kind === "adminReset" && (
            <p className="break-all">
              重置「{user?.email}」的密码后，现有会话将失效。
            </p>
          )}
          {kind === "reset" && (
            <p>
              重置 {user?.organizationName} 的{" "}
              {user?.username || user?.displayName} 的密码后，现有会话将失效。
            </p>
          )}
          {kind === "password" &&
            field("currentPassword", "当前密码", true, "", "password", 72)}
          {((kind === "create" ? mode === "password" : creating) ||
            kind === "activationPassword" ||
            resetting ||
            kind === "password") && (
            <Password
              single={single}
              platform={platform}
              generate={kind !== "password"}
            />
          )}
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
        </form>
      )}
    </ProjectDialog>
  )
}

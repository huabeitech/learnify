import { useState, type FormEvent } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { ProjectDialog } from "@/components/project-dialog"
import { toast } from "@/components/ui/toast"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { admin, write, date, type Person, type Org } from "./api"
export type Edit =
  | { kind: "create" | "password" }
  | { kind: "rename" | "orgStatus"; org: Org }
  | { kind: "userStatus" | "member" | "reset" | "profile"; user: Person }
function Member({ url }: { url: string }) {
  const { data: u, error, reload } = useResource<Person>(url, admin)
  if (!u) return error ? <Button onClick={reload}>重试</Button> : "加载中…"
  return (
    <dl className="grid grid-cols-[6rem_1fr] gap-4">
      {Object.entries({
        姓名: u.displayName,
        用户名: u.username,
        所属单位: u.organizationName,
        所属部门: u.departmentName,
        角色: u.roleNames?.join("、"),
        邮箱: u.email,
        手机号: u.phone,
        最近登录: date(u.lastLoginAt),
        创建时间: date(u.createdAt),
      }).map(([k, v]) => (
        <div key={k} className="contents">
          <dt className="text-muted-foreground">{k}</dt>
          <dd className="break-all">{v || "—"}</dd>
        </div>
      ))}
    </dl>
  )
}
function Password({ generate }: { generate: boolean }) {
  const [password, set] = useState(""),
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
                const p =
                  "A7" + crypto.randomUUID().replaceAll("-", "").slice(0, 16)
                set(p)
                confirm(p)
                toggle(true)
              }}
            >
              随机生成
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
        required
        minLength={8}
        type={show ? "text" : "password"}
        placeholder="至少 8 位，包含字母和数字"
        autoComplete="new-password"
        value={password}
        onChange={(e) => set(e.target.value)}
      />
      <Input
        name="repeat"
        required
        type={show ? "text" : "password"}
        placeholder="确认密码"
        autoComplete="new-password"
        value={repeat}
        onChange={(e) => confirm(e.target.value)}
      />
      {generate && (
        <p className="text-xs text-muted-foreground">
          登录后需先修改初始密码。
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
  const { kind } = edit
  const org = "org" in edit ? edit.org : undefined,
    user = "user" in edit ? edit.user : undefined
  const url = "organizations/" + user?.organizationId + "/users/" + user?.id
  const status = kind === "orgStatus" || kind === "userStatus",
    disable = org?.enabled ?? user?.status === 1
  const action = disable ? "停用" : "启用"
  const title = receipt
    ? "操作成功"
    : {
        create: "开通单位",
        rename: "编辑单位",
        reset: "重置密码",
        password: "修改密码",
        profile: "编辑资料",
        member: "用户详情",
        orgStatus: action + "单位",
        userStatus: action + "用户",
      }[kind]
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (working) return
    const f = new FormData(e.currentTarget)
    const v = Object.fromEntries([...f].map(([k, x]) => [k, String(x)]))
    if (v.password !== v.repeat) return setError("两次输入的密码不一致")
    if (
      v.password &&
      (!/\p{L}/u.test(v.password) ||
        !/\p{Nd}/u.test(v.password) ||
        new TextEncoder().encode(v.password).length > 72)
    )
      return setError("密码需包含字母和数字且不超过 72 字节")
    busy(true)
    setError("")
    try {
      switch (kind) {
        case "create":
          await write("organizations", "POST", {
            name: v.name,
            code: v.code,
            admin: {
              username: v.username.trim(),
              displayName: v.displayName,
              email: v.email,
              phone: v.phone,
              password: v.password,
            },
          })
          break
        case "rename":
          await write("organizations/" + org!.id, "PATCH", { name: v.name })
          break
        case "orgStatus":
          await write("organizations/" + org!.id + "/status", "PATCH", {
            enabled: !disable,
          })
          break
        case "userStatus":
          await write(url + "/status", "PATCH", { status: disable ? 2 : 1 })
          break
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
          const file = f.get("avatar")
          if (file instanceof File && file.size)
            await admin("auth/avatar", { method: "PUT", body: file })
          await write("auth/profile", "PUT", {
            displayName: v.displayName,
            phone: v.phone,
          })
          break
        }
      }
      saved()
      if (kind === "create" || kind === "reset")
        setReceipt(
          [
            v.name || user?.organizationName,
            location.origin + "/login",
            "用户名 " + (v.username?.trim() || user?.username),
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
    <label className="grid gap-1.5">
      <span>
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
      size={kind === "create" ? "lg" : "sm"}
      onOpenChange={(open) => {
        if (!open && !working) close()
      }}
      footer={
        <>
          <Button variant="outline" disabled={working} onClick={close}>
            {receipt || kind === "member" ? "关闭" : "取消"}
          </Button>
          {receipt ? (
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
                    : kind === "create"
                      ? "确认开通"
                      : kind === "reset"
                        ? "确认重置"
                        : "保存"}
              </Button>
            )
          )}
        </>
      }
    >
      {receipt ? (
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
          {kind === "create" && (
            <>
              <h3 className="font-semibold">单位信息</h3>
              <div className="grid gap-3 sm:grid-cols-2">
                {field("name", "单位名称", true, "", "text", 128)}
                <label className="grid gap-1.5">
                  <span>
                    单位编码 <span className="text-destructive">*</span>
                  </span>
                  <Input
                    required
                    name="code"
                    pattern="[a-z0-9_\-]+"
                    placeholder="小写字母、数字、下划线或短横线"
                    maxLength={64}
                  />
                </label>
              </div>
              <h3 className="border-t pt-4 font-semibold">首位单位管理员</h3>
              <div className="grid gap-3 sm:grid-cols-2">
                {field("username", "用户名", true)}
                {field("displayName", "姓名")}
                {field("email", "邮箱", false, "", "email", 128)}
                {field("phone", "手机号", false, "", "tel", 32)}
              </div>
            </>
          )}
          {kind === "rename" &&
            field("name", "单位名称", true, org?.name, "text", 128)}
          {kind === "profile" && (
            <>
              {field("displayName", "姓名", true, user?.displayName)}
              {field("phone", "手机号", false, user?.phone, "tel", 32)}
              <label className="grid gap-2">
                头像（PNG，最大 512 × 512，1 MB）
                <Input name="avatar" type="file" accept="image/png" />
              </label>
            </>
          )}
          {status && (
            <p className="break-all">
              确定{action}「{org?.name || user?.username}」吗？
              {disable
                ? "现有登录会话将失效，相关业务数据将保留。"
                : "启用后允许重新登录。"}
            </p>
          )}
          {kind === "reset" && (
            <p>
              重置 {user?.organizationName} 的 {user?.username}{" "}
              的密码后，现有会话将失效。
            </p>
          )}
          {kind === "password" &&
            field("currentPassword", "当前密码", true, "", "password", 72)}
          {["create", "password", "reset"].includes(kind) && (
            <Password generate={kind !== "password"} />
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

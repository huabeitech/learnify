"use client"
import { useState } from "react"
import { usePathname } from "next/navigation"
import { useTheme } from "next-themes"
import {
  Building2,
  Users,
  BookOpen,
  ClipboardList,
  LayoutDashboard,
  ScrollText,
  UserRound,
  LogOut,
  SunMoon,
  X,
  Plus,
} from "lucide-react"
import { BrandLogo } from "@/components/brand-logo"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { cn } from "@/lib/utils"
import { admin, write, type Person } from "./api"
import { Directory, Unit, Audit } from "./records"
import { Editor, type Edit } from "./editor"

const menu = [
  ["/admin", "运营概览", LayoutDashboard],
  ["/admin/organizations", "单位管理", Building2],
  ["/admin/users", "用户管理", Users],
  ["/admin/logs", "操作日志", ScrollText],
  ["/admin/profile", "个人中心", UserRound],
] as const
const unit = /^\/admin\/organizations\/([1-9]\d*)$/
function title(path: string) {
  return (
    menu.find(([url]) => url === path)?.[1] ??
    (unit.test(path) ? "单位详情 #" + path.split("/").pop() : "")
  )
}
function Login() {
  const [error, setError] = useState(""),
    [busy, setBusy] = useState(false)
  return (
    <main className="grid min-h-dvh place-items-center bg-linear-to-br from-primary/10 via-background to-sky-500/10 p-4">
      <form
        className="rounded-xl grid w-full max-w-sm gap-5 border bg-background p-7 shadow-sm"
        onSubmit={async (e) => {
          e.preventDefault()
          if (busy) return
          setBusy(true)
          setError("")
          try {
            await write(
              "auth/login",
              "POST",
              Object.fromEntries(new FormData(e.currentTarget))
            )
            const next = new URLSearchParams(location.search).get("next") || ""
            location.replace(title(next) ? next : "/admin")
          } catch (e) {
            setError(e instanceof Error ? e.message : "登录失败")
            setBusy(false)
          }
        }}
      >
        <BrandLogo />
        <h1 className="text-xl font-semibold">平台管理后台</h1>
        <label className="grid gap-2 text-sm">
          管理员邮箱
          <Input
            name="email"
            required
            type="email"
            autoComplete="username"
            placeholder="请输入平台管理员邮箱"
          />
        </label>
        <label className="grid gap-2 text-sm">
          密码
          <Input
            name="password"
            required
            type="password"
            autoComplete="current-password"
            placeholder="请输入密码"
          />
        </label>
        {error && (
          <p className="text-sm text-destructive" role="alert">
            {error}
          </p>
        )}
        <Button disabled={busy} type="submit">
          {busy ? "登录中…" : "登录"}
        </Button>
      </form>
    </main>
  )
}
export function Platform() {
  const path = usePathname()
  if (path === "/admin/login") return <Login />
  return <Workspace path={path} />
}
function Workspace({ path }: { path: string }) {
  const me = useResource<Person>("auth/me", admin)
  const [tabs, setTabs] = useState<string[]>(["/admin"]),
    [edit, setEdit] = useState<Edit>(),
    [revision, refresh] = useState(0)
  const { resolvedTheme, setTheme } = useTheme()
  if (title(path) && !tabs.includes(path)) setTabs([...tabs, path])
  const user = me.data
  if (!user)
    return (
      <div className="p-8">
        {me.error ? (
          <ReadError error={me.error} retry={me.reload} />
        ) : (
          "正在验证身份…"
        )}
      </div>
    )
  const open = (url: string) => {
    if (url !== path) window.history.pushState(null, "", url)
  }
  const props = { open, edit: setEdit }
  const id = unit.exec(path)?.[1]
  return (
    <div className="flex h-dvh flex-col bg-muted/50 text-sm md:flex-row">
      <aside className="flex shrink-0 flex-col border-b bg-background md:w-48 md:border-r lg:w-56">
        <div className="flex items-center justify-between gap-3 px-4 py-3 md:block md:py-6">
          <BrandLogo className="w-28" />
          <div className="text-xs font-medium text-muted-foreground md:mt-3">
            平台管理后台
          </div>
        </div>
        <nav className="flex gap-1 overflow-auto px-2 pb-2 md:flex-col md:px-3">
          {menu.map(([url, label, Icon]) => (
            <button
              key={url}
              onClick={() => open(url)}
              className={cn(
                "flex shrink-0 items-center gap-2 rounded-md px-3 py-2.5 hover:bg-muted",
                (path === url || (id && url === "/admin/organizations")) &&
                  "bg-primary/10 font-medium text-primary"
              )}
            >
              <Icon size={16} />
              {label}
            </button>
          ))}
        </nav>
        <div className="mt-auto hidden border-t p-4 text-xs text-muted-foreground md:block">
          Learnify · 平台运营
        </div>
      </aside>
      <div className="flex min-h-0 min-w-0 flex-1 flex-col">
        <header className="flex items-center gap-1 border-b bg-background px-3 py-2">
          <div className="flex min-w-0 flex-1 gap-1 overflow-auto">
            {tabs.map((t) => (
              <div
                className={cn(
                  "flex shrink-0 items-center rounded-md px-2",
                  t === path
                    ? "bg-primary/10 text-primary"
                    : "text-muted-foreground hover:bg-muted"
                )}
                key={t}
              >
                <button className="py-2" onClick={() => open(t)}>
                  {title(t)}
                </button>
                {t !== "/admin" && (
                  <button
                    aria-label={"关闭" + title(t)}
                    className="ml-2 p-1"
                    onClick={() => {
                      setTabs(tabs.filter((v) => v !== t))
                      if (t === path) open("/admin")
                    }}
                  >
                    <X size={13} />
                  </button>
                )}
              </div>
            ))}
          </div>
          <Button
            variant="ghost"
            size="icon"
            aria-label="切换主题"
            onClick={() =>
              setTheme(resolvedTheme === "dark" ? "light" : "dark")
            }
          >
            <SunMoon />
          </Button>
          <button
            className="hidden max-w-40 truncate px-2 sm:block"
            onClick={() => open("/admin/profile")}
          >
            {user.displayName}
          </button>
          <Button
            variant="ghost"
            size="icon"
            aria-label="退出登录"
            onClick={async () => {
              await write("auth/logout", "POST", {})
              location.replace("/admin/login")
            }}
          >
            <LogOut />
          </Button>
        </header>
        <main className="min-h-0 flex-1 overflow-auto p-3 md:p-4">
          {!title(path) && (
            <Button onClick={() => open("/admin")}>返回运营概览</Button>
          )}
          {tabs.map((t) => (
            <section key={t} hidden={t !== path} className="h-full">
              {t === "/admin" ? (
                <Overview {...props} revision={revision} />
              ) : t === "/admin/profile" ? (
                <Profile user={user} edit={setEdit} />
              ) : t === "/admin/logs" ? (
                <Audit revision={revision} />
              ) : unit.test(t) ? (
                <Unit {...props} id={t.split("/").pop()!} revision={revision} />
              ) : (
                <Directory
                  {...props}
                  organizations={t === "/admin/organizations"}
                  revision={revision}
                />
              )}
            </section>
          ))}
        </main>
      </div>
      {edit && (
        <Editor
          edit={edit}
          close={() => setEdit(undefined)}
          saved={() => {
            refresh((v) => v + 1)
            me.reload()
          }}
        />
      )}
    </div>
  )
}
export type Actions = {
  open: (path: string) => void
  edit: (e: Edit) => void
  revision: number
}
function Overview({ open, edit, revision }: Actions) {
  const { data, error, reload } = useResource<Record<string, number>>(
    "overview?v=" + revision,
    admin
  )
  if (!data)
    return error ? <ReadError error={error} retry={reload} /> : "加载中…"
  return (
    <div className="grid gap-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-semibold">运营概览</h1>
        <Button onClick={() => edit({ kind: "create" })}>
          <Plus />
          开通单位
        </Button>
      </div>
      <div className="grid grid-cols-2 gap-3 xl:grid-cols-4">
        {(
          [
            ["单位总数", "organizations", Building2],
            ["单位用户", "users", Users],
            ["课程总数", "courses", BookOpen],
            ["正式考试", "exams", ClipboardList],
          ] as const
        ).map(([label, k, Icon]) => (
          <div key={k} className="rounded-lg border bg-background p-4">
            <div className="flex items-center justify-between text-muted-foreground">
              {label}
              <Icon size={18} />
            </div>
            <div className="mt-3 text-2xl font-semibold tabular-nums">
              {data[k]}
            </div>
          </div>
        ))}
      </div>
      {data.organizations === 0 ? (
        <div className="rounded-lg grid justify-items-center gap-3 border bg-background px-5 py-16 text-center">
          <Building2 size={32} className="text-muted-foreground" />
          <h2 className="text-lg font-medium">开通第一个单位</h2>
          <p className="text-muted-foreground">
            同时创建单位管理员，方便对方登录工作台并添加学员。
          </p>
          <Button variant="outline" onClick={() => edit({ kind: "create" })}>
            开始开通
          </Button>
        </div>
      ) : (
        <div className="rounded-lg border bg-background p-5">
          <h2 className="font-medium">单位运行情况</h2>
          <p className="my-3 text-muted-foreground">
            已启用 {data.enabled} 家 · 已停用{" "}
            {data.organizations - data.enabled} 家
          </p>
          <Button
            variant="outline"
            onClick={() => open("/admin/organizations")}
          >
            查看单位列表
          </Button>
        </div>
      )}
      <div className="h-[430px]">
        <Audit revision={revision} recent />
      </div>
    </div>
  )
}
function Profile({ user, edit }: { user: Person; edit: Actions["edit"] }) {
  return (
    <div className="rounded-lg grid max-w-2xl gap-5 border bg-background p-6">
      <h1 className="text-lg font-semibold">个人中心</h1>
      {user.avatarUrl && (
        <div
          className="size-16 rounded-full bg-cover"
          style={{
            backgroundImage:
              "url(/admin/api/auth/avatar/" +
              user.avatarUrl.split("/").pop() +
              ")",
          }}
        />
      )}
      {[
        ["姓名", user.displayName],
        ["管理员邮箱", user.email],
        ["手机号", user.phone],
      ].map(([k, v]) => (
        <div key={k} className="grid grid-cols-[6rem_1fr] break-all">
          <span className="text-muted-foreground">{k}</span>
          {v || "—"}
        </div>
      ))}
      <div className="flex flex-wrap gap-2">
        <Button onClick={() => edit({ kind: "profile", user })}>
          编辑资料
        </Button>
        <Button variant="outline" onClick={() => edit({ kind: "password" })}>
          修改密码
        </Button>
      </div>
    </div>
  )
}

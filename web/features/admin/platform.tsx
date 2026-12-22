"use client"
import { createContext, useContext, useState, type ReactNode } from "react"
import { usePathname, useRouter } from "next/navigation"
import { Building2, Users, BookOpen, ClipboardList, Plus } from "lucide-react"
import { WorkspaceShell } from "@/components/nav-main"
import { AccountMenu } from "@/components/nav-user"
import { WorkspaceTabs } from "@/components/dashboard/tab-workspace"
import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { LoginView } from "@/features/login/login-view"
import { CredentialsForm } from "@/components/login-form"
import { Button } from "@/components/ui/button"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useResource } from "@/hooks/use-dashboard-paged-list"

import { admin, write, type Person } from "./api"
import { Directory, Unit, Audit } from "./records"
import { Editor, type Edit } from "./editor"

const sections = [
  { href: "/admin", title: "运营概览" },
  { href: "/admin/organizations", title: "单位管理" },
  { href: "/admin/users", title: "用户管理" },
  { href: "/admin/logs", title: "操作日志" },
].map((item) => ({ title: item.title, items: [item], showSidebar: false }))
const unit = /^\/admin\/organizations\/([1-9]\d*)$/
function title(path: string) {
  if (path === "/admin/profile") return "个人资料"
  if (unit.test(path)) return "单位详情 #" + path.split("/").pop()
  return sections.find((section) => section.items[0].href === path)?.title
}

function AdminLogin({ layout }: { layout: "path" | "library" | "campus" }) {
  const [pending, setPending] = useState(false)
  async function submit(form: FormData) {
    setPending(true)
    try {
      await write("auth/login", "POST", {
        email: String(form.get("email")).trim(),
        password: form.get("password"),
      })
      const next = new URLSearchParams(location.search).get("next") || ""
      location.replace(title(next) ? next : "/admin")
    } catch (error) {
      setPending(false)
      throw error
    }
  }
  return (
    <CredentialsForm admin layout={layout} pending={pending} submit={submit} />
  )
}

const AdminContext = createContext<(Actions & { user: Person }) | null>(null)

export function Platform({ children }: { children: ReactNode }) {
  const path = usePathname()
  if (path === "/admin/login") return <LoginView form={AdminLogin} />
  return <Workspace path={path}>{children}</Workspace>
}
function avatar(user: Person) {
  return user.avatarUrl
    ? "/admin/api/auth/avatar/" + user.avatarUrl.split("/").pop()
    : undefined
}
function Workspace({ path, children }: { path: string; children: ReactNode }) {
  const router = useRouter()
  const me = useResource<Person>("auth/me", admin)
  const [loggingOut, setLoggingOut] = useState(false)
  const [edit, setEdit] = useState<Edit>()
  const [revision, refresh] = useState(0)
  async function logout() {
    setLoggingOut(true)
    try {
      await write("auth/logout", "POST", {})
      location.replace("/admin/login")
    } finally {
      setLoggingOut(false)
    }
  }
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
  const storageKey = "learnify.admin.tabs." + user.id
  return (
    <AdminContext.Provider
      value={{ user, open: (url) => router.push(url), edit: setEdit, revision }}
    >
      <WorkspaceShell
        home="/admin"
        homeLabel="平台管理后台"
        sections={sections}
        menuPath={unit.test(path) ? "/admin/organizations" : path}
        account={
          <AccountMenu
            name={user.displayName || user.email || "平台管理员"}
            email={user.email}
            avatar={avatar(user)}
            profileHref="/admin/profile"
            endSession={logout}
            loggingOut={loggingOut}
          />
        }
      >
        <WorkspaceTabs
          key={storageKey}
          storageKey={storageKey}
          home="/admin"
          title={title}
        >
          {children}
        </WorkspaceTabs>
      </WorkspaceShell>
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
    </AdminContext.Provider>
  )
}

export function PlatformPage() {
  const path = usePathname()
  return (
    <WorkspacePage path={path}>
      <Content path={path} />
    </WorkspacePage>
  )
}

function Content({ path }: { path: string }) {
  const context = useContext(AdminContext)
  if (!context) return null
  const { user, ...props } = context
  const id = unit.exec(path)?.[1]
  return (
    <div className="h-full text-sm">
      {path === "/admin" ? (
        <Overview {...props} />
      ) : path === "/admin/profile" ? (
        <Profile user={user} edit={props.edit} />
      ) : path === "/admin/logs" ? (
        <Audit revision={props.revision} />
      ) : id ? (
        <Unit {...props} id={id} />
      ) : title(path) ? (
        <Directory {...props} organizations={path === "/admin/organizations"} />
      ) : (
        <Button onClick={() => props.open("/admin")}>返回运营概览</Button>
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
    <div className="grid grid-cols-1 gap-3 md:gap-4">
      <div className="flex items-center justify-between">
        <h1 className="text-base font-semibold">运营概览</h1>
        <Button onClick={() => edit({ kind: "create" })}>
          <Plus />
          开通单位
        </Button>
      </div>
      <div className="grid grid-cols-2 gap-y-4 rounded-md bg-card py-4 md:grid-cols-4 md:py-5">
        {(
          [
            ["单位总数", "organizations", Building2],
            ["单位用户", "users", Users],
            ["课程总数", "courses", BookOpen],
            ["正式考试", "exams", ClipboardList],
          ] as const
        ).map(([label, k, Icon]) => (
          <div
            key={k}
            className="flex items-center justify-center gap-3 text-center xl:text-left"
          >
            <Icon className="hidden size-5 text-muted-foreground xl:block" />
            <div>
              <span className="text-muted-foreground">{label}</span>
              <div className="mt-1 text-xl font-semibold tabular-nums xl:text-2xl">
                {data[k]?.toLocaleString()}
              </div>
            </div>
          </div>
        ))}
      </div>
      {data.organizations === 0 ? (
        <div className="grid justify-items-center gap-3 rounded-md bg-card px-5 py-16 text-center text-card-foreground">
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
        <div className="rounded-md bg-card p-5 text-card-foreground">
          <h2 className="text-base font-semibold">单位运行情况</h2>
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
      <div className="h-[430px] min-w-0">
        <Audit revision={revision} recent />
      </div>
    </div>
  )
}
function Profile({ user, edit }: { user: Person; edit: Actions["edit"] }) {
  return (
    <div className="grid max-w-2xl gap-5 rounded-md bg-card p-6 text-card-foreground">
      <h1 className="text-lg font-semibold">个人资料</h1>
      {user.avatarUrl && (
        <div
          className="size-16 rounded-md bg-cover"
          style={{ backgroundImage: "url(" + avatar(user) + ")" }}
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

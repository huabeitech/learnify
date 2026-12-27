"use client"
import { createContext, useContext, useState, type ReactNode } from "react"
import { usePathname, useRouter } from "next/navigation"
import { Building2, Users, BookOpen, ClipboardList } from "lucide-react"
import { DashboardFields } from "@/components/dashboard-content"
import { AppSidebar } from "@/components/app-sidebar"
import { WorkspaceShell, WorkspaceHeader } from "@/components/nav-main"
import { AccountMenu } from "@/components/nav-user"
import { WorkspaceTabs } from "@/components/dashboard/tab-workspace"
import { WorkspacePage } from "@/components/dashboard/workspace-page"
import { LoginView } from "@/features/login/login-view"
import { CredentialsForm } from "@/components/login-form"
import { Button } from "@/components/ui/button"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useResource } from "@/hooks/use-dashboard-paged-list"

import { admin, adminAvatarSrc, write, type Person } from "./api"
import { Directory, Unit, Audit } from "./records"
import { Editor, type Edit } from "./editor"

import { Plans, Stats } from "./billing"
import { Applications } from "./applications"
const home = { href: "/admin", title: "运营概览" }
const sections = [
  { href: "/admin/applications", title: "入驻申请" },
  { href: "/admin/plans", title: "套餐管理" },
  { href: "/admin/token-stats", title: "AI 用量" },
  { href: "/admin/organizations", title: "组织管理" },
  { href: "/admin/users", title: "用户管理" },
  { href: "/admin/administrators", title: "平台管理员" },
  { href: "/admin/logs", title: "操作日志" },
]
const unit = /^\/admin\/organizations\/([1-9]\d*)$/
function title(path: string) {
  if (path === home.href) return home.title
  if (path === "/admin/profile") return "个人资料"
  if (unit.test(path)) return "组织详情 #" + path.split("/").pop()
  return sections.find((section) => section.href === path)?.title
}

function AdminLogin({ layout }: { layout: "path" | "library" | "campus" }) {
  const [pending, setPending] = useState(false)
  async function submit(form: FormData) {
    setPending(true)
    try {
      await write("auth/login", "POST", {
        account: String(form.get("account")).trim(),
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
function Workspace({ path, children }: { path: string; children: ReactNode }) {
  const router = useRouter()
  const me = useResource<Person>("auth/me", admin)
  const [loggingOut, setLoggingOut] = useState(false)
  const [edit, setEdit] = useState<Edit>()
  const [revision, setRevision] = useState(0)
  const pending = useResource<{ total: number }>(
    "trial-applications?status=pending&pageSize=1&v=" +
      revision +
      "&path=" +
      encodeURIComponent(path),
    admin
  )
  const refresh = () => setRevision((v) => v + 1)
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
      value={{
        user,
        open: (url) => router.push(url),
        edit: setEdit,
        revision,
        refresh,
      }}
    >
      <WorkspaceShell
        sidebar={
          <AppSidebar
            home={home}
            sections={[]}
            items={sections.map((item) =>
              item.href === "/admin/applications"
                ? { ...item, count: pending.data?.total }
                : item
            )}
            pathname={unit.test(path) ? "/admin/organizations" : path}
          />
        }
        header={
          <WorkspaceHeader
            title={title(path) ?? "平台管理"}
            account={
              <AccountMenu
                name={user.displayName || user.email || "平台管理员"}
                email={user.email}
                avatar={adminAvatarSrc(user.avatarUrl)}
                profileHref="/admin/profile"
                endSession={logout}
                loggingOut={loggingOut}
              />
            }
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
            refresh()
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
        <Overview edit={props.edit} revision={props.revision} />
      ) : path === "/admin/profile" ? (
        <Profile user={user} edit={props.edit} />
      ) : path === "/admin/logs" ? (
        <Audit revision={props.revision} />
      ) : path === "/admin/applications" ? (
        <Applications refresh={props.refresh} />
      ) : path === "/admin/plans" ? (
        <Plans />
      ) : path === "/admin/token-stats" ? (
        <Stats />
      ) : id ? (
        <Unit {...props} id={id} />
      ) : title(path) ? (
        <Directory
          {...props}
          currentAdminId={
            path === "/admin/administrators" ? user.id : undefined
          }
          organizations={path === "/admin/organizations"}
        />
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
  refresh: () => void
}
function Overview({ edit, revision }: Pick<Actions, "edit" | "revision">) {
  const { data, error, reload } = useResource<Record<string, number>>(
    "overview?v=" + revision,
    admin
  )
  if (!data)
    return error ? <ReadError error={error} retry={reload} /> : "加载中…"
  return (
    <div className="grid grid-cols-1 gap-3 text-[13px] md:gap-4 max-md:[&>div>button]:min-h-11">
      <div className="workspace-panel grid grid-cols-2 gap-y-4 md:grid-cols-4">
        {(
          [
            ["组织总数", "organizations", Building2],
            ["组织用户", "users", Users],
            ["课程总数", "courses", BookOpen],
            ["正式考试", "exams", ClipboardList],
          ] as const
        ).map(([label, k, Icon]) => (
          <div
            key={k}
            className="flex min-w-0 items-center justify-center gap-3 text-center even:border-l md:not-first:border-l xl:text-left"
          >
            <Icon className="hidden size-5 text-(--menu-icon) xl:block" />
            <div>
              <span className="text-muted-foreground">{label}</span>
              <div className="mt-1 text-xl font-semibold tabular-nums xl:text-[26px]">
                {data[k]?.toLocaleString()}
              </div>
            </div>
          </div>
        ))}
      </div>
      {data.organizations === 0 && (
        <div className="workspace-panel grid min-h-60 content-center justify-items-center gap-3 text-center">
          <Building2 size={32} className="text-muted-foreground" />
          <h2 className="text-lg font-medium">创建第一个组织</h2>
          <p className="text-muted-foreground">
            同时创建组织管理员，方便对方登录工作台并添加学员。
          </p>
          <Button variant="outline" onClick={() => edit({ kind: "create" })}>
            创建组织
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
    <div className="workspace-panel workspace-form grid max-w-2xl gap-4">
      {user.avatarUrl && (
        <div
          className="size-16 rounded-md bg-cover"
          style={{
            backgroundImage: "url(" + adminAvatarSrc(user.avatarUrl) + ")",
          }}
        />
      )}
      <DashboardFields
        rows={[
          ["姓名", user.displayName || "—"],
          ["管理员邮箱", user.email || "—"],
          ["手机号", user.phone || "—"],
        ]}
      />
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

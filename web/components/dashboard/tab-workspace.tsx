"use client"

import { dialog } from "@/components/dialog"
import {
  Activity,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react"
import Link from "next/link"
import { usePathname, useRouter, useSearchParams } from "next/navigation"
import { ContextMenu } from "@base-ui/react/context-menu"
import { Ellipsis, X } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { useWorkspacePreferences } from "./workspace-preferences"
import { WorkspacePages } from "./workspace-page"
import { WorkspaceGuards } from "@/hooks/use-workspace-guard"
import {
  canOpenDashboardPage,
  dashboardPages,
  dashboardHome,
} from "@/lib/dashboard-menu"
import type { CurrentUser } from "@/lib/profile"

export function dashboardTitle(path: string, profile: CurrentUser) {
  if (path === "/dashboard/profile") return "个人资料"
  const edit = /^\/dashboard\/exams\/papers\/([1-9]\d*)\/edit$/.exec(path)
  const page = dashboardPages.find(
    (p) => p.href === (edit ? "/dashboard/exams/papers" : path)
  )
  if (page && canOpenDashboardPage(profile, page))
    return edit ? "编辑试卷 · " + edit[1] : page.title
}

function pane(path: string, href = path) {
  return {
    path,
    href,
    content: null as ReactNode,
    visited: 0,
    generation: 0,
    guards: new Set<() => boolean>(),
  }
}

function hasUnsavedChanges(tab: ReturnType<typeof pane>) {
  return [...tab.guards].some((check) => check())
}

export function TabWorkspace({
  profile,
  children,
}: {
  profile: CurrentUser
  children: ReactNode
}) {
  const title = useCallback(
    (path: string) => dashboardTitle(path, profile),
    [profile]
  )
  const key =
    "learnify.dashboard.tabs." +
    JSON.stringify([profile.organizationName, profile.id ?? profile.username])
  return (
    <WorkspaceTabs home={dashboardHome.href} storageKey={key} title={title}>
      {children}
    </WorkspaceTabs>
  )
}

export function WorkspaceTabs({
  home,
  storageKey: key,
  title,
  children,
}: {
  home: string
  storageKey: string
  title: (path: string) => string | undefined
  children: ReactNode
}) {
  const { tabsEnabled } = useWorkspacePreferences()
  const pathname = usePathname()
  const router = useRouter()
  const search = useSearchParams().toString()
  const [tabs, setTabs] = useState(() => {
    if (!tabsEnabled) return []
    const restored = new Map<string, ReturnType<typeof pane>>()
    try {
      const saved: unknown = JSON.parse(sessionStorage.getItem(key) ?? "[]")
      if (Array.isArray(saved))
        for (const href of saved) {
          if (typeof href !== "string" || !href.startsWith(home)) continue
          const url = new URL(href, location.origin)
          if (url.origin === location.origin && title(url.pathname))
            restored.set(
              url.pathname,
              pane(url.pathname, url.pathname + url.search + url.hash)
            )
        }
    } catch {
      /* Storage can be unavailable. */
    }
    return [...restored.values()]
  })
  const allowed = Boolean(title(pathname))
  const visible = tabs.filter((t) => title(t.path))
  const activeLink = useRef<HTMLAnchorElement>(null)
  const register = useCallback(
    (path: string, content: ReactNode) => {
      if (!title(path)) return
      setTabs((previous) => {
        const existing = previous.find((t) => t.path === path)
        if (existing?.content === content) return previous
        if (!existing)
          return [...previous, { ...pane(path), content, visited: Date.now() }]
        return previous.map((t) => (t === existing ? { ...t, content } : t))
      })
    },
    [title]
  )
  useLayoutEffect(() => {
    if (tabsEnabled && !allowed) return
    function visit() {
      const href = location.pathname + location.search + location.hash
      setTabs((previous) => {
        // Keep the parent list while viewing a detail or editor, plus unsaved drafts.
        if (!tabsEnabled) {
          const parent = pathname.replace(/\/\d+(?:\/edit)?$/, "")
          return previous.filter(
            (t) =>
              t.path === pathname || t.path === parent || hasUnsavedChanges(t)
          )
        }
        return previous.map((t) =>
          t.path === pathname ? { ...t, href, visited: Date.now() } : t
        )
      })
    }
    visit()
    if (!tabsEnabled) return
    window.addEventListener("hashchange", visit)
    return () => window.removeEventListener("hashchange", visit)
  }, [pathname, search, allowed, tabsEnabled])
  useEffect(() => {
    activeLink.current?.scrollIntoView({ block: "nearest", inline: "nearest" })
  }, [pathname, tabs.length, tabsEnabled])
  useEffect(() => {
    try {
      if (tabsEnabled)
        sessionStorage.setItem(
          key,
          JSON.stringify(tabs.filter((t) => title(t.path)).map((t) => t.href))
        )
    } catch {
      /* Storage is optional. */
    }
    function guard(event: BeforeUnloadEvent) {
      if (tabs.some(hasUnsavedChanges)) event.preventDefault()
    }
    window.addEventListener("beforeunload", guard)
    return () => window.removeEventListener("beforeunload", guard)
  }, [tabs, key, title, tabsEnabled])

  async function approve(paths: string[], action: "刷新" | "关闭") {
    const dirty = visible.filter(
      (t) => paths.includes(t.path) && hasUnsavedChanges(t)
    )
    if (!dirty.length) return true
    const target =
      dirty.length === 1
        ? `「${title(dirty[0].path)}」`
        : `这 ${dirty.length} 个页签`
    return dialog.confirm({
      type: "warning",
      destructive: true,
      title: "放弃修改？",
      content: `${action}后，${target}中未保存的修改将丢失。`,
      cancelText: "取消",
      confirmText: "放弃修改",
    })
  }
  async function close(paths: string[]) {
    if (!(await approve(paths, "关闭"))) return
    const remaining = visible.filter((t) => !paths.includes(t.path))
    if (!remaining.some((t) => t.path === pathname)) {
      const recent = remaining.reduce<(typeof remaining)[number] | undefined>(
        (latest, tab) =>
          !latest || tab.visited > latest.visited ? tab : latest,
        undefined
      )
      router.replace(recent?.href ?? home)
    }
    setTabs(remaining)
  }
  function actions(path: string) {
    const others = visible.filter((t) => t.path !== path).map((t) => t.path)
    const right = visible
      .slice(visible.findIndex((t) => t.path === path) + 1)
      .map((t) => t.path)
    return [
      {
        label: "刷新页签",
        run: async () => {
          if (await approve([path], "刷新"))
            setTabs((prev) =>
              prev.map((t) =>
                t.path === path ? { ...t, generation: t.generation + 1 } : t
              )
            )
        },
      },
      { label: "关闭页签", run: () => close([path]) },
      {
        label: "关闭其他页签",
        disabled: !others.length,
        run: () => close(others),
      },
      {
        label: "关闭右侧页签",
        disabled: !right.length,
        run: () => close(right),
      },
    ]
  }
  return (
    <>
      {tabsEnabled && allowed && (
        <nav
          aria-label="已打开页面"
          className="flex h-11 shrink-0 items-center gap-2 border-b bg-background px-3 md:px-4"
        >
          <div className="no-scrollbar flex h-full min-w-0 flex-1 items-center gap-1.5 overflow-x-auto min-[360px]:max-md:gap-1">
            {visible.map((t) => (
              <ContextMenu.Root key={t.path}>
                <ContextMenu.Trigger className="workspace-page-tab">
                  <Link
                    ref={t.path === pathname ? activeLink : undefined}
                    aria-current={t.path === pathname ? "page" : undefined}
                    className="flex h-full scroll-mx-8 items-center rounded-md pr-1 pl-3 text-[13px] whitespace-nowrap focus-visible:outline-offset-[-2px] max-[360px]:px-3 min-[360px]:max-md:pr-0 min-[360px]:max-md:pl-2"
                    href={t.href}
                  >
                    {title(t.path)}
                  </Link>
                  <button
                    aria-label={"关闭" + title(t.path)}
                    className="mr-1 grid size-6 place-items-center rounded-sm opacity-70 hover:bg-foreground/10 hover:opacity-100 focus-visible:opacity-100 max-md:mr-0 max-md:size-8"
                    onClick={() => close([t.path])}
                  >
                    <X size={14} />
                  </button>
                </ContextMenu.Trigger>
                <ContextMenu.Portal>
                  <ContextMenu.Positioner className="z-50">
                    <ContextMenu.Popup
                      data-slot="context-menu-content"
                      className="rounded-md border bg-popover p-1 text-popover-foreground shadow-md"
                    >
                      {actions(t.path).map((a) => (
                        <ContextMenu.Item
                          className="rounded-sm px-2 py-1 text-sm data-highlighted:bg-accent data-disabled:opacity-50"
                          key={a.label}
                          disabled={a.disabled}
                          onClick={a.run}
                        >
                          {a.label}
                        </ContextMenu.Item>
                      ))}
                    </ContextMenu.Popup>
                  </ContextMenu.Positioner>
                </ContextMenu.Portal>
              </ContextMenu.Root>
            ))}
          </div>
          <DropdownMenu>
            <DropdownMenuTrigger
              className="grid size-8 shrink-0 place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground aria-expanded:bg-muted"
              aria-label="页签操作"
            >
              <Ellipsis size={18} />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {actions(pathname).map((a) => (
                <DropdownMenuItem
                  key={a.label}
                  disabled={a.disabled}
                  onClick={a.run}
                >
                  {a.label}
                </DropdownMenuItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
        </nav>
      )}
      <WorkspacePages.Provider value={allowed ? register : null}>
        <div
          className={
            allowed ? "contents" : "min-h-0 flex-1 overflow-auto p-3 md:p-4"
          }
        >
          {children}
        </div>
      </WorkspacePages.Provider>
      {visible
        .filter((t) => t.content)
        .map((t) => (
          <Activity
            key={t.path}
            mode={t.path === pathname ? "visible" : "hidden"}
          >
            <div
              key={t.generation}
              className="min-h-0 flex-1 overflow-auto overscroll-contain p-3 has-[>.workspace-flush]:p-0 md:p-4"
            >
              <WorkspaceGuards.Provider value={t.guards}>
                {t.content}
              </WorkspaceGuards.Provider>
            </div>
          </Activity>
        ))}
    </>
  )
}

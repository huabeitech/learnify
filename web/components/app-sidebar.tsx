"use client"

import Link from "next/link"
import {
  BookOpenIcon,
  PanelsTopLeftIcon,
  UserRoundCheckIcon,
  ClipboardListIcon,
  HistoryIcon,
  ClipboardPenLineIcon,
  FilesIcon,
  FileUpIcon,
  ListChecksIcon,
  ListIndentDecreaseIcon,
  ListIndentIncreaseIcon,
  NetworkIcon,
  ShieldCheckIcon,
  TagsIcon,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar"

const icons = new Map([
  ["课程列表", BookOpenIcon],
  ["AI 课件", PanelsTopLeftIcon],
  ["课程指派", UserRoundCheckIcon],
  ["学习记录", HistoryIcon],
  ["考试记录", HistoryIcon],
  ["考试管理", ClipboardListIcon],
  ["题库管理", ListChecksIcon],
  ["知识点", TagsIcon],
  ["试卷管理", FilesIcon],
  ["试卷导入", FileUpIcon],
  ["练习管理", ClipboardPenLineIcon],
  ["组织架构", NetworkIcon],
  ["权限管理", ShieldCheckIcon],
])

export function AppSidebar({
  items,
  pathname,
}: {
  items: { href: string; title: string; sidebarTitle?: string }[]
  pathname: string
}) {
  const { open, setOpen, setOpenMobile } = useSidebar()

  const ToggleIcon = open ? ListIndentDecreaseIcon : ListIndentIncreaseIcon

  return (
    <Sidebar
      collapsible="icon"
      className="top-(--dashboard-header-height) h-[calc(100svh-var(--dashboard-header-height))] border-sidebar-border bg-sidebar"
    >
      <SidebarContent>
        <SidebarGroup className="px-3 py-3 group-data-[collapsible=icon]:px-2">
          <nav aria-label="二级菜单">
            <SidebarMenu className="gap-1">
              {items.map(({ href, title, sidebarTitle = title }) => {
                const active = pathname === href
                const Icon = icons.get(sidebarTitle)
                return (
                  <SidebarMenuItem key={href}>
                    <SidebarMenuButton
                      isActive={active}
                      className="h-10 gap-2.5 px-3 text-sidebar-foreground group-data-[collapsible=icon]:size-auto! group-data-[collapsible=icon]:min-h-[50px] group-data-[collapsible=icon]:min-w-full group-data-[collapsible=icon]:flex-col group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:gap-[3px] group-data-[collapsible=icon]:px-1! group-data-[collapsible=icon]:py-1.5! group-data-[collapsible=icon]:text-center group-data-[collapsible=icon]:text-xs hover:bg-[color:var(--nav-hover-bg)] hover:text-[color:var(--nav-selected-text)] data-active:bg-[color:var(--nav-selected-bg)] data-active:text-[color:var(--nav-selected-text)] data-active:hover:bg-[color:var(--nav-selected-bg)] data-active:hover:text-[color:var(--nav-selected-text)]"
                      tooltip={sidebarTitle}
                      render={
                        <Link
                          href={href}
                          aria-current={active ? "page" : undefined}
                        />
                      }
                      onClick={() => setOpenMobile(false)}
                    >
                      {Icon && <Icon />}
                      <span className="max-w-full leading-4">
                        {sidebarTitle}
                      </span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                )
              })}
            </SidebarMenu>
          </nav>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter className="hidden px-3 pb-3 group-data-[collapsible=icon]:px-2 md:flex">
        <Button
          variant="ghost"
          type="button"
          aria-label={open ? "收起侧栏" : "展开侧栏"}
          aria-expanded={open}
          className="h-11 w-full text-sidebar-foreground hover:bg-sidebar-accent hover:text-sidebar-foreground aria-expanded:bg-transparent aria-expanded:hover:bg-sidebar-accent dark:hover:bg-sidebar-accent"
          onClick={() => setOpen(!open)}
        >
          <ToggleIcon className="size-[18px]" />
        </Button>
      </SidebarFooter>
    </Sidebar>
  )
}

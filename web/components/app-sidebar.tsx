"use client"

import Image from "next/image"
import { BrandLogo } from "@/components/brand-logo"
import { cn } from "@/lib/utils"

import Link from "next/link"
import {
  Building2Icon,
  PackageIcon,
  ChartNoAxesCombinedIcon,
  UsersIcon,
  BookOpenIcon,
  PanelsTopLeftIcon,
  UserRoundCheckIcon,
  ClipboardListIcon,
  HistoryIcon,
  FileClockIcon,
  type LucideIcon,
  ClipboardPenLineIcon,
  FilesIcon,
  FileUpIcon,
  ListChecksIcon,
  FilePenLineIcon,
  LayoutDashboardIcon,
  GraduationCapIcon,
  XIcon,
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
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar"

const icons: Record<string, LucideIcon> = {
  运营概览: LayoutDashboardIcon,
  入驻申请: ClipboardListIcon,
  套餐管理: PackageIcon,
  "AI 用量": ChartNoAxesCombinedIcon,
  组织管理: Building2Icon,
  用户管理: UsersIcon,
  平台管理员: ShieldCheckIcon,
  操作日志: HistoryIcon,
  首页: LayoutDashboardIcon,
  学员端: GraduationCapIcon,
  证书列表: ShieldCheckIcon,
  发放规则: ListChecksIcon,
  发放记录: FileClockIcon,
  课程列表: BookOpenIcon,
  "AI 课件": PanelsTopLeftIcon,
  课程指派: UserRoundCheckIcon,
  学习记录: HistoryIcon,
  考试记录: FileClockIcon,
  考试管理: ClipboardListIcon,
  题库管理: ListChecksIcon,
  "AI 出题": FilePenLineIcon,
  知识点: TagsIcon,
  试卷管理: FilesIcon,
  试卷导入: FileUpIcon,
  练习管理: ClipboardPenLineIcon,
  组织架构: NetworkIcon,
  权限管理: ShieldCheckIcon,
}

type MenuItem = {
  count?: number
  href: string
  title: string
  sidebarTitle?: string
}

function NavigationItem({
  item,
  active = false,
  external = false,
}: {
  item: MenuItem
  active?: boolean
  external?: boolean
}) {
  const { setOpenMobile } = useSidebar()
  const label = item.sidebarTitle ?? item.title
  const Icon = icons[label]
  return (
    <SidebarMenuItem>
      <SidebarMenuButton
        isActive={active}
        tooltip={label}
        className={cn(
          "relative h-11 gap-3 rounded-[4px] px-[13px] text-(--menu-text) hover:bg-muted hover:text-foreground min-[901px]:h-(--workspace-menu-height) [&_svg]:size-[18px]",
          "group-data-[collapsible=icon]:h-(--workspace-menu-height)! group-data-[collapsible=icon]:w-full! group-data-[collapsible=icon]:justify-center",
          "data-active:bg-(--nav-selected-bg) data-active:font-semibold data-active:text-(--nav-selected-text) data-active:hover:bg-(--nav-selected-bg) data-active:hover:text-(--nav-selected-text)",
          active &&
            "before:absolute before:left-0 before:h-[18px] before:w-[3px] before:rounded-r-xs before:bg-(--menu-marker)"
        )}
        render={
          <Link
            href={item.href}
            aria-current={active ? "page" : undefined}
            aria-label={label}
            target={external ? "_blank" : undefined}
            rel={external ? "noopener noreferrer" : undefined}
          />
        }
        onClick={() => setOpenMobile(false)}
      >
        {Icon && (
          <Icon
            strokeWidth={active ? 2 : 1.75}
            className={active ? "" : "text-(--menu-icon)"}
          />
        )}
        <span className="group-data-[collapsible=icon]:hidden">{label}</span>
        {!!item.count && (
          <span className="ml-auto rounded-full bg-primary px-2 text-xs text-primary-foreground group-data-[collapsible=icon]:hidden">
            {item.count}
          </span>
        )}
      </SidebarMenuButton>
    </SidebarMenuItem>
  )
}

export function AppSidebar({
  home,
  items = [],
  showLearnerLink = false,
  sections,
  pathname,
}: {
  home: MenuItem
  items?: MenuItem[]
  showLearnerLink?: boolean
  sections: { title: string; items: MenuItem[] }[]
  pathname: string
}) {
  const { setOpenMobile, isMobile } = useSidebar()
  return (
    <Sidebar collapsible="icon" className="border-border">
      <SidebarHeader className="h-[60px] shrink-0 flex-row items-center justify-between border-b px-5 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0">
        <Link
          href={home.href}
          aria-label="青禾学院首页"
          className="flex h-11 items-center"
          onClick={() => setOpenMobile(false)}
        >
          <BrandLogo
            decorative
            className="group-data-[collapsible=icon]:hidden"
          />
          <Image
            src="/brand/logo.svg"
            alt=""
            width={32}
            height={32}
            className="hidden group-data-[collapsible=icon]:block"
          />
        </Link>
        {isMobile && (
          <Button
            variant="ghost"
            size="icon"
            className="size-11"
            aria-label="收起侧栏"
            onClick={() => setOpenMobile(false)}
          >
            <XIcon />
          </Button>
        )}
      </SidebarHeader>
      <SidebarContent className="overscroll-contain px-3 py-2 group-data-[collapsible=icon]:overflow-y-auto group-data-[collapsible=icon]:px-2.5">
        <nav
          aria-label="管理菜单"
          className="space-y-[clamp(6px,3svh-12px,12px)]"
        >
          <SidebarMenu>
            {[home, ...items].map((item) => (
              <NavigationItem
                key={item.href}
                item={item}
                active={pathname === item.href}
              />
            ))}
          </SidebarMenu>
          {sections.map((section) => (
            <SidebarGroup key={section.title} className="p-0">
              <SidebarGroupLabel
                render={<h2 />}
                className="h-[clamp(20px,3.3svh,24px)] px-[13px] text-[13px] text-muted-foreground group-data-[collapsible=icon]:hidden"
              >
                {section.title}
              </SidebarGroupLabel>
              <SidebarMenu aria-label={section.title}>
                {section.items.map((item) => (
                  <NavigationItem
                    key={item.href}
                    item={item}
                    active={pathname === item.href}
                  />
                ))}
              </SidebarMenu>
            </SidebarGroup>
          ))}
        </nav>
      </SidebarContent>
      {showLearnerLink && (
        <SidebarFooter className="shrink-0 border-t px-3 py-[9px] group-data-[collapsible=icon]:px-2.5">
          <SidebarMenu>
            <NavigationItem
              item={{ title: "学员端", href: "/learn" }}
              external
            />
          </SidebarMenu>
        </SidebarFooter>
      )}
    </Sidebar>
  )
}

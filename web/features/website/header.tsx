"use client"

import Link from "next/link"
import { useEffect, useState } from "react"
import { ArrowRight, ChevronDown, ChevronRight, Menu, X } from "lucide-react"

import { BrandLogo } from "@/components/brand-logo"
import { Button, buttonVariants } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { cn } from "@/lib/utils"
import { platformFeatures } from "./platform-features"

const sectionLinks = [
  { href: "#scenarios", label: "培训场景" },
  { href: "#workspaces", label: "平台入口" },
]

function WorkspaceLinks({ onNavigate }: { onNavigate?: () => void }) {
  return (
    <>
      <Link
        href="/dashboard"
        onClick={onNavigate}
        className={cn(
          buttonVariants({ variant: "outline" }),
          "min-h-11 px-4 xl:min-h-8"
        )}
      >
        单位管理端
      </Link>
      <Link
        href="/learn"
        onClick={onNavigate}
        className={cn(buttonVariants(), "min-h-11 px-4 xl:min-h-8")}
      >
        进入学员端
        <ArrowRight data-icon="inline-end" aria-hidden="true" />
      </Link>
    </>
  )
}

type NavigationProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
  goToSection: (href: string) => void
  finalFocus?: () => HTMLElement | null
}

function DesktopNavigation({
  open,
  onOpenChange,
  goToSection,
  finalFocus,
}: NavigationProps) {
  return (
    <nav aria-label="官网导航" className="hidden items-center gap-1 xl:flex">
      <DropdownMenu modal={false} open={open} onOpenChange={onOpenChange}>
        <DropdownMenuTrigger
          openOnHover
          closeDelay={120}
          render={<Button variant="ghost" />}
        >
          平台功能
          <ChevronDown data-icon="inline-end" aria-hidden="true" />
        </DropdownMenuTrigger>
        <DropdownMenuContent
          align="start"
          sideOffset={10}
          finalFocus={finalFocus}
          className="w-68 p-1.5"
        >
          <DropdownMenuGroup>
            {platformFeatures.map(
              ({ title, description, href, icon: Icon }) => (
                <DropdownMenuItem
                  key={href}
                  render={<Link href={href} />}
                  className="gap-3 px-3 py-2.5"
                >
                  <Icon
                    aria-hidden="true"
                    className="text-(--nav-selected-text)"
                  />
                  <span className="grid gap-0.5">
                    <span className="font-medium">{title}</span>
                    <span className="text-xs text-muted-foreground">
                      {description}
                    </span>
                  </span>
                </DropdownMenuItem>
              )
            )}
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem
              render={<a href="#features" />}
              onClick={() => goToSection("#features")}
              className="justify-between px-3 py-2.5"
            >
              查看全部功能
              <ArrowRight aria-hidden="true" />
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
      {sectionLinks.map(({ href, label }) => (
        <a
          key={href}
          href={href}
          className={buttonVariants({ variant: "ghost" })}
        >
          {label}
        </a>
      ))}
    </nav>
  )
}

function MobileNavigation({
  open,
  onOpenChange,
  goToSection,
  finalFocus,
}: NavigationProps) {
  const close = () => onOpenChange(false)

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetTrigger
        aria-label="打开官网导航"
        render={<Button variant="ghost" size="icon" className="size-11" />}
      >
        <Menu aria-hidden="true" className="size-5" />
      </SheetTrigger>
      <SheetContent
        side="top"
        showCloseButton={false}
        finalFocus={finalFocus}
        className="max-h-dvh gap-0 data-[side=top]:h-dvh lg:data-[side=top]:h-auto"
      >
        <div className="flex h-14 shrink-0 items-center justify-between border-b px-4 sm:px-5 lg:h-16">
          <SheetTitle className="sr-only">官网导航</SheetTitle>
          <Link
            href="/"
            onClick={close}
            aria-label="青禾学院官网首页"
            className="inline-flex min-h-11 items-center rounded-sm focus-visible:outline-2"
          >
            <BrandLogo decorative />
          </Link>
          <SheetClose
            aria-label="关闭官网导航"
            render={<Button variant="ghost" size="icon" className="size-11" />}
          >
            <X aria-hidden="true" className="size-5" />
          </SheetClose>
        </div>
        <nav
          aria-label="官网栏目"
          className="min-h-0 flex-1 overflow-y-auto px-5 py-3"
        >
          <a
            href="#features"
            onClick={() => goToSection("#features")}
            className="flex min-h-12 items-center justify-between rounded-sm font-medium hover:text-(--nav-selected-text) focus-visible:outline-2"
          >
            平台功能 <ChevronRight className="size-4" aria-hidden="true" />
          </a>
          <ul className="mb-3 grid grid-cols-2 gap-1">
            {platformFeatures.map(({ href, title, icon: Icon }) => (
              <li key={href}>
                <Link
                  href={href}
                  onClick={close}
                  className="flex min-h-12 items-center gap-3 rounded-sm bg-muted/60 px-3 hover:bg-muted focus-visible:outline-2"
                >
                  <Icon
                    className="size-4 text-(--nav-selected-text)"
                    aria-hidden="true"
                  />
                  {title}
                </Link>
              </li>
            ))}
          </ul>
          {sectionLinks.map(({ href, label }) => (
            <a
              key={href}
              href={href}
              onClick={() => goToSection(href)}
              className="flex min-h-14 items-center justify-between border-t font-medium hover:text-(--nav-selected-text) focus-visible:outline-2"
            >
              {label} <ChevronRight className="size-4" aria-hidden="true" />
            </a>
          ))}
        </nav>
        <div className="grid shrink-0 grid-cols-2 gap-2 border-t px-5 py-4">
          <WorkspaceLinks onNavigate={close} />
        </div>
      </SheetContent>
    </Sheet>
  )
}

export function WebsiteHeader() {
  const [panel, setPanel] = useState<"features" | "mobile" | null>(null)
  const [sectionId, setSectionId] = useState<string | null>(null)

  function changePanel(next: typeof panel) {
    if (next) setSectionId(null)
    setPanel(next)
  }

  function goToSection(href: string) {
    setSectionId(href.slice(1))
    setPanel(null)
  }

  // An in-page link should leave keyboard focus at the section it opened.
  const finalFocus = sectionId
    ? () => document.getElementById(sectionId)
    : undefined

  useEffect(() => {
    const desktop = window.matchMedia("(min-width: 80rem)")
    const closePanel = () => setPanel(null)
    desktop.addEventListener("change", closePanel)
    return () => desktop.removeEventListener("change", closePanel)
  }, [])

  return (
    <header className="sticky top-0 z-20 h-14 border-b bg-background lg:h-16 xl:h-14">
      <div className="mx-auto flex h-full max-w-7xl items-center justify-between px-4 sm:px-5 xl:grid xl:grid-cols-[1fr_auto_1fr] xl:px-4">
        <Link
          href="/"
          aria-label="青禾学院官网首页"
          aria-current="page"
          className="inline-flex min-h-11 w-fit items-center rounded-sm focus-visible:outline-2"
        >
          <BrandLogo decorative />
        </Link>
        <DesktopNavigation
          open={panel === "features"}
          onOpenChange={(open) => changePanel(open ? "features" : null)}
          goToSection={goToSection}
          finalFocus={finalFocus}
        />
        <div className="flex items-center gap-2 justify-self-end">
          <div className="hidden items-center gap-2 lg:flex">
            <WorkspaceLinks />
          </div>
          <div className="xl:hidden">
            <MobileNavigation
              open={panel === "mobile"}
              onOpenChange={(open) => changePanel(open ? "mobile" : null)}
              goToSection={goToSection}
              finalFocus={finalFocus}
            />
          </div>
        </div>
      </div>
    </header>
  )
}

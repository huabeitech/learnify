"use client"

import { useState } from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { ExternalLinkIcon, Menu } from "lucide-react"
import { useAccount } from "@/components/account-provider"
import { BrandLogo } from "@/components/brand-logo"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { PortalAccountMenu } from "./account-menu"
import { portalNavigation } from "./navigation"

export function PortalNavigation({ onSelect }: { onSelect?: () => void }) {
  const { profile } = useAccount()
  const pathname = usePathname()
  return (
    <nav
      aria-label="学员端导航"
      className="portal-user-nav grid gap-1.5 rounded-md bg-background p-2.5"
    >
      {portalNavigation(profile).map(({ label, href, icon: Icon, newTab }) => (
        <Link
          key={href}
          href={href}
          target={newTab ? "_blank" : undefined}
          rel={newTab ? "noopener noreferrer" : undefined}
          aria-current={pathname === href ? "page" : undefined}
          onClick={onSelect}
          className="flex min-h-11 items-center gap-3 rounded-md px-4 text-[15px] font-medium focus-visible:ring-2 focus-visible:ring-ring"
        >
          <Icon className="size-[18px]" aria-hidden="true" />
          {label}
          {newTab && (
            <ExternalLinkIcon className="ml-auto size-3.5" aria-hidden="true" />
          )}
        </Link>
      ))}
    </nav>
  )
}

export function PortalHeader({
  showDesktopMenu,
}: {
  showDesktopMenu: boolean
}) {
  const [open, setOpen] = useState(false)
  return (
    <header className="portal-header sticky top-0 z-50 w-full border-b backdrop-blur">
      <div className="portal-header-inner container mx-auto flex items-center gap-2 px-3 md:px-4">
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger
            aria-label="打开学习导航"
            className={`-ml-2 grid size-11 place-items-center rounded-md hover:bg-muted ${showDesktopMenu ? "" : "xl:hidden"}`}
          >
            <Menu aria-hidden="true" className="size-5" />
          </SheetTrigger>
          <SheetContent
            side="left"
            className="max-w-72 gap-0 overflow-y-auto bg-background pb-[env(safe-area-inset-bottom)] [&_[data-slot=sheet-close]]:top-1.5 [&_[data-slot=sheet-close]]:size-11"
          >
            <SheetTitle className="px-6 py-4">学习导航</SheetTitle>
            <PortalNavigation onSelect={() => setOpen(false)} />
          </SheetContent>
        </Sheet>
        <Link
          href="/learn"
          className="portal-brand flex h-14 items-center"
          aria-label="青禾学院首页"
        >
          <BrandLogo decorative />
        </Link>
        <div className="portal-account ml-auto flex h-14 items-center">
          <PortalAccountMenu />
        </div>
      </div>
    </header>
  )
}

"use client"

import { useState } from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { Menu } from "lucide-react"
import { BrandLogo } from "@/components/brand-logo"
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { PortalAccountMenu } from "./account-menu"
import { portalNavigation, recordNavigation } from "./navigation"

export function PortalNavigation({ onSelect }: { onSelect?: () => void }) {
  const pathname = usePathname()
  return (
    <nav
      aria-label="学员端导航"
      className="portal-user-nav divide-y rounded-md bg-background px-2.5"
    >
      {[portalNavigation, recordNavigation].map((group) => (
        <div key={group[0].href} className="grid gap-1.5 py-2.5">
          {group.map(({ label, href, icon: Icon }) => (
            <Link
              key={href}
              href={href}
              aria-current={pathname === href ? "page" : undefined}
              onClick={onSelect}
              className="flex min-h-11 items-center gap-3 rounded-md px-4 text-[15px] font-medium focus-visible:ring-2 focus-visible:ring-ring"
            >
              <Icon className="size-[18px]" aria-hidden="true" />
              {label}
            </Link>
          ))}
        </div>
      ))}
    </nav>
  )
}

export function PortalHeader({ sidebar }: { sidebar: boolean }) {
  const [open, setOpen] = useState(false)
  return (
    <header className="portal-header sticky top-0 z-50 w-full border-b backdrop-blur">
      <div className="portal-header-inner container mx-auto flex items-center gap-2 px-3 md:px-4">
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger
            aria-label="打开学习导航"
            className={`-ml-2 grid size-11 place-items-center rounded-md hover:bg-muted ${sidebar ? "xl:hidden" : ""}`}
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

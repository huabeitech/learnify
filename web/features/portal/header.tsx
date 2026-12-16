"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"

import { BrandLogo } from "@/components/brand-logo"
import { PortalAccountMenu } from "./account-menu"
import { isPortalNavigationActive, portalNavigation } from "./navigation"

export function PortalHeader() {
  const pathname = usePathname()

  return (
    <header className="portal-header sticky top-0 z-50 w-full border-b backdrop-blur">
      <div className="portal-header-inner container mx-auto flex flex-wrap items-center gap-x-8 px-3 md:px-4">
        <Link
          href="/learn"
          className="portal-brand flex h-14 shrink-0 items-center gap-2"
          aria-label="青禾学院首页"
        >
          <BrandLogo decorative />
        </Link>
        <nav
          aria-label="学员端导航"
          className="portal-navigation flex items-center gap-1"
        >
          {portalNavigation.map(({ label, href }) => (
            <Link
              key={href}
              href={href}
              aria-current={
                isPortalNavigationActive(pathname, href) ? "page" : undefined
              }
              className="portal-nav-link inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-md border border-transparent bg-transparent px-2.5 text-sm font-medium whitespace-nowrap"
            >
              {label}
            </Link>
          ))}
        </nav>
        <div className="portal-account ml-auto flex h-14 items-center">
          <PortalAccountMenu />
        </div>
      </div>
    </header>
  )
}

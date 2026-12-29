"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { ThemeDropdown } from "@/components/account-theme-menu"
import { BrandLogo } from "@/components/brand-logo"
import { PortalAccountMenu, PortalLogin } from "./account-menu"
import { isCurrentPage, mobileNavigation, portalNavigation } from "./navigation"

function PortalNavigation() {
  const pathname = usePathname()
  return (
    <nav
      aria-label="学员端导航"
      className="portal-user-nav ml-4 hidden items-center gap-1.5 md:flex lg:ml-8"
    >
      {portalNavigation.map(({ label, href }) => (
        <Link
          key={href}
          href={href}
          aria-current={isCurrentPage(pathname, href) ? "page" : undefined}
          className="flex min-h-11 items-center justify-center gap-1.5 rounded-[10px] border-y-4 border-transparent bg-clip-padding px-3 text-sm font-medium focus-visible:ring-2 focus-visible:ring-ring lg:px-4"
        >
          {label}
        </Link>
      ))}
    </nav>
  )
}

export function PortalHeader({ guestLoginHref }: { guestLoginHref?: string }) {
  return (
    <header className="portal-header sticky top-0 z-50 w-full border-b">
      <div className="portal-header-inner portal-container flex h-12 items-center md:h-14">
        {guestLoginHref ? (
          <BrandLogo className="max-md:w-28" />
        ) : (
          <>
            <Link
              href="/learn"
              className="portal-brand flex h-full items-center"
              aria-label="青禾学院首页"
            >
              <BrandLogo decorative className="max-md:w-28" />
            </Link>
            <PortalNavigation />
          </>
        )}
        <div className="portal-account ml-auto flex h-full items-center">
          {guestLoginHref ? (
            <div className="flex items-center gap-2">
              <ThemeDropdown />
              <PortalLogin href={guestLoginHref} />
            </div>
          ) : (
            <PortalAccountMenu />
          )}
        </div>
      </div>
    </header>
  )
}

export function PortalMobileNavigation() {
  const pathname = usePathname()
  return (
    <nav
      aria-label="学员端导航"
      className="portal-mobile-nav fixed inset-x-0 bottom-0 z-40 grid grid-cols-5 border-t bg-background md:hidden"
    >
      {mobileNavigation.map(({ label, href, icon: Icon }) => {
        const active = isCurrentPage(pathname, href)
        return (
          <Link
            key={href}
            href={href}
            aria-current={active ? "page" : undefined}
            className="flex flex-col items-center justify-center gap-1 text-[11px] text-muted-foreground aria-[current=page]:font-semibold aria-[current=page]:text-(--nav-selected-text)"
          >
            <Icon
              aria-hidden="true"
              className="size-[22px]"
              strokeWidth={active ? 2.4 : 1.8}
            />
            {label}
          </Link>
        )
      })}
    </nav>
  )
}

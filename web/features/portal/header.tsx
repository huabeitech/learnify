"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { ExternalLinkIcon } from "lucide-react"
import { useAccount } from "@/components/account-provider"
import { BrandLogo } from "@/components/brand-logo"
import { PortalAccountMenu } from "./account-menu"
import { portalNavigation } from "./navigation"

function PortalNavigation() {
  const { profile } = useAccount()
  const pathname = usePathname()
  return (
    <nav
      aria-label="学员端导航"
      className="portal-user-nav flex w-full items-center pb-1 max-md:order-last md:ml-4 md:w-auto md:gap-1 md:pb-0 lg:ml-8"
    >
      {portalNavigation(profile).map(({ label, href, icon: Icon, newTab }) => (
        <Link
          key={href}
          href={href}
          target={newTab ? "_blank" : undefined}
          rel={newTab ? "noopener noreferrer" : undefined}
          aria-current={
            pathname === href ||
            (href !== "/learn" && pathname.startsWith(href + "/"))
              ? "page"
              : undefined
          }
          className="flex min-h-11 flex-auto items-center justify-center gap-1.5 rounded-md text-sm font-medium focus-visible:ring-2 focus-visible:ring-ring md:flex-none md:px-2 md:text-[15px] lg:px-4"
        >
          <Icon className="hidden size-[18px] md:block" aria-hidden="true" />
          {label}
          {newTab && (
            <ExternalLinkIcon className="size-3.5" aria-hidden="true" />
          )}
        </Link>
      ))}
    </nav>
  )
}

export function PortalHeader() {
  return (
    <header className="portal-header sticky top-0 z-50 w-full border-b backdrop-blur">
      <div className="portal-header-inner container mx-auto flex flex-wrap items-center px-3 md:flex-nowrap md:px-4">
        <Link
          href="/learn"
          className="portal-brand flex h-14 items-center"
          aria-label="青禾学院首页"
        >
          <BrandLogo decorative />
        </Link>
        <PortalNavigation />
        <div className="portal-account ml-auto flex h-14 items-center">
          <PortalAccountMenu />
        </div>
      </div>
    </header>
  )
}

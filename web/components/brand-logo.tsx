import Image from "next/image"

import { cn } from "@/lib/utils"

export function BrandLogo({
  className,
  decorative = false,
}: {
  className?: string
  decorative?: boolean
}) {
  const alt = decorative ? "" : "青禾学院"

  return (
    <span className={cn("inline-flex w-32 shrink-0", className)}>
      <Image
        src="/brand/wordmark.svg"
        loading="eager"
        alt={alt}
        width={256}
        height={64}
        className="h-auto w-full dark:hidden"
      />
      <Image
        src="/brand/wordmark-dark.svg"
        loading="eager"
        alt={alt}
        width={256}
        height={64}
        className="hidden h-auto w-full dark:block"
      />
    </span>
  )
}

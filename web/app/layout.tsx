import type { Metadata } from "next"
import { DialogProvider } from "@/components/dialog"
import { Toaster } from "@/components/ui/toast"
import { Geist_Mono, Inter } from "next/font/google"

import "./globals.css"
import { ThemeProvider } from "@/components/theme-provider"
import { formatPageTitle, siteName } from "@/lib/page-title"
import { cn } from "@/lib/utils"

const inter = Inter({ subsets: ["latin"], variable: "--font-sans" })

const fontMono = Geist_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
})

export const metadata: Metadata = {
  title: { default: siteName, template: formatPageTitle("%s") },
  icons: { icon: { url: "/brand/logo.svg", type: "image/svg+xml" } },
}

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="zh-CN"
      suppressHydrationWarning
      className={cn(
        "antialiased",
        fontMono.variable,
        "font-sans",
        inter.variable
      )}
    >
      <head>
        {/* The Go renderer serves the matching CSS for its generated HTML. */}
        {/* eslint-disable-next-line @next/next/no-css-tags */}
        <link rel="stylesheet" href="/api/v1/assets/question-view.css" />
      </head>
      <body>
        <ThemeProvider>
          {children}
          <DialogProvider />
          <Toaster />
        </ThemeProvider>
      </body>
    </html>
  )
}

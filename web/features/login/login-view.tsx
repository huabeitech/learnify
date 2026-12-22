"use client"

import { Palette } from "lucide-react"
import { useSearchParams } from "next/navigation"
import { useSyncExternalStore } from "react"

import { LoginForm } from "@/components/login-form"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { cn } from "@/lib/utils"

import styles from "./login-view.module.css"

const styleKey = "learnify.login.style"
const defaultAppearance = {
  id: "e",
  name: "校园线稿",
  layout: "campus",
} as const
const appearances = [
  defaultAppearance,
  { id: "d", name: "窗边书房", layout: "library" },
  { id: "c", name: "青禾小径", layout: "path" },
] as const

function readStyle() {
  try {
    return localStorage.getItem(styleKey)
  } catch {
    return null
  }
}

function subscribeStyle(onChange: () => void) {
  function onStorage(event: StorageEvent) {
    if (event.key === styleKey || event.key === null) onChange()
  }
  window.addEventListener("storage", onStorage)
  return () => window.removeEventListener("storage", onStorage)
}

function changeStyle(id: string) {
  const url = new URL(window.location.href)
  url.searchParams.set("style", id)
  try {
    localStorage.setItem(styleKey, id)
    if (id === defaultAppearance.id) url.searchParams.delete("style")
  } catch {
    // Keep the selection in the URL when storage is unavailable.
  }
  window.history.replaceState(null, "", url)
}

export function LoginLoading() {
  return (
    <p
      role="status"
      className="grid min-h-svh place-items-center text-sm text-muted-foreground"
    >
      正在验证登录状态…
    </p>
  )
}

export function LoginView({
  form: Form = LoginForm,
}: {
  form?: typeof LoginForm
}) {
  const id = useSearchParams().get("style")?.toLowerCase()
  const savedId = useSyncExternalStore(
    subscribeStyle,
    readStyle,
    () => undefined
  )
  if (savedId === undefined) return <LoginLoading />

  const current =
    appearances.find((item) => item.id === id) ??
    appearances.find((item) => item.id === savedId) ??
    defaultAppearance

  return (
    <main className={styles.page} data-layout={current.layout}>
      <div aria-hidden="true" className={styles.art} />
      <div className={styles.content}>
        <div className={styles.panel}>
          <Form layout={current.layout} />
        </div>
      </div>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label="切换样式"
              title="切换样式"
              className={cn(
                styles.switcher,
                "absolute top-4 right-4 size-11 p-0 transition-colors md:top-5 md:right-5 md:size-9"
              )}
            />
          }
        >
          <span>
            <Palette aria-hidden="true" className="size-5" strokeWidth={1.7} />
          </span>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-40">
          <DropdownMenuRadioGroup
            value={current.id}
            onValueChange={changeStyle}
          >
            {appearances.map(({ id, name }) => (
              <DropdownMenuRadioItem
                key={id}
                value={id}
                closeOnClick
                className="min-h-9 pl-3 max-md:min-h-11"
              >
                {name}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </main>
  )
}

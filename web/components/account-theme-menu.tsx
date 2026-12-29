"use client"

import { MoonIcon, SunIcon } from "lucide-react"
import { useTheme } from "next-themes"

import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuTrigger,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
} from "@/components/ui/dropdown-menu"

function ThemeOptions({ closeOnClick }: { closeOnClick?: boolean }) {
  const { theme, setTheme } = useTheme()
  return (
    <DropdownMenuRadioGroup value={theme ?? "system"} onValueChange={setTheme}>
      <DropdownMenuRadioItem
        closeOnClick={closeOnClick}
        value="system"
        className="max-md:min-h-11"
      >
        跟随系统
      </DropdownMenuRadioItem>
      <DropdownMenuRadioItem
        closeOnClick={closeOnClick}
        value="light"
        className="max-md:min-h-11"
      >
        浅色模式
      </DropdownMenuRadioItem>
      <DropdownMenuRadioItem
        closeOnClick={closeOnClick}
        value="dark"
        className="max-md:min-h-11"
      >
        深色模式
      </DropdownMenuRadioItem>
    </DropdownMenuRadioGroup>
  )
}

export function ThemeDropdown() {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            size="icon"
            aria-label="切换主题"
            title="切换主题"
            className="size-11 md:size-9"
          />
        }
      >
        <SunIcon aria-hidden="true" className="size-[18px] dark:hidden" />
        <MoonIcon
          aria-hidden="true"
          className="hidden size-[18px] dark:block"
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="account-menu-popup w-36">
        <ThemeOptions closeOnClick />
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

export function AccountThemeMenu() {
  return (
    <DropdownMenuSub>
      <DropdownMenuSubTrigger className="max-md:min-h-11">
        <MoonIcon aria-hidden="true" />
        切换主题
      </DropdownMenuSubTrigger>
      <DropdownMenuSubContent className="account-menu-popup">
        <ThemeOptions />
      </DropdownMenuSubContent>
    </DropdownMenuSub>
  )
}

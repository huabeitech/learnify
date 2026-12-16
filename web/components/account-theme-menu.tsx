"use client"

import { MoonIcon } from "lucide-react"
import { useTheme } from "next-themes"

import {
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
} from "@/components/ui/dropdown-menu"

export function AccountThemeMenu() {
  const { theme, setTheme } = useTheme()

  return (
    <DropdownMenuSub>
      <DropdownMenuSubTrigger className="max-md:min-h-11">
        <MoonIcon aria-hidden="true" />
        切换主题
      </DropdownMenuSubTrigger>
      <DropdownMenuSubContent className="account-menu-popup">
        <DropdownMenuRadioGroup
          value={theme ?? "system"}
          onValueChange={setTheme}
        >
          <DropdownMenuRadioItem value="system" className="max-md:min-h-11">
            跟随系统
          </DropdownMenuRadioItem>
          <DropdownMenuRadioItem value="light" className="max-md:min-h-11">
            浅色模式
          </DropdownMenuRadioItem>
          <DropdownMenuRadioItem value="dark" className="max-md:min-h-11">
            深色模式
          </DropdownMenuRadioItem>
        </DropdownMenuRadioGroup>
      </DropdownMenuSubContent>
    </DropdownMenuSub>
  )
}

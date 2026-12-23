"use client"

import { createContext, useContext, useState, type ReactNode } from "react"

const tabsKey = "learnify.workspace.tabs-enabled"

const Preferences = createContext<{
  tabsEnabled: boolean
  setTabsEnabled: (enabled: boolean) => void
} | null>(null)

export function WorkspacePreferences({ children }: { children: ReactNode }) {
  const [tabsEnabled, setEnabled] = useState(() => {
    try {
      return localStorage.getItem(tabsKey) === "true"
    } catch {
      return false
    }
  })

  function setTabsEnabled(enabled: boolean) {
    setEnabled(enabled)
    try {
      localStorage.setItem(tabsKey, String(enabled))
    } catch {
      // The current workspace can still switch modes when storage is blocked.
    }
  }

  return (
    <Preferences.Provider value={{ tabsEnabled, setTabsEnabled }}>
      {children}
    </Preferences.Provider>
  )
}

export function useWorkspacePreferences() {
  const preferences = useContext(Preferences)
  if (!preferences) throw new Error("WorkspacePreferences is required")
  return preferences
}

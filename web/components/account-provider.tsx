"use client"

import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  useSyncExternalStore,
  type ReactNode,
} from "react"
import {
  clearAccessToken,
  errorMessage,
  getAccessToken,
  request,
  requestAvatar,
  subscribeAccessToken,
} from "@/api/client"
import { InitialPassword } from "./initial-password"
import { profileUpdatedEvent, type CurrentUser } from "@/lib/profile"

type AccountState = {
  token: string
  profile: CurrentUser | null
  avatar?: string
  error: string
}

type Account = {
  profile: CurrentUser | null
  avatar?: string
  error: string
  loading: boolean
  authenticated: boolean
  retry: () => void
  logout: () => Promise<void>
  loggingOut: boolean
}

const AccountContext = createContext<Account | null>(null)
const serverToken = () => undefined

export function AccountProvider({ children }: { children: ReactNode }) {
  const token = useSyncExternalStore(
    subscribeAccessToken,
    getAccessToken,
    serverToken
  )
  const [state, setState] = useState<AccountState | null>(null)
  const [attempt, setAttempt] = useState(0)
  const [loggingOut, setLoggingOut] = useState(false)
  const logoutLock = useRef(false)

  useEffect(() => {
    if (!token) return
    const controller = new AbortController()
    const { signal } = controller
    let objectUrl: string | undefined
    const isCurrent = () => !signal.aborted && getAccessToken() === token

    async function load() {
      try {
        const profile = await request<CurrentUser>("/auth/me", {
          signal,
          cache: "no-store",
        })
        if (!isCurrent()) return
        setState({ token: token!, profile, error: "" })
        const image = await requestAvatar(profile.avatarUrl, signal).catch(
          () => null
        )
        if (!image || !isCurrent()) return
        objectUrl = URL.createObjectURL(image)
        setState({ token: token!, profile, avatar: objectUrl, error: "" })
      } catch (error) {
        if (isCurrent()) {
          setState({
            token: token!,
            profile: null,
            error: errorMessage(error, "无法读取用户信息"),
          })
        }
      }
    }
    void load()
    return () => {
      controller.abort()
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    }
  }, [token, attempt])

  useEffect(() => {
    const refresh = () => setAttempt((value) => value + 1)
    window.addEventListener(profileUpdatedEvent, refresh)
    return () => window.removeEventListener(profileUpdatedEvent, refresh)
  }, [])

  function retry() {
    setState(null)
    setAttempt((value) => value + 1)
  }

  async function logout() {
    if (logoutLock.current) return
    const currentToken = getAccessToken()
    if (!currentToken) return
    logoutLock.current = true
    setLoggingOut(true)
    try {
      await request<null>("/auth/logout", { method: "POST" })
      if (getAccessToken() === currentToken) clearAccessToken()
    } finally {
      logoutLock.current = false
      setLoggingOut(false)
    }
  }

  // Never display the previous user's data while a different session is loading.
  const current = token && state?.token === token ? state : null
  if (current?.profile?.mustChangePassword)
    return <InitialPassword logout={logout} />
  return (
    <AccountContext.Provider
      value={{
        profile: current?.profile ?? null,
        avatar: current?.avatar,
        error: current?.error ?? "",
        authenticated: Boolean(token),
        loading: token === undefined || Boolean(token && !current),
        retry,
        logout,
        loggingOut,
      }}
    >
      {children}
    </AccountContext.Provider>
  )
}

export function useAccount() {
  const account = useContext(AccountContext)
  if (!account) throw new Error("AccountProvider is required")
  return account
}

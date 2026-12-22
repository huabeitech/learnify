import { useState } from "react"
import { request, clearAccessToken, errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
export function InitialPassword({ logout }: { logout: () => Promise<void> }) {
  const [error, setError] = useState(""),
    [busy, setBusy] = useState(false)
  return (
    <main className="grid min-h-dvh place-items-center p-5">
      <form
        className="grid w-full max-w-sm gap-4"
        onSubmit={async (e) => {
          e.preventDefault()
          if (busy) return
          const { currentPassword, newPassword, repeat } = Object.fromEntries(
            new FormData(e.currentTarget)
          )
          if (newPassword !== repeat) return setError("两次密码不一致")
          setBusy(true)
          try {
            await request("/auth/password", {
              method: "PUT",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({ currentPassword, newPassword }),
            })
            clearAccessToken()
            location.replace("/login")
          } catch (e) {
            setError(errorMessage(e, "密码修改失败"))
            setBusy(false)
          }
        }}
      >
        <h1 className="text-xl font-semibold">修改初始密码</h1>
        <p className="text-sm text-muted-foreground">
          新密码至少 8 位，包含字母和数字。修改后请重新登录。
        </p>
        <Input
          required
          name="currentPassword"
          placeholder="当前密码"
          type="password"
          autoComplete="current-password"
        />
        <Input
          required
          name="newPassword"
          placeholder="新密码"
          type="password"
          autoComplete="new-password"
        />
        <Input
          required
          name="repeat"
          placeholder="确认新密码"
          type="password"
          autoComplete="new-password"
        />
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        <Button type="submit" disabled={busy}>
          修改密码并重新登录
        </Button>
        <Button
          type="button"
          variant="ghost"
          onClick={() =>
            void logout().finally(() => location.replace("/login"))
          }
        >
          退出登录
        </Button>
      </form>
    </main>
  )
}

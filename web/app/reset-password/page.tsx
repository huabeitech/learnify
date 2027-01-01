import { PasswordRecovery } from "@/features/login/password-reset"

export const metadata = { title: "重置密码" }

export default function Page() {
  return <PasswordRecovery reset />
}

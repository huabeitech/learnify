import type { ReactNode } from "react"
export default function CoursesLayout({ children }: { children: ReactNode }) {
  return <div className="[--primary:var(--system-primary)]">{children}</div>
}

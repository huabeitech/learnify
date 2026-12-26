import type { Certificate, Issue } from "./types"
export const control =
  "rounded-md border bg-background px-2 py-1.5 text-sm min-w-0"
export function sampleIssue(
  value: Pick<Certificate, "design" | "name">,
  organization: string
) {
  const p = value.design
  const duration = Number.isFinite(p.duration)
    ? Math.min(3650, Math.max(1, p.duration))
    : 1
  const sample: Issue = {
    id: 0,
    holder: "陈雨桐",
    token: "",
    status: "样例",
    name: value.name,
    department: "产品研发部",
    number: p.prefix + "-20270115-000128",
    source: "manual",
    date: "2027-01-15",
    achieved: "2027-01-15",
    until:
      p.unit === "forever"
        ? "长期有效"
        : new Date(
            Date.UTC(
              2027 + (p.unit === "year" ? duration : 0),
              p.unit === "month" ? duration : 0,
              14 + (p.unit === "day" ? duration : 0)
            )
          )
            .toISOString()
            .slice(0, 10),
    reason: "",
    note: "",
    actor: "",
    revokedAt: null,
    revokedBy: "",
    proof: {
      ...p,
      organization: organization,
      course: "信息安全培训",
      exam: "信息安全考核",
      score: 95,
      pass: 80,
      confirmed: "",
    },
  }
  return sample
}

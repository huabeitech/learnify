"use client"
import { useState } from "react"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { useResource } from "@/hooks/use-dashboard-paged-list"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { control } from "./editor"
import { post, type Certificate, type Options } from "./types"
type Candidate = { id: string; name: string; date: string; skip: string }
export function Award({
  row,
  rule,
  close,
}: {
  row: Pick<Certificate, "id" | "name">
  rule?: { id: number; title: string }
  close: (refresh: boolean) => void
}) {
  const [users, select] = useState<string[]>([])
  const [search, filter] = useState("")
  const [note, describe] = useState("")
  const [date, setDate] = useState(() => new Date().toLocaleDateString("sv-SE"))
  const [preview, setPreview] = useState<Candidate[]>()
  const [busy, setBusy] = useState(false)
  const [error, fail] = useState("")
  const people = useResource<Options>(
    !rule ? "/certificates/options?people=1" : ""
  )
  const members = people.data?.people ?? []
  const eligible = preview?.filter((x) => !x.skip) ?? []
  async function submit() {
    setBusy(true)
    fail("")
    try {
      const result = await post<Candidate[]>(
        "/certificates/" + row.id + "/award",
        {
          ruleId: rule?.id,
          date,
          users: preview
            ? users.filter((id) => eligible.some((x) => x.id === id))
            : !rule
              ? users
              : [],
          note,
          confirm: !!preview,
        }
      )
      if (preview) {
        toast.add({
          title:
            "已颁发 " +
            result.filter((x) => !x.skip).length +
            " 张，跳过 " +
            result.filter((x) => x.skip).length +
            " 人",
          type: "success",
        })
        close(true)
      } else {
        setPreview(result)
        select(result.filter((x) => !x.skip).map((x) => x.id))
      }
    } catch (e) {
      fail((e as Error).message)
    } finally {
      setBusy(false)
    }
  }
  function toggle(id: string) {
    select(users.includes(id) ? users.filter((v) => v !== id) : [...users, id])
  }
  return (
    <ProjectDialog
      open
      title={rule ? "历史补发 · " + rule.title : "手动颁发 · " + row.name}
      onOpenChange={(o) => {
        if (!o && !busy) close(false)
      }}
      footer={
        <>
          <Button
            variant="outline"
            onClick={() => (preview ? setPreview(undefined) : close(false))}
          >
            {preview ? "返回" : "取消"}
          </Button>
          <Button
            disabled={busy || ((!!preview || !rule) && !users.length)}
            onClick={submit}
          >
            {preview ? "确认颁发（" + users.length + "）" : "预览名单"}
          </Button>
        </>
      }
    >
      <div className="grid gap-3 text-sm">
        {preview ? (
          <>
            <p>
              符合条件 {eligible.length} 人 · 跳过{" "}
              {preview.length - eligible.length} 人
            </p>
            {preview.map((x) => (
              <label
                key={x.id}
                className="flex items-center gap-2 border-b pb-2"
              >
                <input
                  type="checkbox"
                  disabled={!!x.skip}
                  checked={users.includes(x.id)}
                  onChange={() => toggle(x.id)}
                />
                {x.name}
                <span className="ml-auto">
                  {x.date} {x.skip}
                </span>
              </label>
            ))}
          </>
        ) : (
          <>
            {rule && <p>颁发证书　{row.name}</p>}
            {!rule ? (
              <>
                <label>
                  达标日期
                  <Input
                    type="date"
                    value={date}
                    onChange={(e) => setDate(e.target.value)}
                  />
                </label>
                <Input
                  aria-label="筛选成员"
                  placeholder="搜索成员姓名、账号或部门"
                  value={search}
                  onChange={(e) => filter(e.target.value)}
                />
                <select
                  aria-label="添加部门"
                  className={control}
                  value=""
                  onChange={(e) =>
                    select([
                      ...new Set([
                        ...users,
                        ...members
                          .filter(
                            (m) => String(m.departmentId) === e.target.value
                          )
                          .map((m) => m.id),
                      ]),
                    ])
                  }
                >
                  <option value="">按部门添加成员</option>
                  {Array.from(
                    new Map(members.map((m) => [m.departmentId, m.department]))
                  ).map(
                    ([id, d]) =>
                      id &&
                      d && (
                        <option key={id} value={id}>
                          {d} · #{id}
                        </option>
                      )
                  )}
                </select>
                <div className="grid max-h-56 gap-2 overflow-auto">
                  {members
                    .filter((m) =>
                      (m.name + (m.department ?? "")).includes(search)
                    )
                    .map((m) => (
                      <label key={m.id}>
                        <input
                          type="checkbox"
                          checked={users.includes(m.id)}
                          onChange={() => toggle(m.id)}
                        />{" "}
                        {m.name} {m.department}
                      </label>
                    ))}
                </div>
                {people.error && (
                  <ReadError error={people.error} retry={people.reload} />
                )}
                <p>已选 {users.length} 人</p>
              </>
            ) : (
              <p>按原始达标日期计算有效期，已签发或已过期的记录将跳过。</p>
            )}
            <label>
              颁发说明
              <Input
                placeholder={!rule ? "请填写颁发依据" : "历史补发（可选）"}
                maxLength={500}
                value={note}
                onChange={(e) => describe(e.target.value)}
              />
            </label>
          </>
        )}
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
      </div>
    </ProjectDialog>
  )
}

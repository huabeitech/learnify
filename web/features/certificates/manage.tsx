"use client"
import { useRouter } from "next/navigation"
import { useState } from "react"
import { Plus } from "lucide-react"
import { request } from "@/api/client"
import { DashboardContent } from "@/components/dashboard-content"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { dialog } from "@/components/dialog"
import {
  useResource,
  useDashboardPagedList,
} from "@/hooks/use-dashboard-paged-list"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { Editor, control } from "./editor"
import { post, type Certificate, type Options } from "./types"

type Candidate = { id: string; name: string; date: string; skip: string }
function Award({
  row,
  options,
  close,
}: {
  row: Certificate
  options: Options
  close: (refresh: boolean) => void
}) {
  const [source, change] = useState("manual")
  const [users, select] = useState<string[]>([])
  const [search, filter] = useState("")
  const [note, describe] = useState("")
  const [date, setDate] = useState(() => new Date().toLocaleDateString("sv-SE"))
  const [preview, setPreview] = useState<Candidate[]>()
  const [busy, setBusy] = useState(false)
  const [error, fail] = useState("")
  const people = useResource<Options>(
    source === "manual" ? "/certificates/options?people=1" : ""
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
          source,
          date,
          users: preview
            ? users.filter((id) => eligible.some((x) => x.id === id))
            : source === "manual"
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
      title={"颁发证书 · " + row.name}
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
            disabled={
              busy || ((!!preview || source === "manual") && !users.length)
            }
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
            <label className="grid gap-1">
              发放方式
              <select
                className={control}
                value={source}
                onChange={(e) => {
                  change(e.target.value)
                  select([])
                }}
              >
                <option value="manual">手动颁发</option>
                {row.sources.map((key) => (
                  <option key={key} value={key}>
                    历史补发 ·{" "}
                    {options.sources?.find((o) => o.id === key)?.name ?? key}
                  </option>
                ))}
              </select>
            </label>
            {source === "manual" ? (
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
                placeholder={
                  source === "manual" ? "请填写颁发依据" : "历史补发（可选）"
                }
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

export function Manage() {
  const router = useRouter()
  const [keyword, search] = useState("")
  const [edit, open] = useState<Certificate | "new">()
  const [award, give] = useState<Certificate>()
  const [busy, loading] = useState(false)
  const list = useDashboardPagedList<Certificate>(
    "/certificates?keyword=" + encodeURIComponent(keyword)
  )
  const options = useResource<Options>("/certificates/options")
  const source =
    typeof window === "undefined"
      ? ""
      : (new URLSearchParams(location.search).get("source") ?? "")
  function saved() {
    open(undefined)
    list.reload()
    toast.add({ title: "证书已保存", type: "success" })
  }
  async function update(row: Certificate, remove = false) {
    if (
      !(await dialog.confirm({
        title: remove
          ? "删除证书？"
          : row.enabled
            ? "停用证书？"
            : "启用证书？",
        content:
          row.name + (remove ? " 将永久删除。" : "，已发放证书不受影响。"),
        confirmText: "确认",
        cancelText: "取消",
        destructive: remove,
      }))
    )
      return
    loading(true)
    try {
      if (remove) await request("/certificates/" + row.id, { method: "DELETE" })
      else await post("/certificates", { ...row, enabled: !row.enabled })
      list.reload()
    } catch (e) {
      toast.add({ title: (e as Error).message, type: "error" })
    } finally {
      loading(false)
    }
  }
  return (
    <DashboardContent layout="table">
      {options.error && (
        <ReadError error={options.error} retry={options.reload} />
      )}
      <DataGrid
        label="证书列表"
        list={list}
        rowKey={(row) => String(row.id)}
        emptyText={
          keyword
            ? "没有匹配的证书"
            : "暂无证书，创建后可关联课程、考试或手动颁发"
        }
        filters={
          <div className="flex flex-wrap items-center gap-2">
            <Input
              className="w-56"
              aria-label="搜索证书名称"
              placeholder="搜索证书名称"
              value={keyword}
              onChange={(e) => search(e.target.value)}
            />
            <Button variant="outline" onClick={list.reload}>
              刷新
            </Button>
            {source && (
              <span>
                编辑证书以关联{" "}
                {options.data?.sources?.find((o) => o.id === source)?.name}
              </span>
            )}
          </div>
        }
        actions={
          <Button onClick={() => open("new")} disabled={!options.data}>
            <Plus />
            创建证书
          </Button>
        }
        columns={[
          {
            id: "name",
            header: "证书名称",
            accessorFn: (r) => r.name,
            size: 235,
          },
          {
            id: "issuer",
            header: "颁发单位",
            accessorFn: (r) => r.design.issuer,
            size: 185,
          },
          {
            id: "duration",
            header: "有效期限",
            accessorFn: (r) =>
              r.design.unit === "forever"
                ? "长期有效"
                : r.design.duration +
                  ({ day: " 天", month: " 个月", year: " 年" }[r.design.unit] ??
                    ""),
            size: 110,
          },
          {
            id: "source",
            header: "自动发放来源",
            accessorFn: (r) =>
              r.sources
                .map(
                  (s) =>
                    options.data?.sources?.find((x) => x.id === s)?.name ?? s
                )
                .join("、") || "—",
            size: 210,
          },
          {
            id: "count",
            header: "已发放",
            accessorFn: (r) => r.count,
            size: 90,
          },
          {
            id: "enabled",
            header: "状态",
            accessorFn: (r) => (r.enabled ? "已启用" : "已停用"),
            size: 90,
          },
          dataGridActionsColumn<Certificate>(
            (r) => ({
              label: r.name,
              busy: busy || !options.data,
              primary: { label: "编辑", onSelect: () => open(r) },
              items: [
                r.enabled && { label: "颁发证书", onSelect: () => give(r) },
                {
                  label: "复制",
                  onSelect: () =>
                    open({
                      ...r,
                      id: 0,
                      name: r.name + " 副本",
                      sources: [],
                      public: false,
                    }),
                },
                {
                  label: "发放记录",
                  onSelect: () =>
                    router.push(
                      "/dashboard/certificate-issues?certificate=" + r.id
                    ),
                },
                {
                  label: r.enabled ? "停用" : "启用",
                  onSelect: () => void update(r),
                },
                !r.count && {
                  label: "删除",
                  destructive: true,
                  onSelect: () => void update(r, true),
                },
              ],
            }),
            { inline: true }
          ),
        ]}
      />
      {edit && options.data && (
        <Editor
          options={options.data}
          source={source}
          initial={edit === "new" ? undefined : edit}
          close={() => open(undefined)}
          saved={saved}
        />
      )}
      {award && options.data && (
        <Award
          row={award}
          options={options.data}
          close={(refresh) => {
            give(undefined)
            if (refresh) list.reload()
          }}
        />
      )}
    </DashboardContent>
  )
}

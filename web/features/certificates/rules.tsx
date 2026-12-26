"use client"
import { useState } from "react"
import { useSearchParams, useRouter } from "next/navigation"
import { Plus } from "lucide-react"
import { request, errorMessage } from "@/api/client"
import { DashboardContent } from "@/components/dashboard-content"
import { DataGrid } from "@/components/data-grid/data-grid"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { toast } from "@/components/ui/toast"
import { dialog } from "@/components/dialog"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { RuleDialog, saveRule, type Rule, useCertificates } from "./rule-dialog"
import { control } from "./sample"
import { Award } from "./award"
import { sourceName } from "./types"

export function Rules() {
  const router = useRouter()
  const defs = useCertificates()
  const certificate = useSearchParams().get("certificate") ?? ""
  const [filters, set] = useState({ keyword: "", kind: "", status: "" })
  const [edit, open] = useState<Rule | "new">()
  const [award, give] = useState<Rule>()
  const [busy, loading] = useState(false)
  const list = useDashboardPagedList<Rule>(
    "/certificate-rules?" + new URLSearchParams({ ...filters, certificate })
  )
  const select = (id: string) =>
    router.replace(
      "/dashboard/certificate-rules" + (id ? "?certificate=" + id : "")
    )
  async function update(row: Rule, remove = false) {
    const title = remove ? "删除规则" : row.enabled ? "停用规则" : "启用规则"
    if (
      !(await dialog.confirm({
        title: title + "？",
        content:
          row.title + " · " + row.certificateName + "。已发放的证书不受影响。",
        destructive: remove,
        confirmText: title,
        cancelText: "取消",
      }))
    )
      return
    loading(true)
    try {
      if (remove)
        await request("/certificate-rules/" + row.id, { method: "DELETE" })
      else
        await saveRule(row.id, {
          certificateId: String(row.certificateId),
          sources: [row.source],
          enabled: !row.enabled,
        })
      list.reload()
    } catch (e) {
      toast.add({ type: "error", title: errorMessage(e, "操作失败") })
    } finally {
      loading(false)
    }
  }
  return (
    <DashboardContent layout="table">
      {defs.error && <ReadError error={defs.error} retry={defs.retry} />}
      <DataGrid
        label="发放规则"
        list={list}
        rowKey={(r) => String(r.id)}
        emptyText="暂无匹配的发放规则"
        filters={
          <div className="flex flex-wrap items-center gap-2">
            <Input
              className="w-48 max-w-full"
              placeholder="搜索课程或考试名称"
              aria-label="搜索课程或考试名称"
              value={filters.keyword}
              onChange={(e) => set({ ...filters, keyword: e.target.value })}
            />
            <select
              className={control}
              aria-label="来源类型"
              value={filters.kind}
              onChange={(e) => set({ ...filters, kind: e.target.value })}
            >
              <option value="">全部来源</option>
              <option value="course">课程结业</option>
              <option value="exam">考试通过</option>
            </select>
            <select
              className={control + " max-w-52"}
              aria-label="关联证书"
              value={certificate}
              onChange={(e) => select(e.target.value)}
            >
              <option value="">全部证书</option>
              {defs.rows?.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.name}
                </option>
              ))}
            </select>
            <select
              className={control}
              aria-label="规则状态"
              value={filters.status}
              onChange={(e) => set({ ...filters, status: e.target.value })}
            >
              <option value="">全部状态</option>
              <option value="enabled">已启用</option>
              <option value="disabled">已停用</option>
            </select>
            <Button
              variant="outline"
              onClick={() => {
                set({ keyword: "", kind: "", status: "" })
                select("")
              }}
            >
              重置
            </Button>
            <Button
              variant="outline"
              onClick={() => {
                list.reload()
                defs.retry()
              }}
            >
              刷新
            </Button>
          </div>
        }
        actions={
          <Button onClick={() => open("new")}>
            <Plus />
            新建发放规则
          </Button>
        }
        columns={[
          {
            id: "title",
            header: "发放来源",
            accessorFn: (r) => r.title,
            size: 228,
          },
          {
            id: "type",
            header: "来源类型",
            accessorFn: (r) => sourceName(r.source),
            size: 110,
          },
          {
            id: "condition",
            header: "发放条件",
            accessorFn: (r) => r.condition || "来源不可用",
            size: 280,
          },
          {
            id: "certificate",
            header: "关联证书",
            accessorFn: (r) =>
              r.certificateName + (r.certificateEnabled ? "" : "（已停用）"),
            size: 230,
          },
          {
            id: "enabled",
            header: "规则状态",
            accessorFn: (r) => (r.enabled ? "已启用" : "已停用"),
            size: 112,
          },
          dataGridActionsColumn<Rule>(
            (r) => ({
              label: r.title,
              busy,
              primary: { label: "编辑", onSelect: () => open(r) },
              items: [
                {
                  label: "历史补发",
                  disabled: !r.enabled || !r.certificateEnabled || !r.condition,
                  onSelect: () => give(r),
                },
                {
                  label: "发放记录",
                  onSelect: () =>
                    router.push("/dashboard/certificate-issues?rule=" + r.id),
                },
                {
                  label: r.enabled ? "停用" : "启用",
                  disabled: !r.enabled && !r.certificateEnabled,
                  onSelect: () => void update(r),
                },
                {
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
      {edit && (
        <RuleDialog
          rule={edit === "new" ? undefined : edit}
          certificate={
            edit === "new"
              ? defs.rows?.find(
                  (x) => x.enabled && String(x.id) === certificate
                )
              : undefined
          }
          close={() => open(undefined)}
          saved={() => {
            open(undefined)
            list.reload()
          }}
        />
      )}
      {award && (
        <Award
          row={{ id: award.certificateId, name: award.certificateName }}
          rule={award}
          close={() => give(undefined)}
        />
      )}
    </DashboardContent>
  )
}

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
import { Editor } from "./editor"
import { post, type Certificate, type Options } from "./types"

import { Award } from "./award"
import { RuleDialog } from "./rule-dialog"
import { Art, Download } from "./art"
import { sampleIssue } from "./sample"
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
  const [rule, setRule] = useState<Certificate>()
  const [preview, setPreview] = useState<Certificate>()
  const sample =
    preview && sampleIssue(preview, options.data?.organization ?? "")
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
            size: 268,
            cell: ({ row }) => (
              <button
                className="flex w-full items-center gap-2 text-left"
                title={row.original.name}
                onClick={() => setPreview(row.original)}
              >
                <span
                  className={
                    row.original.design.pages?.[0]?.portrait
                      ? "mx-2 w-5 shrink-0"
                      : "w-10 shrink-0"
                  }
                >
                  <Art
                    small
                    row={sampleIssue(
                      row.original,
                      options.data?.organization ?? ""
                    )}
                  />
                </span>
                <span className="truncate">{row.original.name}</span>
                {(row.original.design.pages?.length ?? 0) > 1 && (
                  <small className="shrink-0 text-muted-foreground">
                    {row.original.design.pages?.length} 页
                  </small>
                )}
              </button>
            ),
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
            id: "ruleCount",
            header: "发放规则",
            size: 105,
            accessorFn: (r) => r.ruleCount,
            cell: ({ row }) => (
              <Button
                variant="link"
                size="sm"
                aria-label={"查看发放规则 · " + row.original.name}
                onClick={() =>
                  router.push(
                    "/dashboard/certificate-rules?certificate=" +
                      row.original.id
                  )
                }
              >
                {row.original.ruleCount} 条
              </Button>
            ),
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
                { label: "预览证书", onSelect: () => setPreview(r) },
                r.enabled && {
                  label: "新建发放规则",
                  onSelect: () => setRule(r),
                },
                r.enabled && { label: "手动颁发", onSelect: () => give(r) },
                {
                  label: "复制",
                  onSelect: () =>
                    open({
                      ...r,
                      id: 0,
                      name: r.name + " 副本",
                      ruleCount: 0,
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
                !r.count &&
                  !r.ruleCount && {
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
      {rule && (
        <RuleDialog
          certificate={rule}
          close={() => setRule(undefined)}
          saved={() => {
            setRule(undefined)
            list.reload()
          }}
        />
      )}
      {sample && (
        <ProjectDialog
          open
          title="证书预览"
          size="xl"
          onOpenChange={(o) => {
            if (!o) setPreview(undefined)
          }}
          footer={<Download row={sample} />}
        >
          {" "}
          <Art row={sample} />
        </ProjectDialog>
      )}
      {edit && options.data && (
        <Editor
          options={options.data}

          initial={edit === "new" ? undefined : edit}
          close={() => open(undefined)}
          saved={saved}
        />
      )}
      {award && options.data && (
        <Award
          row={award}
          close={(refresh) => {
            give(undefined)
            if (refresh) list.reload()
          }}
        />
      )}
    </DashboardContent>
  )
}

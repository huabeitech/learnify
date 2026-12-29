"use client"

import { Permission } from "@/src/generated/permissions"

import { RuleDialog } from "@/features/certificates/rule-dialog"
import { useDashboardAccount } from "@/components/dashboard-account"
import { dialog } from "@/components/dialog"
import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { Plus, RefreshCw } from "lucide-react"
import { useState } from "react"
import { DashboardContent } from "@/components/dashboard-content"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { DataGrid } from "@/components/data-grid/data-grid"
import { ProjectDialog } from "@/components/project-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { toast } from "@/components/ui/toast"
import { get } from "@/features/exams/api"
import { Search, useAction } from "@/features/exams/shared"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { ExamRuleTypeLabels } from "@/src/generated/enums"
import {
  examDate,
  examPath,
  examWrite,
  phaseLabels,
  type ExamDetail,
  type ExamSummary,
} from "./api"
import { ExamSelect } from "./controls"
import { ExamEditor } from "./editor"
import { ExamOverview, ExamResults } from "./results"

const phaseOptions = {
  any: "全部阶段",
  ...phaseLabels,
  closing: "72 小时内截止",
}
const enabledOptions = { any: "全部启用状态", true: "启用", false: "停用" }

export function ExamManagement({
  canManage,
  canReadResults,
}: {
  canManage: boolean
  canReadResults: boolean
}) {
  const { profile } = useDashboardAccount()
  const [rule, setRule] = useState<string>()
  const certificates =
    profile?.isOrgAdmin ||
    profile?.permissions?.includes(Permission.CertificateManage)
  const [keyword, setKeyword] = useState("")
  const [phase, setPhase] = useState<keyof typeof phaseOptions>("any")
  const [enabled, setEnabled] = useState<keyof typeof enabledOptions>("any")
  const [filter, setFilter] = useState("")
  const [editor, setEditor] = useState<"new" | ExamDetail>()
  useWorkbenchAction((action) => {
    if (action === "new" && canManage) setEditor((current) => current ?? "new")
    if (action === "closing") {
      setKeyword("")
      setPhase("closing")
      setEnabled("true")
      setFilter("phase=closing&enabled=true")
    }
  })
  const [inspection, setInspection] = useState<{
    exam: ExamSummary
    view: "overview" | "results"
  }>()
  const [inspectionOpen, setInspectionOpen] = useState(false)
  const list = useDashboardPagedList<ExamSummary>(
    filter ? `${examPath}?${filter}` : examPath
  )
  const { busy, run } = useAction()

  function search() {
    const query = new URLSearchParams()
    if (keyword.trim()) query.set("keyword", keyword.trim())
    if (phase !== "any") query.set("phase", phase)
    if (enabled !== "any") query.set("enabled", enabled)
    const value = String(query)
    if (value === filter) {
      if (list.page !== 1) list.setPage(1)
      else list.reload()
    } else setFilter(value)
  }

  function saved(published: boolean) {
    setEditor(undefined)
    list.reload()
    toast.add({
      title: published ? "考试已发布" : "草稿已保存",
      type: "success",
    })
  }

  function setStatus(exam: ExamSummary) {
    async function update() {
      await examWrite(
        `/${exam.id}/enabled`,
        { enabled: !exam.enabled },
        "PATCH"
      )
      list.reload()
      toast.add({
        type: "success",
        title: exam.enabled ? "考试已停用" : "考试已启用",
      })
    }
    if (!exam.enabled) return void run(update)
    void dialog.confirm({
      title: "停用考试？",
      type: "danger",
      content: `停用后，学员将无法开始「${exam.title || "未命名考试"}」考试。考试开放前可以重新启用。`,
      confirmText: "停用考试",
      loadingText: "正在停用…",
      onConfirm: update,
    })
  }

  function inspect(exam: ExamSummary, view: "overview" | "results") {
    setInspection({ exam, view })
    setInspectionOpen(true)
  }

  return (
    <DashboardContent layout="table">
      <DataGrid
        label="考试管理"
        list={list}
        rowKey={(row) => row.id}
        emptyText={filter ? "没有符合条件的考试" : "暂无考试"}
        filters={
          <form
            className="flex min-w-0 flex-wrap items-center gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              search()
            }}
          >
            <Search
              label="搜索考试名称"
              value={keyword}
              onChange={setKeyword}
            />
            <ExamSelect
              label="考试阶段"
              value={phase}
              options={phaseOptions}
              change={setPhase}
            />
            <ExamSelect
              label="启用状态"
              value={enabled}
              options={enabledOptions}
              change={setEnabled}
            />
            <Button type="submit" variant="outline" disabled={list.loading}>
              查询
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={list.loading}
              onClick={list.reload}
            >
              <RefreshCw data-icon="inline-start" />
              刷新
            </Button>
          </form>
        }
        actions={
          canManage ? (
            <Button onClick={() => setEditor("new")}>
              <Plus data-icon="inline-start" />
              新建考试
            </Button>
          ) : undefined
        }
        columns={[
          {
            id: "title",
            header: "考试名称",
            accessorFn: (row) => row.title || "未命名考试",
            size: 270,
            minSize: 120,
            enableHiding: false,
            cell: ({ getValue }) => {
              const title = getValue<string>()
              return (
                <span className="block truncate font-medium" title={title}>
                  {title}
                </span>
              )
            },
          },
          {
            id: "rule",
            header: "出题方式",
            accessorFn: (row) =>
              row.ruleType ? ExamRuleTypeLabels[row.ruleType] : "—",
            size: 110,
          },
          {
            id: "phase",
            header: "阶段",
            accessorFn: (row) => phaseLabels[row.phase],
            size: 88,
            cell: ({ row: { original: row } }) => (
              <Badge
                variant={
                  row.phase === "open"
                    ? "default"
                    : row.phase === "scheduled"
                      ? "outline"
                      : "secondary"
                }
              >
                {phaseLabels[row.phase]}
              </Badge>
            ),
          },
          {
            id: "enabled",
            header: "启用状态",
            accessorFn: (row) => (row.enabled ? "启用" : "停用"),
            size: 104,
            cell: ({ row: { original: row } }) =>
              row.enabled ? "启用" : <Badge variant="destructive">停用</Badge>,
          },
          {
            id: "window",
            header: "开放时段",
            accessorFn: (row) =>
              row.startAt && row.endAt
                ? `${examDate(row.startAt)} 至 ${examDate(row.endAt)}`
                : "—",
            size: 310,
            minSize: 180,
          },
          {
            id: "participants",
            header: "应考",
            accessorFn: (row) => row.counts?.participants ?? "—",
            size: 68,
          },
          {
            id: "started",
            header: "参考",
            accessorFn: (row) => row.counts?.started ?? "—",
            size: 68,
          },
          {
            id: "submitted",
            header: "交卷",
            accessorFn: (row) => row.counts?.submitted ?? "—",
            size: 68,
          },
          dataGridActionsColumn<ExamSummary>(
            (row) => ({
              label: row.title || "未命名考试",
              primary: canManage && {
                label: "查看",
                onSelect: () => inspect(row, "overview"),
              },
              items:
                row.phase === "draft"
                  ? [
                      canManage && {
                        label: "编辑",
                        disabled: busy,
                        onSelect: () =>
                          void run(async () =>
                            setEditor(
                              await get<ExamDetail>(`${examPath}/${row.id}`)
                            )
                          ),
                      },
                    ]
                  : [
                      certificates && {
                        label: "配置考试证书",
                        onSelect: () => setRule("exam:" + row.id),
                      },
                      canReadResults && {
                        label: "成绩",
                        onSelect: () => inspect(row, "results"),
                      },
                      canManage &&
                        row.phase === "scheduled" && {
                          label: row.enabled ? "停用" : "启用",
                          disabled: busy,
                          destructive: row.enabled,
                          onSelect: () => setStatus(row),
                        },
                    ],
            }),
            { inline: true, showSingle: false }
          ),
        ]}
      />
      {inspection && (
        <ProjectDialog
          open={inspectionOpen}
          onOpenChange={setInspectionOpen}
          onOpenChangeComplete={(open) => {
            if (!open) setInspection(undefined)
          }}
          title={`${inspection.view === "overview" ? "考试详情" : "考试成绩"} · ${inspection.exam.title || "未命名考试"}`}
          headerClassName="wrap-anywhere"
          size={inspection.view === "overview" ? "lg" : "xxl"}
        >
          {inspection.view === "overview" ? (
            <ExamOverview
              id={inspection.exam.id}
              results={
                canReadResults && inspection.exam.phase !== "draft"
                  ? () => inspect(inspection.exam, "results")
                  : undefined
              }
            />
          ) : (
            <ExamResults id={inspection.exam.id} />
          )}
        </ProjectDialog>
      )}
      {editor && (
        <ExamEditor
          initial={editor === "new" ? undefined : editor}
          close={() => setEditor(undefined)}
          saved={saved}
        />
      )}
      {rule && (
        <RuleDialog
          source={rule}
          close={() => setRule(undefined)}
          saved={() => setRule(undefined)}
        />
      )}
    </DashboardContent>
  )
}

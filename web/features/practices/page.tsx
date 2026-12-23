"use client"

import { useWorkbenchAction } from "@/hooks/use-workbench-action"
import { DashboardContent } from "@/components/dashboard-content"

import { useState } from "react"
import { Plus, RefreshCw } from "lucide-react"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { DataGrid } from "@/components/data-grid/data-grid"
import { DashboardListPage } from "@/components/dashboard/list/dashboard-list-page"
import { ProjectDialog } from "@/components/project-dialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { get } from "@/features/exams/api"
import { useAction } from "@/features/exams/shared"
import { management, practiceStatus, practiceStatusMeta } from "./api"
import { PracticeDetails } from "./details"
import { Invite, PracticeEditor } from "./editor"
import { deadline, type Practice, type Detail } from "./types"

type Member = {
  id: string
  name: string
  eligible: boolean
  startedAt: string | null
  completedAt: string | null
  answered: number
  objectiveCount: number
  correct: number
}
type RosterData = {
  items: Member[]
  total: number
  eligible: number
  notStarted: number
  inProgress: number
  completed: number
}

export function Roster({
  row,
  close,
}: {
  row: Pick<Practice, "id" | "title">
  close: () => void
}) {
  const list = useDashboardPagedList<Member, RosterData>(
    `${management}/${row.id}/roster`
  )
  const data = list.data
  const rate = data?.eligible
    ? Math.round((100 * data.completed) / data.eligible)
    : null
  return (
    <ProjectDialog
      open
      title={row.title + " · 参与情况"}
      size="xl"
      onOpenChange={(open) => {
        if (!open) close()
      }}
      footer={
        <Button variant="outline" onClick={close}>
          关闭
        </Button>
      }
    >
      {data && (
        <div className="workspace-panel grid gap-3">
          <dl className="workspace-stats grid grid-cols-2 gap-y-3 sm:grid-cols-4">
            {(
              [
                ["当前可参与", data.eligible],
                ["未开始", data.notStarted],
                ["进行中", data.inProgress],
                ["已完成一次", data.completed],
              ] as const
            ).map(([label, count]) => (
              <div key={label}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="font-semibold">{count}</dd>
              </div>
            ))}
          </dl>
          <div className="flex flex-wrap items-center gap-2">
            当前完成率
            {rate !== null && (
              <progress
                aria-label="当前完成率"
                value={rate}
                max={100}
                className="min-w-20 flex-1 accent-primary"
              />
            )}
            {rate === null ? "—" : `${rate}%`}
          </div>
        </div>
      )}
      <DashboardListPage
        list={list}
        rowKey={(m) => m.id}
        emptyText="暂无参与人员"
        columns={[
          { key: "name", label: "姓名", render: (m) => m.name },
          {
            key: "scope",
            label: "参与范围",
            render: (m) => (
              <Badge variant="secondary">
                {m.eligible ? "当前范围内" : "历史参与"}
              </Badge>
            ),
          },
          {
            key: "status",
            label: "状态",
            render: (m) => (
              <Badge variant="outline">
                {m.completedAt
                  ? "已完成一次"
                  : m.startedAt
                    ? "进行中"
                    : "未开始"}
              </Badge>
            ),
          },
          {
            key: "answered",
            label: "作答题数",
            render: (m) =>
              m.completedAt
                ? `首次完成 ${m.answered} 题`
                : `已答 ${m.answered} 题`,
          },
          {
            key: "correct",
            label: "首次正确率",
            render: (m) =>
              m.answered && m.objectiveCount
                ? `${Math.round((100 * m.correct) / m.objectiveCount)}%`
                : "—",
          },
          {
            key: "completed",
            label: "首次完成时间",
            render: (m) => (m.completedAt ? deadline(m.completedAt) : "—"),
          },
        ]}
      />
    </ProjectDialog>
  )
}

export function Practices() {
  const list = useDashboardPagedList<Practice>(management)
  const { run, busy } = useAction()
  const [edit, setEdit] = useState<Detail | "new">()
  useWorkbenchAction((action) => {
    if (action === "new") setEdit((current) => current ?? "new")
  })
  const [invite, setInvite] = useState<number>()
  const [roster, setRoster] = useState<Practice>()
  const [view, setView] = useState<Detail>()
  function saved() {
    setEdit(undefined)
    setInvite(undefined)
    list.reload()
  }
  return (
    <DashboardContent flush className="h-full min-h-[25rem]">
      <DataGrid
        label="练习管理"
        list={list}
        rowKey={(row) => String(row.id)}
        emptyText="暂无练习"
        filters={
          <Button
            variant="outline"
            disabled={list.loading}
            onClick={list.reload}
          >
            <RefreshCw data-icon="inline-start" />
            刷新
          </Button>
        }
        actions={
          <Button onClick={() => setEdit("new")}>
            <Plus data-icon="inline-start" />
            新建练习
          </Button>
        }
        columns={[
          {
            accessorKey: "title",
            header: "名称",
            size: 240,
            minSize: 120,
            enableHiding: false,
            cell: ({ row: { original: row } }) => (
              <span
                className="block truncate font-medium"
                title={row.description || row.title}
              >
                {row.title}
              </span>
            ),
          },
          { accessorKey: "count", header: "题数", size: 84 },
          {
            id: "status",
            header: "状态",
            size: 100,
            accessorFn: (row) => practiceStatusMeta[practiceStatus(row)].label,
            cell: ({ row: { original: row } }) => (
              <Badge
                variant={
                  practiceStatus(row) === "published" ? "default" : "secondary"
                }
              >
                {practiceStatusMeta[practiceStatus(row)].label}
              </Badge>
            ),
          },
          {
            id: "deadline",
            header: "截止时间",
            size: 180,
            accessorFn: (row) => deadline(row.deadlineAt),
          },
          dataGridActionsColumn<Practice>(
            (row) => {
              const expired = practiceStatus(row) === "expired"
              return {
                label: row.title,
                primary: {
                  label: "编辑",
                  disabled: busy,
                  onSelect: () =>
                    void run(async () =>
                      setEdit(await get<Detail>(`${management}/${row.id}`))
                    ),
                },
                items: [
                  Boolean(row.publishedAt) && {
                    label: "查看",
                    disabled: busy,
                    onSelect: () =>
                      void run(async () =>
                        setView(await get<Detail>(`${management}/${row.id}`))
                      ),
                  },
                  Boolean(row.publishedAt) && {
                    label: expired ? "补邀（已截止）" : "补邀",
                    disabled: expired,
                    onSelect: () => setInvite(row.id),
                  },
                  Boolean(row.publishedAt) && {
                    label: "参与情况",
                    onSelect: () => setRoster(row),
                  },
                ],
              }
            },
            { inline: true }
          ),
        ]}
      />
      {edit && (
        <PracticeEditor
          initial={edit === "new" ? undefined : edit}
          close={() => setEdit(undefined)}
          saved={saved}
        />
      )}
      {invite !== undefined && (
        <Invite id={invite} close={() => setInvite(undefined)} saved={saved} />
      )}
      {roster && <Roster row={roster} close={() => setRoster(undefined)} />}
      {view && (
        <PracticeDetails
          detail={view}
          onClose={() => setView(undefined)}
          onInvite={() => {
            setInvite(view.id)
            setView(undefined)
          }}
          onRoster={() => {
            setRoster(view)
            setView(undefined)
          }}
        />
      )}
    </DashboardContent>
  )
}

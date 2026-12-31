"use client"

import { userStatusLabels } from "@/lib/user-status"
import { dialog } from "@/components/dialog"
import { toast } from "@/components/ui/toast"
import { useState } from "react"
import { PlusIcon, RefreshCwIcon } from "lucide-react"
import { errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { profileUpdatedEvent, type CurrentUser } from "@/lib/profile"
import { memberName, write, type Member, type Role } from "./api"
import { ReadDialog } from "./shared"

export function RoleMembers({
  role,
  editable,
  user,
}: {
  role: Role
  editable: boolean
  user: CurrentUser
}) {
  const [adding, setAdding] = useState(false)
  const [revision, setRevision] = useState(0)
  return (
    <>
      <MemberTable
        role={role}
        editable={editable}
        user={user}
        revision={revision}
        onOpen={() => setAdding(true)}
      />
      {adding && editable && (
        <ReadDialog
          fillHeight
          title={`为「${role.name}」添加用户`}
          close={() => setAdding(false)}
        >
          <MemberTable
            role={role}
            editable
            user={user}
            onAdded={() => setRevision((value) => value + 1)}
          />
        </ReadDialog>
      )}
    </>
  )
}

function MemberTable({
  role,
  editable,
  user,
  onOpen,
  onAdded,
  revision,
}: {
  role: Role
  editable: boolean
  user: CurrentUser
  onOpen?: () => void
  onAdded?: () => void
  revision?: number
}) {
  const [keyword, setKeyword] = useState("")
  const [pending, setPending] = useState("")
  const [seenRevision, setSeenRevision] = useState(revision)
  const adding = Boolean(onAdded)
  const query = new URLSearchParams({
    [adding ? "excludeRoleId" : "roleId"]: String(role.id),
    keyword: keyword.trim(),
  })
  const list = useDashboardPagedList<Member>(`/users?${query}`)
  if (seenRevision !== revision) {
    setSeenRevision(revision)
    list.reload()
  }

  async function change(member: Member) {
    setPending(member.id)
    try {
      await write(
        `/users/${member.id}/roles/${role.id}`,
        adding ? "PUT" : "DELETE"
      )
      list.reload()
      onAdded?.()
      if (member.id === user.id)
        window.dispatchEvent(new Event(profileUpdatedEvent))
      toast.add({
        type: "success",
        title: adding ? "已添加用户" : "已移出角色",
      })
    } finally {
      setPending("")
    }
  }

  const columns: DataGridColumn<Member>[] = [
    {
      id: "name",
      header: "姓名",
      accessorFn: memberName,
      size: 180,
      minSize: 120,
      enableHiding: false,
    },
    {
      id: "username",
      accessorFn: (member) => member.username || "未设置",
      header: "用户名",
      size: 180,
      minSize: 120,
    },
    {
      id: "status",
      header: "状态",
      size: 80,
      accessorFn: (member) => userStatusLabels[member.status],
    },
  ]
  if (editable)
    columns.push(
      dataGridActionsColumn<Member>(
        (member) => ({
          label: memberName(member),
          busy: pending === member.id,
          items: [
            {
              label: adding ? "添加" : "移出",
              destructive: !adding,
              disabled:
                Boolean(pending) ||
                !member.manageable ||
                (member.id === user.id && !user.isOrgAdmin),
              onSelect: () => {
                if (adding)
                  void change(member).catch((error: unknown) =>
                    toast.add({
                      type: "error",
                      title: errorMessage(error, "添加失败"),
                    })
                  )
                else
                  void dialog.confirm({
                    title: "移出角色？",
                    type: "danger",
                    confirmText: "确认移出",
                    loadingText: "正在移出…",
                    content: `移出后，「${memberName(member)}」将不再通过「${role.name}」获得权限。`,
                    onConfirm: () => change(member),
                  })
              },
            },
          ],
        }),
        { inline: true }
      )
    )

  return (
    <>
      <DataGrid
        label={adding ? "可添加用户" : "角色用户列表"}
        list={list}
        rowKey={(member) => member.id}
        filters={
          <Input
            type="search"
            placeholder="搜索姓名或用户名"
            aria-label="搜索姓名或用户名"
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            className="min-w-40 flex-1 sm:max-w-xs"
          />
        }
        actions={
          <>
            {editable && onOpen && (
              <Button onClick={onOpen}>
                <PlusIcon data-icon="inline-start" />
                添加用户
              </Button>
            )}
            <Button
              variant="outline"
              size="icon"
              aria-label="刷新用户列表"
              onClick={list.reload}
            >
              <RefreshCwIcon />
            </Button>
          </>
        }
        emptyText={
          keyword.trim()
            ? "未找到匹配用户"
            : adding
              ? "暂无可添加用户"
              : "该角色暂无用户"
        }
        columns={columns}
      />
    </>
  )
}

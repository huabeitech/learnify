"use client"

import { Permission } from "@/src/generated/permissions"

import { Invitations } from "./invitations"
import { userStatusLabels } from "@/lib/user-status"
import { z } from "zod"
import {
  mismatch,
  loginUsername,
  usernameHint,
  optionalEmail,
  passwordFields,
  passwordMatch,
  passwordSchema,
  requiredText,
} from "@/lib/account-validation"

import { toast } from "@/components/ui/toast"
import {
  Avatar,
  AvatarFallback,
  AvatarImage,
  avatarInitial,
} from "@/components/ui/avatar"
import { useEffect, useState } from "react"
import { PlusIcon, RefreshCwIcon } from "lucide-react"
import { errorMessage, requestFile } from "@/api/client"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { TreeSelect } from "@/components/tree-select"
import { Switch } from "@/components/ui/switch"
import { dataGridActionsColumn } from "@/components/data-grid/row-actions"
import { DataGrid, type DataGridColumn } from "@/components/data-grid/data-grid"
import { useDashboardPagedList } from "@/hooks/use-dashboard-paged-list"
import { profileUpdatedEvent, type CurrentUser } from "@/lib/profile"
import {
  allows,
  dateTime,
  memberName,
  write,
  type Member,
  type Role,
} from "./api"
import {
  ExternalIdentityManagement,
  ExternalLoginSettings,
} from "./external-login"
import {
  ActionDialog,
  formText,
  Loading,
  PasswordFields,
  ReadDialog,
  ReadError,
  TextField,
  useResource,
} from "./shared"
import { departmentOptions, type DepartmentNode } from "./department-tree"

type MemberDialog =
  | { kind: "create" | "settings" }
  | { kind: "edit" | "reset" | "roles" | "identities"; member: Member }

function MemberAvatar({ member }: { member: Member }) {
  const [src, setSrc] = useState<string>()
  const { id, avatarUrl } = member

  useEffect(() => {
    if (!avatarUrl) return
    const controller = new AbortController()
    let objectUrl: string | undefined
    void requestFile(
      `/users/${encodeURIComponent(id)}/avatar`,
      {
        signal: controller.signal,
        cache: "no-store",
      },
      10_000
    )
      .then((response) => response.blob())
      .then((blob) => {
        if (controller.signal.aborted) return
        objectUrl = URL.createObjectURL(blob)
        setSrc(objectUrl)
      })
      .catch(() => {
        // 加载失败时继续显示姓名首字。
      })
    return () => {
      controller.abort()
      if (objectUrl) URL.revokeObjectURL(objectUrl)
    }
  }, [id, avatarUrl])

  return (
    <Avatar size="sm" aria-hidden>
      <AvatarImage src={src} alt="" />
      <AvatarFallback>{avatarInitial(memberName(member))}</AvatarFallback>
    </Avatar>
  )
}

const memberFields = z.object({
  displayName: requiredText("请输入显示名称"),
  email: optionalEmail,
  username: z.union([z.literal(""), loginUsername]),
})
const requireLogin = ({ username, email }: z.infer<typeof memberFields>) =>
  !!username || !!email
const missingLogin = {
  path: ["username"],
  message: "登录账号和邮箱至少填写一项",
}
const memberSchema = memberFields.refine(requireLogin, missingLogin)
const createMemberSchema = memberFields
  .extend(passwordFields)
  .refine(requireLogin, missingLogin)
  .refine(passwordMatch, mismatch)

export function MemberList({
  user,
  departmentId,
  departments,
  onMembersChange,
}: {
  user: CurrentUser
  departmentId: number
  departments: DepartmentNode[]
  onMembersChange: () => void
}) {
  const [keyword, setKeyword] = useState("")
  const [dialog, setDialog] = useState<MemberDialog>()
  const [updating, setUpdating] = useState<Set<string>>(new Set())
  const query = new URLSearchParams({ keyword: keyword.trim() })
  if (departmentId) query.set("departmentId", String(departmentId))
  const list = useDashboardPagedList<Member>(`/users?${query}`)
  const canCreate = allows(user, Permission.UserCreate)
  const canUpdate = allows(user, Permission.UserUpdate)
  const canStatus = allows(user, Permission.UserStatusUpdate)
  const canReset = allows(user, Permission.UserPasswordReset)
  const canAssign = allows(user, Permission.UserRoleAssign)
  const close = () => setDialog(undefined)
  const feedbackSuccess = (title: string) =>
    toast.add({ type: "success", title })

  async function toggleStatus(member: Member, enabled: boolean) {
    if (updating.has(member.id)) return
    setUpdating((current) => new Set(current).add(member.id))
    try {
      await write(`/users/${member.id}/status`, "PATCH", {
        status: enabled ? 1 : 2,
      })
      feedbackSuccess(enabled ? "用户已启用" : "用户已停用")
      list.reload()
    } catch (error) {
      toast.add({
        type: "error",
        title: errorMessage(error, "更新用户状态失败"),
      })
    } finally {
      setUpdating((current) => {
        const next = new Set(current)
        next.delete(member.id)
        return next
      })
    }
  }

  const columns: DataGridColumn<Member>[] = [
    {
      id: "id",
      header: "编号",
      size: 164,
      minSize: 140,
      accessorFn: (member) => member.id,
    },
    {
      id: "avatar",
      header: "头像",
      size: 88,
      minSize: 88,
      cell: ({ row: { original: member } }) => (
        <MemberAvatar
          key={`${member.id}:${member.avatarUrl ?? ""}`}
          member={member}
        />
      ),
    },
    {
      id: "displayName",
      header: "姓名",
      size: 164,
      minSize: 140,
      accessorFn: (member) => member.displayName,
    },
    {
      id: "username",
      header: "登录账号",
      size: 164,
      minSize: 140,
      accessorFn: (member) => member.username,
    },
    // {
    //   id: "user",
    //   header: "用户",
    //   accessorFn: memberName,
    //   size: 186,
    //   minSize: 120,
    //   enableHiding: false,
    //   cell: ({ row: { original: member } }) => (
    //     <>
    //       <div className="truncate font-medium" title={memberName(member)}>
    //         {memberName(member)}
    //       </div>
    //       <div
    //         className="truncate text-muted-foreground"
    //         title={member.username || "未设置登录账号"}
    //       >
    //         {member.username || "未设置登录账号"}
    //       </div>
    //     </>
    //   ),
    // },
    // {
    //   id: "contact",
    //   header: "联系方式",
    //   accessorFn: (member) =>
    //     [member.email, member.phone].filter(Boolean).join(" / ") || "—",
    //   size: 224,
    //   minSize: 150,
    //   cell: ({ row: { original: member } }) => (
    //     <>
    //       <div className="truncate" title={member.email ?? undefined}>
    //         {member.email || "—"}
    //       </div>
    //       <div className="truncate text-muted-foreground" title={member.phone}>
    //         {member.phone || "—"}
    //       </div>
    //     </>
    //   ),
    // },
    {
      id: "email",
      header: "邮箱",
      size: 164,
      minSize: 140,
      accessorFn: (member) => member.email,
    },
    {
      id: "phone",
      header: "电话",
      size: 164,
      minSize: 140,
      accessorFn: (member) => member.phone,
    },
    {
      id: "status",
      header: "状态",
      accessorFn: (member) => userStatusLabels[member.status],
      size: 92,
      minSize: 90,
      cell: ({ row: { original: member }, getValue }) =>
        member.status === 3 ? (
          <span>{String(getValue())}</span>
        ) : (
          <div className="flex items-center gap-2">
            <Switch
              aria-label={`${memberName(member)}的账号状态`}
              checked={member.status === 1}
              disabled={
                !canStatus ||
                !member.manageable ||
                user.id === member.id ||
                updating.has(member.id) ||
                list.loading
              }
              onCheckedChange={(enabled) => void toggleStatus(member, enabled)}
            />
            <span>{String(getValue())}</span>
          </div>
        ),
    },
    {
      id: "lastLogin",
      header: "最近登录",
      size: 164,
      minSize: 140,
      accessorFn: (member) => dateTime(member.lastLoginAt),
    },
    {
      id: "created",
      header: "创建时间",
      size: 164,
      minSize: 140,
      accessorFn: (member) => dateTime(member.createdAt),
    },
    dataGridActionsColumn<Member>(
      (member) => ({
        label: memberName(member),
        primary: canUpdate &&
          member.status !== 3 && {
            label: "编辑",
            disabled: !member.manageable,
            onSelect: () => setDialog({ kind: "edit", member }),
          },
        items: [
          canAssign && {
            label: "分配角色",
            disabled:
              !member.manageable || (member.id === user.id && !user.isOrgAdmin),
            onSelect: () => setDialog({ kind: "roles", member }),
          },
          user.isOrgAdmin && {
            label: "第三方身份",
            onSelect: () => setDialog({ kind: "identities", member }),
          },
          canReset &&
            member.status !== 3 && {
              label: "重置密码",
              disabled: !member.manageable,
              onSelect: () => setDialog({ kind: "reset", member }),
            },
        ],
      }),
      { inline: true }
    ),
  ]

  return (
    <section
      aria-label="人员列表"
      className="h-full min-h-[22rem] min-w-0 min-[851px]:p-4"
    >
      <DataGrid
        label="人员列表"
        initialColumnPinning={{ end: ["actions"] }}
        list={list}
        rowKey={(member) => member.id}
        filters={
          <Input
            aria-label="搜索用户"
            placeholder="搜索用户名、显示名称、邮箱或手机号"
            type="search"
            value={keyword}
            onChange={(event) => setKeyword(event.target.value)}
            className="min-w-40 flex-1 sm:max-w-xs"
          />
        }
        actions={
          <>
            {user.isOrgAdmin && (
              <Button
                variant="outline"
                onClick={() => setDialog({ kind: "settings" })}
              >
                第三方登录配置
              </Button>
            )}
            {canCreate && (
              <Invitations
                organization={user.organizationName || ""}
                departmentId={departmentId}
                departments={departments}
              />
            )}
            {canCreate && (
              <Button onClick={() => setDialog({ kind: "create" })}>
                <PlusIcon data-icon="inline-start" />
                新增用户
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
        emptyText={keyword.trim() ? "未找到匹配用户" : "暂无用户"}
        columns={columns}
      />
      {(dialog?.kind === "create" || dialog?.kind === "edit") && (
        <MemberEditor
          canEditEmail={canReset}
          member={"member" in dialog ? dialog.member : undefined}
          departmentId={departmentId}
          departments={departments}
          close={close}
          reload={list.reload}
          saved={(editing) => {
            feedbackSuccess(editing ? "用户信息已保存" : "用户已新增")
            onMembersChange()
            list.reload()
          }}
        />
      )}
      {dialog?.kind === "reset" && "member" in dialog && (
        <ActionDialog
          schema={passwordSchema}
          title="重置密码"
          description="重置后该用户当前登录会失效，需要使用新密码重新登录。"
          submit="确认重置"
          close={close}
          action={async (form) => {
            await write(`/users/${dialog.member.id}/reset-password`, "POST", {
              password: formText(form, "password"),
            })
            feedbackSuccess("密码已重置")
          }}
        >
          <PasswordFields label="新密码" />
        </ActionDialog>
      )}
      {dialog?.kind === "roles" && "member" in dialog && (
        <AssignRoles
          member={dialog.member}
          close={close}
          reload={list.reload}
        />
      )}
      {dialog?.kind === "settings" && (
        <ExternalLoginSettings
          close={close}
          saved={() => feedbackSuccess("第三方登录配置已保存")}
        />
      )}
      {dialog?.kind === "identities" && "member" in dialog && (
        <ExternalIdentityManagement user={dialog.member} close={close} />
      )}
    </section>
  )
}

function MemberEditor({
  canEditEmail,
  member,
  departmentId,
  departments,
  close,
  saved,
  reload,
}: {
  canEditEmail: boolean
  reload: () => void
  member?: Member
  departmentId: number
  departments: DepartmentNode[]
  close: () => void
  saved: (editing: boolean) => void
}) {
  const [department, setDepartment] = useState(
    member ? (member.departmentId ?? 0) : departmentId
  )
  const options = [
    { value: "0", label: "无部门" },
    ...departmentOptions(departments),
  ]
  return (
    <ActionDialog
      onConflict={reload}
      schema={member ? memberSchema : createMemberSchema}
      title={member ? "编辑用户" : "新增用户"}
      close={close}
      action={async (form) => {
        const data = {
          displayName: formText(form, "displayName").trim(),
          phone: formText(form, "phone"),
          departmentId: department,
          username: formText(form, "username").trim(),
        }

        if (member) {
          const { departmentId, displayName, email, phone, username } = member
          await write(`/users/${member.id}`, "PATCH", {
            ...data,
            ...(canEditEmail ? { email: formText(form, "email") } : {}),
            expected: { departmentId, displayName, email, phone, username },
          })
        } else {
          await write("/users", "POST", {
            ...data,
            email: formText(form, "email"),
            password: formText(form, "password"),
          })
        }
        saved(Boolean(member))
      }}
    >
      <div className="grid gap-2">
        <TextField
          label="登录账号"
          name="username"
          defaultValue={member?.username}
          autoComplete="username"
          maxLength={32}
          placeholder="填写邮箱后可留空"
        />
        <FieldDescription>{usernameHint}</FieldDescription>
      </div>
      <TextField
        label="显示名称"
        name="displayName"
        defaultValue={member?.displayName}
        required
      />
      <TextField
        label="邮箱"
        name="email"
        revalidate={["username"]}
        type="email"
        autoComplete="email"
        defaultValue={member?.email ?? ""}
        maxLength={128}
        readOnly={!!member && !canEditEmail}
      />
      {member && !canEditEmail && (
        <FieldDescription>修改邮箱需要重置用户密码的权限。</FieldDescription>
      )}
      <Field>
        <FieldLabel htmlFor="member-department">所属部门</FieldLabel>
        <TreeSelect
          id="member-department"
          placeholder="选择部门"
          searchPlaceholder="搜索部门"
          emptyText="没有匹配的部门"
          value={String(department)}
          options={options}
          onChange={(value) => setDepartment(Number(value))}
        />
      </Field>
      <TextField
        label="手机号"
        name="phone"
        type="tel"
        defaultValue={member?.phone}
        autoComplete="tel"
      />
      {!member && <PasswordFields label="初始密码" />}
    </ActionDialog>
  )
}

function AssignRoles({
  member,
  close,
  reload,
}: {
  member: Member
  close: () => void
  reload: () => void
}) {
  const options = useResource<Role[]>("/roles/options")
  const [roleIds, setRoleIds] = useState(member.roleIds ?? [])
  if (options.loading || options.error)
    return (
      <ReadDialog title="分配角色" close={close}>
        {options.error ? (
          <ReadError error={options.error} retry={options.reload} />
        ) : (
          <Loading />
        )}
      </ReadDialog>
    )
  return (
    <ActionDialog
      title="分配角色"
      close={close}
      schema={z.object({})}
      onConflict={reload}
      action={async () => {
        await write(`/users/${member.id}/roles`, "PUT", {
          roleIds,
          expectedRoleIds: member.roleIds,
        })
        toast.add({ type: "success", title: "角色已分配" })
        reload()
        window.dispatchEvent(new Event(profileUpdatedEvent))
      }}
    >
      {(options.data ?? []).map((role) => (
        <Field key={role.id} orientation="horizontal">
          <Checkbox
            id={`assign-${role.id}`}
            checked={roleIds.includes(role.id)}
            onCheckedChange={(checked) =>
              setRoleIds((ids) =>
                checked ? [...ids, role.id] : ids.filter((id) => id !== role.id)
              )
            }
          />
          <FieldLabel htmlFor={`assign-${role.id}`}>{role.name}</FieldLabel>
        </Field>
      ))}
      {roleIds.length === 0 && (
        <FieldDescription>保存后该用户将没有业务权限。</FieldDescription>
      )}
    </ActionDialog>
  )
}

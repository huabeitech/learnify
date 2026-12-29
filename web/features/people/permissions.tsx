"use client"

import { dialog } from "@/components/dialog"
import { ScrollArea } from "@/components/ui/scroll-area"

import { z } from "zod"
import { requiredText } from "@/lib/account-validation"

import { useWorkspaceGuard } from "@/hooks/use-workspace-guard"
import { EmptyState } from "@/components/empty-state"
import { toast } from "@/components/ui/toast"
import { useState } from "react"
import { PencilIcon, PlusIcon, SaveIcon } from "lucide-react"
import { ApiError, errorMessage } from "@/api/client"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Field, FieldLabel } from "@/components/ui/field"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"
import { Permission, permissionDefinitions } from "@/src/generated/permissions"
import { profileUpdatedEvent, type CurrentUser } from "@/lib/profile"
import {
  allows,
  write,
  type Permission as RolePermission,
  type Role,
} from "./api"
import { RoleMembers } from "./role-members"
import {
  ActionDialog,
  formText,
  Loading,
  ReadDialog,
  ReadError,
  TextField,
  useResource,
  Workspace,
} from "./shared"

type RoleForm = { id?: number }
type NextAction = { roleId: number } | { create: true }

export function Permissions({ user }: { user: CurrentUser }) {
  const roles = useResource<Role[]>("/roles")
  const permissions = useResource<RolePermission[]>("/permissions")
  const [selectedId, setSelectedId] = useState<number>()
  const [addedRole, setAddedRole] = useState<Role>()
  const [form, setForm] = useState<RoleForm>()
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  useWorkspaceGuard(dirty || saving)
  const entries = roles.data ?? []
  const selected =
    entries.find((role) => role.id === selectedId) ??
    (addedRole?.id === selectedId ? addedRole : undefined) ??
    entries[0]
  const canCreate = allows(user, Permission.RoleCreate)
  const canEdit = allows(user, Permission.RoleUpdate)
  const systemRole = selected?.roleType === "org_admin"

  function apply(next: NextAction) {
    if ("roleId" in next) {
      setDirty(false)
      setSelectedId(next.roleId)
    } else setForm({})
  }

  async function choose(next: NextAction) {
    if (saving) return
    if (
      dirty &&
      !(await dialog.confirm({
        type: "warning",
        destructive: true,
        title: "放弃权限修改？",
        content: "当前角色的权限配置尚未保存，继续操作将丢失本次修改。",
        cancelText: "继续编辑",
        confirmText: "放弃修改",
      }))
    )
      return
    apply(next)
  }

  if (roles.error || permissions.error)
    return (
      <ReadError
        error={roles.error ?? permissions.error ?? ""}
        retry={() => {
          roles.reload()
          permissions.reload()
        }}
      />
    )
  if (
    (!roles.data && roles.loading) ||
    (!permissions.data && permissions.loading)
  )
    return <Loading />

  return (
    <>
      <Workspace
        label="调整角色列表宽度"
        side={
          <aside
            aria-label="角色列表"
            className="flex h-full min-h-0 min-w-0 flex-col gap-2 p-3"
          >
            <div className="flex shrink-0 items-center justify-between gap-3">
              <h2 className="text-sm font-medium">角色列表</h2>
              <Badge
                variant="secondary"
                className="h-[22px] rounded-sm px-2 font-normal"
              >
                {entries.length}
              </Badge>
            </div>
            <ScrollArea className="min-h-0 flex-1 [&_[data-slot=scroll-area-viewport]]:overscroll-contain">
              <div className="flex flex-col gap-1 pr-2">
                {entries.map((role) => (
                  <Button
                    className="h-auto min-h-[54px] w-full shrink-0 justify-start px-2.5 py-2 text-left text-[13px] leading-normal hover:bg-muted"
                    variant="ghost"
                    aria-pressed={role.id === selected?.id}
                    disabled={saving}
                    key={role.id}
                    onClick={() => {
                      if (role.id !== selected?.id) choose({ roleId: role.id })
                    }}
                  >
                    <span className="block min-w-0">
                      <span className="block truncate font-medium">
                        {role.name}
                      </span>
                      {role.description && (
                        <span className="mt-0.5 block truncate text-xs leading-[18px] font-normal text-muted-foreground">
                          {role.description}
                        </span>
                      )}
                    </span>
                  </Button>
                ))}
              </div>
            </ScrollArea>
            {canCreate && (
              <Button
                variant="outline"
                className="h-8 w-full shrink-0 border-dashed font-normal"
                disabled={saving}
                onClick={() => choose({ create: true })}
              >
                <PlusIcon data-icon="inline-start" />
                添加角色
              </Button>
            )}
          </aside>
        }
      >
        <section className="flex h-full min-w-0 flex-col" aria-label="角色权限">
          {selected ? (
            <>
              <header className="grid gap-1 border-b border-sidebar-border px-4 py-4 [overflow-wrap:anywhere] md:px-5">
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="text-base leading-6 font-semibold">
                    {selected.name}
                  </h2>
                  {systemRole && (
                    <Badge
                      variant="secondary"
                      className="h-[22px] rounded-sm bg-(--nav-selected-bg) px-2 font-normal text-(--nav-selected-text)"
                    >
                      系统角色
                    </Badge>
                  )}
                  {!systemRole && canEdit && (
                    <Button
                      variant="link"
                      size="sm"
                      className="px-0 text-[color:var(--nav-selected-text)]"
                      disabled={saving}
                      onClick={() => setForm({ id: selected.id })}
                    >
                      <PencilIcon data-icon="inline-start" />
                      编辑角色
                    </Button>
                  )}
                </div>
                {selected.description && (
                  <p className="text-sm leading-[22px] text-muted-foreground">
                    {selected.description}
                  </p>
                )}
              </header>
              <div className="flex min-h-0 min-w-0 flex-1 flex-col px-4 pb-4">
                <RoleAccess
                  key={selected.id}
                  role={selected}
                  permissions={permissions.data ?? []}
                  user={user}
                  onDirty={setDirty}
                  onSaving={setSaving}
                />
              </div>
            </>
          ) : (
            <EmptyState compact text="暂无角色" className="m-auto" />
          )}
        </section>
      </Workspace>
      {form && (
        <RoleEditor
          roleId={form.id}
          close={() => setForm(undefined)}
          saved={(role) => {
            if (form.id === undefined) {
              setAddedRole(role)
              setSelectedId(role.id)
              setDirty(false)
            }
            toast.add({
              type: "success",
              title: form.id === undefined ? "角色已新增" : "角色已更新",
            })
            roles.reload()
          }}
        />
      )}
    </>
  )
}

function RoleEditor({
  roleId,
  close,
  saved,
}: {
  roleId?: number
  close: () => void
  saved: (role: Role) => void
}) {
  if (roleId !== undefined)
    return <EditRole roleId={roleId} close={close} saved={saved} />
  return <RoleFormDialog close={close} saved={saved} />
}

function EditRole({
  roleId,
  close,
  saved,
}: {
  roleId: number
  close: () => void
  saved: (role: Role) => void
}) {
  const role = useResource<Role>(`/roles/${roleId}`)
  if (role.data)
    return <RoleFormDialog role={role.data} close={close} saved={saved} />
  return (
    <ReadDialog title="编辑角色" close={close}>
      {role.error ? (
        <ReadError error={role.error} retry={role.reload} />
      ) : (
        <Loading />
      )}
    </ReadDialog>
  )
}

function RoleFormDialog({
  role,
  close,
  saved,
}: {
  role?: Role
  close: () => void
  saved: (role: Role) => void
}) {
  return (
    <ActionDialog
      schema={z.object({ "role-name": requiredText("请输入角色名称") })}
      title={role ? "编辑角色" : "添加角色"}
      close={close}
      action={async (form) => {
        const name = formText(form, "role-name").trim()
        const data = { name, description: formText(form, "role-description") }
        saved(
          await write<Role>(
            role ? `/roles/${role.id}` : "/roles",
            role ? "PUT" : "POST",
            data
          )
        )
      }}
    >
      <TextField
        label="角色名称"
        name="role-name"
        defaultValue={role?.name}
        maxLength={128}
        required
      />
      <Field>
        <FieldLabel htmlFor="role-description">角色描述</FieldLabel>
        <Textarea
          id="role-description"
          name="role-description"
          defaultValue={role?.description}
          maxLength={200}
          rows={4}
        />
      </Field>
    </ActionDialog>
  )
}

function RoleAccess({
  role,
  permissions,
  user,
  onDirty,
  onSaving,
}: {
  role: Role
  permissions: RolePermission[]
  user: CurrentUser
  onDirty: (dirty: boolean) => void
  onSaving: (saving: boolean) => void
}) {
  const resource = useResource<{ permissionCodes?: string[] } | null>(
    `/roles/${role.id}/permissions`
  )
  if (resource.error)
    return <ReadError error={resource.error} retry={resource.reload} />
  if (resource.loading) return <Loading />
  return (
    <RoleAccessForm
      role={role}
      permissions={permissions}
      user={user}
      initial={resource.data?.permissionCodes ?? []}
      reload={resource.reload}
      onDirty={onDirty}
      onSaving={onSaving}
    />
  )
}

function RoleAccessForm({
  role,
  permissions,
  user,
  initial,
  reload,
  onDirty,
  onSaving,
}: {
  role: Role
  permissions: RolePermission[]
  user: CurrentUser
  initial: string[]
  reload: () => void
  onDirty: (dirty: boolean) => void
  onSaving: (saving: boolean) => void
}) {
  const [conflict, setConflict] = useState("")
  const [baseline, setBaseline] = useState(initial)
  const [draft, setDraft] = useState(initial)
  const [saving, setSaving] = useState(false)
  const system = role.roleType === "org_admin"
  const mayDelegate = (code: string) =>
    Boolean(
      user.isOrgAdmin ||
      (permissionDefinitions.find((item) => item.Code === code)?.Delegable &&
        allows(user, code))
    )
  const readOnly =
    system ||
    !allows(user, Permission.RolePermissionAssign) ||
    (!user.isOrgAdmin &&
      (user.roleIds?.includes(role.id) ||
        baseline.some((code) => !mayDelegate(code))))
  const dirty = !sameSet(draft, baseline)
  const groups = new Map<string, RolePermission[]>()
  for (const permission of permissions) {
    const items = groups.get(permission.module) ?? []
    items.push(permission)
    groups.set(permission.module, items)
  }
  const mayManageMembers =
    allows(user, Permission.UserRoleAssign) &&
    Boolean(user.isOrgAdmin || (!system && baseline.every(mayDelegate)))

  function change(code: string, checked: boolean) {
    const next = new Set(draft)
    const removed = new Set<string>()
    if (checked) next.add(code)
    else {
      next.delete(code)
      removed.add(code)
    }
    let changed = true
    while (changed) {
      changed = false
      for (const definition of permissionDefinitions) {
        if (!next.has(definition.Code)) continue
        if (definition.Dependencies.some((code) => removed.has(code))) {
          next.delete(definition.Code)
          removed.add(definition.Code)
          changed = true
        } else {
          for (const dependency of definition.Dependencies) {
            if (next.has(dependency)) continue
            next.add(dependency)
            changed = true
          }
        }
      }
    }
    const values = [...next]
    setDraft(values)
    onDirty(!sameSet(values, baseline))
    if (removed.size > 1)
      toast.add({ type: "info", title: "已同时取消依赖该查看权限的操作" })
  }

  async function save() {
    if (!dirty || readOnly || saving) return
    setSaving(true)
    onSaving(true)
    try {
      await write(`/roles/${role.id}/permissions`, "PUT", {
        permissionCodes: draft,
        expectedPermissionCodes: baseline,
      })
      setBaseline(draft)
      onDirty(false)
      toast.add({ type: "success", title: "权限配置已保存" })
      window.dispatchEvent(new Event(profileUpdatedEvent))
    } catch (error) {
      if (error instanceof ApiError && error.status === 409)
        setConflict(error.message)
      else
        toast.add({ type: "error", title: errorMessage(error, "权限保存失败") })
    } finally {
      setSaving(false)
      onSaving(false)
    }
  }

  return (
    <Tabs defaultValue="permissions" className="min-h-0 min-w-0 flex-1 gap-0">
      <TabsList variant="line" className="workspace-section-tabs border-b">
        <TabsTrigger value="permissions">权限分配</TabsTrigger>
        <TabsTrigger
          value="members"
          disabled={!allows(user, Permission.UserView)}
        >
          用户管理
        </TabsTrigger>
      </TabsList>
      <TabsContent
        value="permissions"
        className="flex min-w-0 flex-col gap-3 pt-4"
      >
        <div className="@container grid divide-y divide-sidebar-border overflow-hidden rounded-md border border-sidebar-border">
          {[...groups].map(([module, items]) => (
            <section
              key={module}
              aria-label={items[0].moduleName}
              className="grid min-w-0 @min-[521px]:grid-cols-[7em_minmax(0,1fr)]"
            >
              <h3 className="flex items-center border-b border-sidebar-border bg-sidebar-accent/50 px-3 py-2 text-sm font-medium @min-[521px]:border-e @min-[521px]:border-b-0">
                {items[0].moduleName}
              </h3>
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(140px,100%),1fr))] items-center gap-x-2 gap-y-1 p-2">
                {items.map((permission) => (
                  <Field
                    key={permission.code}
                    orientation="horizontal"
                    className="min-h-11 gap-2 rounded-sm px-2 py-1 not-has-data-disabled:hover:bg-sidebar-accent has-data-checked:text-[color:var(--nav-selected-text)] md:min-h-9"
                  >
                    <Checkbox
                      id={`permission-${permission.code}`}
                      className="data-disabled:opacity-100! data-disabled:data-checked:border-input data-disabled:data-checked:bg-muted data-disabled:data-checked:text-muted-foreground dark:data-disabled:data-checked:bg-muted"
                      checked={system || draft.includes(permission.code)}
                      disabled={
                        readOnly || saving || !mayDelegate(permission.code)
                      }
                      onCheckedChange={(checked) =>
                        change(permission.code, checked)
                      }
                    />
                    <FieldLabel
                      className="font-normal"
                      htmlFor={`permission-${permission.code}`}
                    >
                      {permission.name}
                    </FieldLabel>
                  </Field>
                ))}
              </div>
            </section>
          ))}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            disabled={readOnly || !dirty || saving || Boolean(conflict)}
            onClick={() => void save()}
          >
            <SaveIcon data-icon="inline-start" />
            {saving ? "正在保存…" : "保存"}
          </Button>
          {conflict && (
            <>
              <span role="alert" className="text-sm text-destructive">
                {conflict}
              </span>
              <Button
                variant="outline"
                onClick={() => {
                  onDirty(false)
                  reload()
                }}
              >
                放弃修改并重新加载
              </Button>
            </>
          )}
        </div>
      </TabsContent>
      {allows(user, Permission.UserView) && (
        <TabsContent value="members" className="min-h-0 pt-3">
          <RoleMembers role={role} editable={mayManageMembers} user={user} />
        </TabsContent>
      )}
    </Tabs>
  )
}

function sameSet(left: string[], right: string[]) {
  return (
    left.length === right.length && left.every((value) => right.includes(value))
  )
}

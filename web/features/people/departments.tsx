"use client"

import { Permission } from "@/src/generated/permissions"

import { ScrollArea } from "@/components/ui/scroll-area"

import { z } from "zod"
import { requiredText } from "@/lib/account-validation"

import { toast } from "@/components/ui/toast"
import { useState, type DragEvent } from "react"
import {
  EllipsisIcon,
  FolderIcon,
  FolderOpenIcon,
  PlusIcon,
  UsersRoundIcon,
} from "lucide-react"
import { cn } from "@/lib/utils"
import { errorMessage } from "@/api/client"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { WorkspaceTreeNode } from "@/components/workspace-tree-node"
import { Input } from "@/components/ui/input"
import type { CurrentUser } from "@/lib/profile"
import { allows, write, type DepartmentOverview } from "./api"
import {
  ancestors,
  departmentTree,
  filterTree,
  type DepartmentNode,
} from "./department-tree"
import { MemberList } from "./members"
import {
  ActionDialog,
  formText,
  Loading,
  ReadError,
  TextField,
  useResource,
  Workspace,
} from "./shared"

type Placement = "before" | "after" | "inside"
type Drop = { targetId: number; placement: Placement }
type Edit = { action: "add" | "rename"; targetId: number }

export function Departments({ user }: { user: CurrentUser }) {
  const resource = useResource<DepartmentOverview>(
    "/departments/tree?summary=true"
  )
  const departments = resource.data?.departments ?? []
  const tree = departmentTree(departments)
  const byId = new Map(
    departments.map((department) => [department.id, department])
  )
  const manage = allows(user, Permission.DepartmentManage)
  const view = allows(user, Permission.UserView)
  const [selected, setSelected] = useState(0)
  const [search, setSearch] = useState("")
  const [expanded, setExpanded] = useState<Set<number>>()
  const [searchExpanded, setSearchExpanded] = useState<Set<number>>()
  const [dialog, setDialog] = useState<Edit>()
  const [menuId, setMenuId] = useState<number>()
  const [drop, setDrop] = useState<Drop>()
  const [moving, setMoving] = useState(false)
  const [dragged, setDragged] = useState<number | null>(null)
  const query = search.trim().toLocaleLowerCase()
  const visible = query ? filterTree(tree, query) : tree
  const normalExpanded = expanded ?? new Set(tree.map((node) => node.id))
  const canDrag = manage && !query && !moving && !resource.loading
  const current = byId.get(selected)
  const addLabel = current ? "新建子部门" : "新建部门"

  function choose(id: number) {
    setSelected(id)
    setExpanded(
      new Set([...normalExpanded, ...ancestors(byId, id).slice(0, -1)])
    )
    setSearch("")
    setSearchExpanded(undefined)
  }

  function findDrop(event: DragEvent, targetId: number): Drop | undefined {
    if (
      !canDrag ||
      dragged === null ||
      ancestors(byId, targetId).includes(dragged)
    )
      return
    if (targetId === 0) return { targetId, placement: "inside" }
    const { top, height } = event.currentTarget.getBoundingClientRect()
    const ratio = (event.clientY - top) / height
    return {
      targetId,
      placement: ratio < 0.25 ? "before" : ratio > 0.75 ? "after" : "inside",
    }
  }

  function dropProps(targetId: number) {
    return {
      onDragOver(event: DragEvent<HTMLElement>) {
        const next = findDrop(event, targetId)
        if (next) {
          event.preventDefault()
          event.dataTransfer.dropEffect = "move"
        }
        setDrop((previous) =>
          previous?.targetId === next?.targetId &&
          previous?.placement === next?.placement
            ? previous
            : next
        )
      },
      onDragLeave(event: DragEvent<HTMLElement>) {
        if (
          !(event.relatedTarget instanceof Node) ||
          !event.currentTarget.contains(event.relatedTarget)
        )
          setDrop(undefined)
      },
      onDrop(event: DragEvent<HTMLElement>) {
        const target = findDrop(event, targetId)
        const id = dragged
        setDragged(null)
        setDrop(undefined)
        if (!target || id === null) return
        event.preventDefault()
        setMoving(true)
        const destination =
          target.placement === "inside"
            ? target.targetId
            : (byId.get(target.targetId)?.parentId ?? 0)
        const activePath = ancestors(byId, selected)
        const movedIndex = activePath.indexOf(id)
        void write(`/departments/${id}/move`, "PUT", target)
          .then(() => {
            setExpanded(
              new Set([
                ...normalExpanded,
                ...ancestors(byId, destination),
                ...(movedIndex < 0 ? [] : activePath.slice(movedIndex, -1)),
              ])
            )
            toast.add({ type: "success", title: "部门位置已保存" })
            resource.reload()
          })
          .catch((error: unknown) =>
            toast.add({
              type: "error",
              title: errorMessage(error, "部门移动失败"),
            })
          )
          .finally(() => setMoving(false))
      },
    }
  }

  function renderTree(nodes: DepartmentNode[]) {
    return (
      <ul className="grid gap-0.5">
        {nodes.map((node) => {
          const openSet = query ? searchExpanded : normalExpanded
          const open = openSet?.has(node.id) ?? true
          const active = selected === node.id
          const placement =
            drop?.targetId === node.id ? drop.placement : undefined
          const Icon =
            open && node.children.length ? FolderOpenIcon : FolderIcon
          return (
            <WorkspaceTreeNode
              key={node.id}
              label={node.name}
              icon={Icon}
              selected={active}
              dropPlacement={placement}
              {...dropProps(node.id)}
              onContextMenu={(event) => {
                if (!manage) return
                event.preventDefault()
                setMenuId(node.id)
              }}
              branch={
                node.children.length > 0
                  ? {
                      expanded: open,
                      onToggle: () => {
                        const next = new Set(
                          openSet ?? expandedBranches(visible)
                        )
                        if (open) next.delete(node.id)
                        else next.add(node.id)
                        if (query) setSearchExpanded(next)
                        else setExpanded(next)
                      },
                    }
                  : undefined
              }
              selectProps={{
                draggable: canDrag,
                onDragStart: (event) => {
                  setDragged(node.id)
                  event.dataTransfer.effectAllowed = "move"
                  event.dataTransfer.setData("text/plain", node.name)
                },
                onDragEnd: () => {
                  setDragged(null)
                  setDrop(undefined)
                },
                onClick: () => choose(node.id),
              }}
              suffix={
                <span
                  className="ml-auto text-xs text-muted-foreground"
                  aria-label={`本部门及下级共 ${node.members} 人`}
                >
                  {node.members}
                </span>
              }
              actions={
                manage && (
                  <DropdownMenu
                    open={menuId === node.id}
                    onOpenChange={(open) =>
                      setMenuId(open ? node.id : undefined)
                    }
                  >
                    <DropdownMenuTrigger
                      render={
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label={`${node.name}的部门操作`}
                        />
                      }
                    >
                      <EllipsisIcon />
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuGroup>
                        <DropdownMenuItem
                          onClick={() =>
                            setDialog({ action: "add", targetId: node.id })
                          }
                        >
                          添加下级部门
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          onClick={() =>
                            setDialog({ action: "rename", targetId: node.id })
                          }
                        >
                          改名
                        </DropdownMenuItem>
                      </DropdownMenuGroup>
                    </DropdownMenuContent>
                  </DropdownMenu>
                )
              }
            >
              {open && node.children.length > 0 && renderTree(node.children)}
            </WorkspaceTreeNode>
          )
        })}
      </ul>
    )
  }

  const side = (
    <ScrollArea className="h-full min-h-0 min-w-0 [&_[data-slot=scroll-area-viewport]]:overscroll-contain">
      <aside
        aria-label="部门列表"
        className="flex min-h-full flex-col gap-2 p-3"
      >
        <div className="flex gap-2">
          <Input
            type="search"
            aria-label="搜索部门"
            placeholder="搜索部门"
            value={search}
            onChange={(event) => {
              setSearch(event.target.value)
              setSearchExpanded(undefined)
            }}
          />
          {manage && (
            <Button
              variant="outline"
              size="icon"
              aria-label={addLabel}
              title={addLabel}
              disabled={resource.loading || moving || Boolean(resource.error)}
              onClick={() => setDialog({ action: "add", targetId: selected })}
            >
              <PlusIcon />
            </Button>
          )}
        </div>
        {resource.error && (
          <ReadError error={resource.error} retry={resource.reload} />
        )}
        <Button
          variant={selected === 0 ? "secondary" : "ghost"}
          aria-pressed={selected === 0}
          className={cn(
            "justify-start",
            drop?.targetId === 0 && "ring-1 ring-primary ring-inset"
          )}
          onClick={() => choose(0)}
          {...dropProps(0)}
        >
          <UsersRoundIcon data-icon="inline-start" />
          全部人员
          {resource.data && (
            <span className="ml-auto text-xs text-muted-foreground">
              {resource.data.totalMembers}
            </span>
          )}
        </Button>
        {resource.loading && !resource.data ? <Loading /> : renderTree(visible)}
        {query && !visible.length && (
          <p role="status" className="text-sm text-muted-foreground">
            没有匹配的部门
          </p>
        )}
      </aside>
    </ScrollArea>
  )

  return (
    <>
      <Workspace side={side} label="调整部门列表宽度" initialPosition={12}>
        {view ? (
          <MemberList
            user={user}
            departmentId={selected}
            departments={tree}
            onMembersChange={resource.reload}
          />
        ) : undefined}
      </Workspace>
      {dialog && (
        <ActionDialog
          schema={z.object({
            "department-name": requiredText("请输入部门名称"),
          })}
          title={
            dialog.action === "rename"
              ? "部门改名"
              : dialog.targetId
                ? `在「${byId.get(dialog.targetId)?.name}」下添加部门`
                : "新建部门"
          }
          close={() => setDialog(undefined)}
          action={async (form) => {
            const name = formText(form, "department-name").trim()
            if (dialog.action === "rename")
              await write(`/departments/${dialog.targetId}`, "PUT", { name })
            else {
              await write("/departments", "POST", {
                name,
                parentId: dialog.targetId,
              })
              setExpanded(
                new Set([
                  ...normalExpanded,
                  ...ancestors(byId, dialog.targetId),
                ])
              )
            }
            toast.add({
              type: "success",
              title: dialog.action === "rename" ? "部门已改名" : "部门已新增",
            })
            setSearch("")
            setSearchExpanded(undefined)
            resource.reload()
          }}
        >
          <TextField
            name="department-name"
            label="部门名称"
            defaultValue={
              dialog.action === "rename" ? byId.get(dialog.targetId)?.name : ""
            }
            required
            onKeyDown={(event) => {
              if (
                event.key === "Enter" &&
                (event.nativeEvent.isComposing ||
                  event.nativeEvent.keyCode === 229)
              )
                event.preventDefault()
            }}
          />
        </ActionDialog>
      )}
    </>
  )
}

function expandedBranches(nodes: DepartmentNode[]): number[] {
  return nodes.flatMap((node) =>
    node.children.length ? [node.id, ...expandedBranches(node.children)] : []
  )
}

import { useId, useMemo, useState, type ReactNode } from "react"
import { ChevronDown, ChevronRight, Search, X } from "lucide-react"
import { ReadError } from "@/components/dashboard/list/list-feedback"
import { ProjectDialog } from "@/components/project-dialog"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { ScrollArea } from "@/components/ui/scroll-area"
import { Separator } from "@/components/ui/separator"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  ancestors,
  departmentTree,
  filterTree,
  type DepartmentNode,
} from "@/features/people/department-tree"
import { cn } from "@/lib/utils"
import type { AudienceSources, useAudienceSources } from "./api"
import type { Audience } from "./types"

const tabs = [
  { value: "users", label: "人员" },
  { value: "departments", label: "部门" },
] as const

const tabClassName = "min-w-14 px-2 after:bg-primary"
const panelClassName =
  "flex min-h-0 flex-col focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring [&[hidden]]:hidden"
const audienceBackdrop = {
  forceRender: true,
  className: "bg-black/35 supports-backdrop-filter:backdrop-blur-none",
}

function useAudienceDirectory(sources: AudienceSources | undefined) {
  return useMemo(() => {
    const people = new Map(sources?.people.map((person) => [person.id, person]))
    const departments = new Map(
      sources?.departments.map((department) => [department.id, department])
    )
    return {
      personName: (id: string) =>
        people.get(id)?.name ?? `人员 ${id.slice(0, 8)}`,
      personDepartment: (id: string) => {
        const departmentId = people.get(id)?.departmentId
        return departmentId == null
          ? undefined
          : departments.get(departmentId)?.name
      },
      departmentName: (id: number) =>
        departments.get(id)?.name ?? `部门 #${id}`,
      departmentPath: (id: number) =>
        ancestors(departments, id)
          .map((part) => departments.get(part)!.name)
          .join(" / "),
    }
  }, [sources])
}

function includesKeyword(text: string, keyword: string) {
  return text.toLocaleLowerCase().includes(keyword.trim().toLocaleLowerCase())
}

function AudienceSearch({
  label,
  value,
  onChange,
}: {
  label: string
  value: string
  onChange: (value: string) => void
}) {
  return (
    <div className="relative shrink-0">
      <Search
        aria-hidden="true"
        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="search"
        className="pl-9"
        aria-label={label}
        placeholder={label}
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
    </div>
  )
}

function EmptyList({ children }: { children: ReactNode }) {
  return (
    <p className="px-2 py-6 text-center text-sm text-muted-foreground">
      {children}
    </p>
  )
}

function SelectRow({
  name,
  description,
  checked,
  change,
}: {
  name: string
  description?: string
  checked: boolean
  change: (checked: boolean) => void
}) {
  const id = useId()
  return (
    <label
      htmlFor={id}
      className={cn(
        "flex min-h-10 min-w-0 flex-1 cursor-pointer items-center gap-2.5 rounded-md px-2 py-1.5 text-sm hover:bg-accent",
        checked && "bg-primary/10 hover:bg-primary/10"
      )}
    >
      <Checkbox id={id} checked={checked} onCheckedChange={change} />
      <span className="min-w-0 flex-1 wrap-anywhere">{name}</span>
      {description && (
        <span className="w-[46%] min-w-0 text-xs wrap-anywhere text-muted-foreground">
          {description}
        </span>
      )}
    </label>
  )
}

function DepartmentRows({
  nodes,
  selected,
  collapsed,
  searching,
  toggleBranch,
  change,
}: {
  nodes: DepartmentNode[]
  selected: Set<number>
  collapsed: Set<number>
  searching: boolean
  toggleBranch: (id: number) => void
  change: (id: number, checked: boolean) => void
}) {
  return (
    <ul className="grid min-w-0 gap-1">
      {nodes.map((department) => {
        const hasChildren = department.children.length > 0
        const expanded = searching || !collapsed.has(department.id)
        return (
          <li key={department.id} className="min-w-0">
            <div className="flex min-w-0 items-center gap-1">
              {hasChildren && !searching ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`${expanded ? "收起" : "展开"}${department.name}`}
                  aria-expanded={expanded}
                  onClick={() => toggleBranch(department.id)}
                >
                  {expanded ? <ChevronDown /> : <ChevronRight />}
                </Button>
              ) : (
                <span aria-hidden="true" className="w-6 shrink-0" />
              )}
              <SelectRow
                name={department.name}
                checked={selected.has(department.id)}
                change={(checked) => change(department.id, checked)}
              />
            </div>
            {hasChildren && expanded && (
              <div className="ml-3 border-l pl-2">
                <DepartmentRows
                  nodes={department.children}
                  selected={selected}
                  collapsed={collapsed}
                  searching={searching}
                  toggleBranch={toggleBranch}
                  change={change}
                />
              </div>
            )}
          </li>
        )
      })}
    </ul>
  )
}

export function AudiencePicker({
  audience,
  sources,
  close,
  confirm,
  includeDescendants,
  searchAccounts = false,
}: {
  audience: Audience
  sources: AudienceSources
  close: () => void
  confirm: (audience: Audience, includeDescendants?: boolean) => void
  includeDescendants?: boolean
  searchAccounts?: boolean
}) {
  const directory = useAudienceDirectory(sources)
  const [draft, setDraft] = useState(audience)
  const [descendants, setDescendants] = useState(includeDescendants)
  const [personSearch, setPersonSearch] = useState("")
  const [departmentSearch, setDepartmentSearch] = useState("")
  const [collapsed, setCollapsed] = useState<Set<number>>(() => new Set())
  const tree = useMemo(
    () => departmentTree(sources.departments),
    [sources.departments]
  )
  const departmentQuery = departmentSearch.trim().toLocaleLowerCase()
  const visibleDepartments = departmentQuery
    ? filterTree(tree, departmentQuery)
    : tree
  const visiblePeople = sources.people.filter(
    ({ id, name, username }) =>
      includesKeyword(name, personSearch) ||
      (searchAccounts && includesKeyword(username ?? "", personSearch)) ||
      includesKeyword(directory.personDepartment(id) ?? "", personSearch)
  )
  const selectedUsers = new Set(draft.users)
  const selectedDepartments = new Set(draft.departments)

  function selectPerson(id: string, checked: boolean) {
    setDraft((current) => ({
      ...current,
      users: checked
        ? [...new Set([...current.users, id])]
        : current.users.filter((item) => item !== id),
    }))
  }

  function selectDepartment(id: number, checked: boolean) {
    setDraft((current) => ({
      ...current,
      departments: checked
        ? [...new Set([...current.departments, id])]
        : current.departments.filter((item) => item !== id),
    }))
  }

  function toggleBranch(id: number) {
    setCollapsed((current) => {
      const next = new Set(current)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <ProjectDialog
      open
      title="选择参与对象"
      size="xl"
      backdropProps={audienceBackdrop}
      onOpenChange={(open) => {
        if (!open) close()
      }}
      contentClassName="h-[min(37.25rem,calc(100dvh-2rem))] sm:max-w-[52rem]"
      headerClassName="border-b py-4"
      bodyScrollable={false}
      footerClassName="flex-row justify-end"
      footer={
        <>
          <Button type="button" variant="outline" onClick={close}>
            取消
          </Button>
          <Button type="button" onClick={() => confirm(draft, descendants)}>
            确认选择
          </Button>
        </>
      }
    >
      <div className="grid size-full min-h-0 grid-rows-2 sm:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] sm:grid-rows-1">
        <Tabs
          defaultValue="users"
          className="min-h-0 min-w-0 gap-3 px-4 py-3 sm:px-6"
        >
          <div className="shrink-0 border-b">
            <TabsList variant="line" aria-label="可选对象">
              {tabs.map(({ value, label }) => (
                <TabsTrigger key={value} value={value} className={tabClassName}>
                  {label}
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
          <TabsContent
            value="users"
            keepMounted
            className={cn(panelClassName, "gap-2")}
          >
            <AudienceSearch
              label={searchAccounts ? "搜索姓名或账号" : "搜索姓名"}
              value={personSearch}
              onChange={setPersonSearch}
            />
            <ScrollArea aria-label="可选人员列表" className="min-h-0 flex-1">
              {visiblePeople.length ? (
                <ul className="grid gap-1 pr-3">
                  {visiblePeople.map(({ id, name }) => (
                    <li key={id} className="min-w-0">
                      <SelectRow
                        name={name}
                        description={directory.personDepartment(id)}
                        checked={selectedUsers.has(id)}
                        change={(checked) => selectPerson(id, checked)}
                      />
                    </li>
                  ))}
                </ul>
              ) : (
                <EmptyList>
                  {personSearch.trim() ? "未找到人员" : "暂无可选人员"}
                </EmptyList>
              )}
            </ScrollArea>
          </TabsContent>
          <TabsContent
            value="departments"
            keepMounted
            className={cn(panelClassName, "gap-2")}
          >
            <AudienceSearch
              label="搜索部门"
              value={departmentSearch}
              onChange={setDepartmentSearch}
            />
            <ScrollArea
              aria-label="可选部门列表"
              className="min-h-0 flex-1 pr-3"
            >
              {visibleDepartments.length ? (
                <DepartmentRows
                  nodes={visibleDepartments}
                  selected={selectedDepartments}
                  collapsed={collapsed}
                  searching={!!departmentQuery}
                  toggleBranch={toggleBranch}
                  change={selectDepartment}
                />
              ) : (
                <EmptyList>
                  {departmentQuery ? "未找到部门" : "暂无可选部门"}
                </EmptyList>
              )}
            </ScrollArea>
            {descendants !== undefined && (
              <label className="flex shrink-0 items-center gap-2 text-sm">
                <Checkbox
                  checked={descendants}
                  onCheckedChange={(checked) =>
                    setDescendants(checked === true)
                  }
                />
                包含所选部门的下级部门
              </label>
            )}
          </TabsContent>
        </Tabs>

        <Tabs
          defaultValue="users"
          className="min-h-0 min-w-0 gap-3 border-t bg-muted/40 px-4 py-3 sm:border-t-0 sm:border-l sm:px-6"
        >
          <div className="flex shrink-0 items-center gap-3 border-b">
            <span className="shrink-0 text-sm font-semibold">已选</span>
            <TabsList variant="line" aria-label="已选对象">
              {tabs.map(({ value, label }) => (
                <TabsTrigger
                  key={value}
                  value={value}
                  className={cn(tabClassName, "group/selected min-w-16")}
                >
                  {label}
                  <span className="text-xs text-muted-foreground tabular-nums group-data-active/selected:text-primary">
                    {draft[value].length}
                  </span>
                </TabsTrigger>
              ))}
            </TabsList>
          </div>
          <TabsContent value="users" keepMounted className={panelClassName}>
            <SelectedList
              empty="尚未选择人员"
              label="已选人员列表"
              rows={draft.users.map((id) => ({
                id,
                name: directory.personName(id),
                description: directory.personDepartment(id),
                remove: () => selectPerson(id, false),
              }))}
            />
          </TabsContent>
          <TabsContent
            value="departments"
            keepMounted
            className={panelClassName}
          >
            <SelectedList
              empty="尚未选择部门"
              label="已选部门列表"
              rows={draft.departments.map((id) => ({
                id,
                name:
                  directory.departmentPath(id) || directory.departmentName(id),
                remove: () => selectDepartment(id, false),
              }))}
            />
          </TabsContent>
        </Tabs>
      </div>
    </ProjectDialog>
  )
}

function SelectedList({
  label,
  empty,
  rows,
}: {
  label: string
  empty: string
  rows: {
    id: string | number
    name: string
    description?: string
    remove: () => void
  }[]
}) {
  return (
    <ScrollArea aria-label={label} className="min-h-0 flex-1">
      {rows.length ? (
        <ul className="divide-y pr-3">
          {rows.map(({ id, name, description, remove }) => (
            <li
              key={id}
              className="flex min-h-8 min-w-0 items-center gap-2 py-0.5"
            >
              <span className="min-w-0 flex-1 wrap-anywhere">{name}</span>
              {description && (
                <span className="w-[42%] min-w-0 text-xs wrap-anywhere text-muted-foreground">
                  {description}
                </span>
              )}
              <Button
                type="button"
                variant="ghost"
                size="icon-xs"
                aria-label={`移除${name}`}
                onClick={remove}
              >
                <X />
              </Button>
            </li>
          ))}
        </ul>
      ) : (
        <EmptyList>{empty}</EmptyList>
      )}
    </ScrollArea>
  )
}

function AudienceRoster({
  people,
  close,
}: {
  people: { id: string; name: string; department?: string; source: string }[]
  close: () => void
}) {
  const [search, setSearch] = useState("")
  const matches = people.filter(
    ({ name, department }) =>
      includesKeyword(name, search) || includesKeyword(department ?? "", search)
  )
  return (
    <ProjectDialog
      open
      title="当前可参与名单"
      size="lg"
      backdropProps={audienceBackdrop}
      onOpenChange={(open) => {
        if (!open) close()
      }}
      contentClassName="h-[min(38rem,calc(100dvh-2rem))]"
      bodyScrollable={false}
      headerClassName="border-b py-4"
      footer={
        <Button type="button" variant="outline" onClick={close}>
          关闭
        </Button>
      }
    >
      <div className="flex h-full min-h-0 flex-col gap-3 p-4 sm:p-6">
        <div className="flex shrink-0 flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-baseline gap-2">
            <strong>共 {people.length} 人</strong>
            <span className="text-xs text-muted-foreground">
              名单随部门成员变动更新
            </span>
          </div>
          <AudienceSearch
            label="搜索名单"
            value={search}
            onChange={setSearch}
          />
        </div>
        <ScrollArea aria-label="当前可参与名单" className="min-h-0 flex-1">
          <table className="w-full table-fixed text-left text-sm">
            <thead className="sticky top-0 bg-muted text-muted-foreground">
              <tr>
                <th scope="col" className="px-2 py-2 font-medium">
                  姓名
                </th>
                <th scope="col" className="px-2 py-2 font-medium">
                  直属部门
                </th>
                <th scope="col" className="px-2 py-2 font-medium">
                  参与来源
                </th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {matches.map(({ id, name, department, source }) => (
                <tr key={id}>
                  <td className="px-2 py-2 wrap-anywhere">{name}</td>
                  <td className="px-2 py-2 wrap-anywhere text-muted-foreground">
                    {department ?? "—"}
                  </td>
                  <td className="px-2 py-2 wrap-anywhere text-muted-foreground">
                    {source}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {!matches.length && (
            <EmptyList>
              {search.trim() ? "未找到人员" : "暂无可参与人员"}
            </EmptyList>
          )}
        </ScrollArea>
      </div>
    </ProjectDialog>
  )
}

export function PracticeAudienceScope({
  audience,
  source,
  change,
  disabled,
}: {
  audience: Audience
  source: ReturnType<typeof useAudienceSources>
  change?: (audience: Audience) => void
  disabled: boolean
}) {
  const [modal, setModal] = useState<"picker" | "roster">()
  const { sources, error, reload } = source
  const directory = useAudienceDirectory(sources)
  const selected = audience.users.length + audience.departments.length > 0
  const roster = useMemo(() => {
    if (!sources || audience.all) return []
    const users = new Set(audience.users)
    const departments = new Set(audience.departments)
    return sources.people.flatMap((person) => {
      const direct = users.has(person.id)
      const department =
        person.departmentId != null && departments.has(person.departmentId)
      return direct || department
        ? [
            {
              id: person.id,
              name: person.name,
              department: directory.personDepartment(person.id),
              source: direct
                ? department
                  ? "点名、部门邀请"
                  : "点名邀请"
                : "部门邀请",
            },
          ]
        : []
    })
  }, [audience, directory, sources])

  if (audience.all) return change ? null : <span>所有用户</span>

  function close() {
    setModal(undefined)
  }

  const editButton = change && (
    <Button
      type="button"
      variant="outline"
      disabled={disabled || !sources}
      onClick={() => setModal("picker")}
    >
      {selected ? "修改参与范围" : "选择参与对象"}
    </Button>
  )

  return (
    <div className="grid min-w-0 gap-3 text-sm">
      {error && <ReadError error={error} retry={reload} />}
      {!sources && !error && (
        <p role="status" className="text-muted-foreground">
          正在加载人员和部门…
        </p>
      )}
      {selected ? (
        <>
          <dl
            className={cn(
              "grid min-w-0 gap-2.5",
              change && "sm:grid-cols-[auto_minmax(0,1fr)] sm:gap-x-4"
            )}
          >
            {audience.users.length > 0 && (
              <>
                <dt className="font-medium">
                  点名邀请 {audience.users.length} 人
                </dt>
                {sources && (
                  <dd className="min-w-0 wrap-anywhere text-muted-foreground">
                    {audience.users
                      .slice(0, 3)
                      .map(directory.personName)
                      .join("、")}
                    {audience.users.length > 3 &&
                      ` 等 ${audience.users.length} 人`}
                  </dd>
                )}
              </>
            )}
            {audience.departments.length > 0 && (
              <>
                <dt className="font-medium">
                  按部门邀请 {audience.departments.length} 个
                </dt>
                {sources && (
                  <dd className="min-w-0 wrap-anywhere text-muted-foreground">
                    {audience.departments
                      .slice(0, 3)
                      .map(directory.departmentName)
                      .join("、")}
                    {audience.departments.length > 3 &&
                      ` 等 ${audience.departments.length} 个部门`}
                  </dd>
                )}
              </>
            )}
          </dl>
          {change && <Separator />}
          <div className="flex flex-wrap items-center justify-between gap-2">
            {sources && (
              <div className="flex flex-wrap items-center gap-2">
                <strong className="font-semibold">
                  当前可参与 {roster.length} 人
                </strong>
                <Button
                  type="button"
                  variant="link"
                  className="h-auto p-0"
                  disabled={disabled}
                  onClick={() => setModal("roster")}
                >
                  查看名单
                </Button>
              </div>
            )}
            {editButton}
          </div>
        </>
      ) : (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <span className="text-muted-foreground">尚未选择人员或部门</span>
          {editButton}
        </div>
      )}
      {modal === "picker" && sources && change && (
        <AudiencePicker
          audience={audience}
          sources={sources}
          close={close}
          confirm={(value) => {
            change(value)
            close()
          }}
        />
      )}
      {modal === "roster" && <AudienceRoster people={roster} close={close} />}
    </div>
  )
}

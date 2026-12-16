import type { TreeSelectOption } from "@/components/tree-select"
import type { Department } from "./api"

export type DepartmentNode = Department & { children: DepartmentNode[] }

export function departmentTree(departments: Department[]): DepartmentNode[] {
  const byParent = new Map<number, Department[]>()
  for (const department of departments) {
    const siblings = byParent.get(department.parentId) ?? []
    siblings.push(department)
    byParent.set(department.parentId, siblings)
  }
  function branch(parent: number): DepartmentNode[] {
    return (byParent.get(parent) ?? []).map((department) => {
      const children = branch(department.id)
      return {
        ...department,
        children,
        members: children.reduce(
          (total, child) => total + child.members,
          department.members
        ),
      }
    })
  }
  return branch(0)
}

export function filterTree(
  nodes: DepartmentNode[],
  query: string
): DepartmentNode[] {
  return nodes.flatMap((node) => {
    const children = filterTree(node.children, query)
    return children.length || node.name.toLocaleLowerCase().includes(query)
      ? [{ ...node, children }]
      : []
  })
}

export function ancestors(departments: Map<number, Department>, id: number) {
  const result: number[] = []
  for (
    let item = departments.get(id);
    item;
    item = departments.get(item.parentId)
  ) {
    result.unshift(item.id)
  }
  return result
}

export function departmentOptions(
  departments: DepartmentNode[]
): TreeSelectOption[] {
  return departments.map((department) => ({
    value: String(department.id),
    label: department.name,
    children: departmentOptions(department.children),
  }))
}

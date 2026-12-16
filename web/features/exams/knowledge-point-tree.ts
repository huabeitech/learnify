import type { KnowledgePoint } from "./api"

export type KnowledgePointNode = KnowledgePoint & {
  value: number
  title: string
  children?: KnowledgePointNode[]
}

export function knowledgePointTree(
  points: KnowledgePoint[],
  excludedId?: number
): KnowledgePointNode[] {
  const children = new Map<number | null, KnowledgePoint[]>()
  for (const point of points) {
    const siblings = children.get(point.parentId) ?? []
    siblings.push(point)
    children.set(point.parentId, siblings)
  }
  function branch(parent: number | null): KnowledgePointNode[] {
    return (children.get(parent) ?? [])
      .filter((point) => point.id !== excludedId)
      .map((point) => {
        const nested = branch(point.id)
        return {
          ...point,
          title: point.name,
          value: point.id,
          children: nested.length ? nested : undefined,
        }
      })
  }
  return branch(null)
}

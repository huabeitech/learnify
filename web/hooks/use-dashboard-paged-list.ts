"use client"

import { useCallback, useEffect, useState } from "react"
import { errorMessage, request } from "@/api/client"

export type PageResult<T> = { items: T[]; total: number }

export function useResource<T>(path: string, load: typeof request = request) {
  const [revision, setRevision] = useState(0)
  const reload = useCallback(() => setRevision((value) => value + 1), [])
  const [result, setResult] = useState<{
    path: string
    revision: number
    data?: T
    error?: string
  }>()
  useEffect(() => {
    if (!path) return
    const controller = new AbortController()
    load<T>(path, { signal: controller.signal, cache: "no-store" })
      .then((data) => {
        if (!controller.signal.aborted) setResult({ path, revision, data })
      })
      .catch((error: unknown) => {
        if (!controller.signal.aborted)
          setResult({
            path,
            revision,
            error: errorMessage(error, "加载失败，请重试"),
          })
      })
    return () => controller.abort()
  }, [path, revision, load])

  const current = result?.path === path ? result : undefined
  return {
    data: current?.data,
    error: current?.revision === revision ? current.error : undefined,
    loading: current?.revision !== revision,
    reload,
  }
}

export function useDashboardPagedList<
  T,
  Result extends PageResult<T> = PageResult<T>,
>(path: string, initialPageSize = 10, load: typeof request = request) {
  const [paging, setPaging] = useState({ path, page: 1, size: initialPageSize })
  const { size } = paging
  const page = paging.path === path ? paging.page : 1
  if (paging.path !== path) setPaging({ path, page, size })
  const resource = useResource<Result>(
    `${path}${path.includes("?") ? "&" : "?"}page=${page}&pageSize=${size}`,
    load
  )
  const total = resource.data?.total ?? 0
  const last = Math.max(1, Math.ceil(total / size))
  const setPage = (page: number) => setPaging({ path, page, size })
  useEffect(() => {
    if (!resource.loading && resource.data && page > last) {
      queueMicrotask(() =>
        setPaging((current) =>
          current.path === path && current.page === page
            ? { path, page: last, size }
            : current
        )
      )
    }
  }, [last, page, path, resource.data, resource.loading, size])
  return {
    ...resource,
    rows: resource.data?.items ?? [],
    total,
    page,
    size,
    last,
    setPage,
    setSize: (size: number) => setPaging({ path, page: 1, size }),
  }
}

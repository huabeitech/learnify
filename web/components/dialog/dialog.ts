"use client"

import type { ConfirmOptions, DialogOptions } from "./types"

export function checkContent(content: DialogOptions["content"]) {
  if (!content || (typeof content === "string" && !content.trim()))
    throw new Error("消息对话框必须提供正文")
}

type Request = {
  id: number
  alert: boolean
  options: ConfirmOptions
  resolve: (confirmed: boolean) => void
}

const queue: Request[] = []
let nextId = 0
const listeners = new Set<() => void>()

function notify() {
  listeners.forEach((listener) => listener())
}

function enqueue(options: ConfirmOptions, alert: boolean) {
  checkContent(options.content)
  return new Promise<boolean>((resolve) => {
    queue.push({ id: nextId++, options, alert, resolve })
    notify()
  })
}

export const dialog = {
  async alert(options: string | DialogOptions) {
    await enqueue(
      typeof options === "string" ? { content: options } : options,
      true
    )
  },
  confirm(options: ConfirmOptions) {
    return enqueue(options, false)
  },
}

export const dialogStore = {
  subscribe(listener: () => void) {
    listeners.add(listener)
    return () => {
      listeners.delete(listener)
    }
  },
  current: () => queue[0],
  finish(request: Request, confirmed: boolean) {
    // A request can finish after its page has already been left.
    if (queue[0] !== request) return
    queue.shift()
    request.resolve(confirmed)
    notify()
  },
  cancelAll() {
    for (const request of queue.splice(0)) request.resolve(false)
    notify()
  },
}

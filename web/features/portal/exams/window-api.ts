import { request } from "@/api/client"

export function windowHeaders(key: string) {
  return { "Content-Type": "application/json", "X-Exam-Window": key }
}

export type Absence = {
  eventId: string
  position: number
  durationMillis: number
}
type WindowRequest =
  | { action: "open" | "check" }
  | { action: "takeover"; version: number }
  | ({ action: "return" | "hide" } & Absence)

export function syncWindow(path: string, key: string, body: WindowRequest) {
  return request<{
    state: "active" | "revoked" | "occupied" | "submitted"
    count: number
    version: number
  }>(path + "/window", {
    method: "POST",
    headers: windowHeaders(key),
    body: JSON.stringify(body),
    keepalive: body.action === "hide" || body.action === "return",
  })
}

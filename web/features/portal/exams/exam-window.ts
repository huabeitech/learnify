export const examWindowBlocked = "无法打开考试窗口，请允许弹出窗口后重试"

export function openExamWindow(path?: string) {
  // Keep the window handle for starting an exam and isolate the opener.
  const popup = window.open("about:blank", "_blank", "popup")
  if (!popup) return null

  popup.opener = null
  if (path) popup.location.replace(path)
  return popup
}

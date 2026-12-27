export function learnerDate(date: Date) {
  return date.toLocaleDateString("zh-CN", {
    year:
      date.getFullYear() === new Date().getFullYear() ? undefined : "numeric",
    month: "long",
    day: "numeric",
  })
}

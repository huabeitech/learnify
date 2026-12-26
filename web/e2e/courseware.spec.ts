import { expect, test } from "@playwright/test"

test("课件历史对话中的 Markdown 提纲显示为表格", async ({ page }) => {
  const record = {
    id: 1,
    title: "入职培训",
    updatedAt: new Date().toISOString(),
    status: "completed",
    revision: 0,
    turns: [
      {
        id: 1,
        prompt: "请先给出培训提纲",
        reply: [
          "## 新员工入职培训",
          ...Array.from({ length: 50 }, (_, i) => `- 培训目标 ${i + 1}`),
          "",
          "| 模块 | 核心内容 | 互动设计 |",
          "|---|---|---|",
          "| 入职第一天 | 了解账号开通、权限申请和常用知识库入口 | **找对人**：选择合适的求助渠道 |",
          "| 认识公司与产品 | 介绍公司使命、核心产品与目标用户 | 从打开 App 到完成任务，标出关键步骤 |",
        ].join("\n"),
      },
    ],
  }
  await page.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  const mock = (path: string, data: unknown) =>
    page.route("**/org/" + path, (route) =>
      route.fulfill({ json: { code: 0, data } })
    )
  await mock("auth/me", {
    id: "1",
    username: "test",
    displayName: "测试用户",
    permissions: ["course:manage"],
  })
  await mock("training/scorm-options", { enabled: true })
  await mock("training/courseware?*", [record])
  await mock("training/courseware/1", record)
  await mock("training/courseware/1?activity=*", { task: 0, events: [] })
  await mock("training/course-categories**", { categories: [] })
  await page.goto("/dashboard/courses/studio")
  await page.getByRole("button", { name: "历史对话" }).click()
  await page.getByText(record.title, { exact: true }).click()
  await expect(
    page.getByRole("heading", { name: "新员工入职培训" })
  ).toBeVisible()
  await expect(page.getByText("认识公司与产品")).toBeInViewport({ ratio: 1 })
  const table = page.getByRole("table")
  await expect(table.getByRole("columnheader")).toHaveText([
    "模块",
    "核心内容",
    "互动设计",
  ])
  await expect(table.getByRole("row")).toHaveCount(3)
  await expect(table.locator("td strong")).toHaveText("找对人")
})

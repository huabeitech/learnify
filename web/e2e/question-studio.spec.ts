import { expect, test } from "@playwright/test"

test("题库和侧栏共用 AI 出题页面，出题记录支持 Markdown 表格", async ({
  page,
}) => {
  const record = {
    id: 1,
    title: "新员工培训测试",
    status: "review",
    revision: 1,
    updatedAt: new Date().toISOString(),
    turns: [
      {
        prompt: "给出试题分布",
        reply:
          "培训知识点与考查要求\n\n".repeat(50) +
          "## 试题分布\n\n| 模块 | 题型 | 分数 |\n|---|---|---|\n| 公司产品 | **问答** | 10 |",
        revision: 1,
      },
    ],
    items: [
      { key: "q1", kind: "essay", stem: "请介绍公司的主要产品。", points: 10 },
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
    permissions: ["training:content"],
  })
  await mock("training/knowledge-points", [])
  await mock("training/questions?*", { items: [], total: 0 })
  await mock("training/question-generations?*", { items: [record], total: 1 })
  await mock("training/question-generations/1", record)
  await page.goto("/dashboard/exams/questions")
  const studio = "/dashboard/exams/studio"
  const toolbar = page
    .getByRole("region", { name: "试题列表" })
    .getByRole("button", { name: "AI 出题" })
  await expect(toolbar).toHaveAttribute("href", studio)
  await toolbar.click()
  await expect(page).toHaveURL(studio)
  await expect(page.getByRole("dialog")).toHaveCount(0)
  await page.getByRole("button", { name: "出题记录" }).click()
  await page.getByRole("button", { name: /新员工培训测试/ }).click()
  const latest = page.getByRole("button", { name: "版本 1 · 当前版本" })
  await expect(latest).toBeInViewport({ ratio: 1 })
  const table = page.getByRole("table")
  await expect(table.getByRole("columnheader")).toHaveText([
    "模块",
    "题型",
    "分数",
  ])
  await expect(table.locator("td strong")).toHaveText("问答")
  await expect(page.getByRole("button", { name: "加入题库" })).toBeEnabled()
  await page.getByRole("button", { name: "版本记录" }).click()
  const versions = page.getByRole("dialog")
  await expect(versions).toContainText("试题分布")
  await expect(versions).not.toContainText(/##|\||\*\*/)
  await page.keyboard.press("Escape")

  await page.setViewportSize({ width: 375, height: 650 })
  await expect(latest).toBeInViewport({ ratio: 1 })
  await expect(page.getByRole("button", { name: "发送" })).toBeInViewport({
    ratio: 1,
  })
  await page.getByRole("button", { name: "试卷", exact: true }).click()
  await expect(page.getByText(record.items[0].stem)).toBeVisible()
  await page.setViewportSize({ width: 1280, height: 800 })

  const menu = page.getByRole("navigation", { name: "管理菜单" })
  await menu.getByRole("link", { name: "题库管理" }).click()
  await expect(toolbar).toBeVisible()
  await menu.getByRole("link", { name: "AI 出题" }).click()
  await expect(page).toHaveURL(studio)
  await expect(page.getByRole("textbox", { name: "出题要求" })).toBeVisible()
})

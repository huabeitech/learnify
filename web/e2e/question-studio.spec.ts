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
  await mock("training/question-generations/1?activity=*", {
    task: 0,
    events: [],
  })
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

test("AI 试卷使用题库编辑器，保存失败保留输入并可重试", async ({ page }) => {
  const doc = (text: string) => ({
    schemaVersion: 1,
    doc: {
      type: "doc",
      content: [{ type: "paragraph", content: [{ type: "text", text }] }],
    },
  })
  const record = {
    id: 2,
    title: "算术测验",
    revision: 3,
    status: "review",
    updatedAt: new Date().toISOString(),
    turns: [],
    items: [
      {
        key: "q",
        kind: "single_choice",
        stem: "请选择偶数",
        points: 5,
        topic: "算术",
        options: ["二", "三"],
        correct: [1],
      },
    ],
    editable: [
      {
        kind: "single_choice",
        stem: doc("请选择偶数"),
        options: [
          { id: 1, content: doc("二") },
          { id: 2, content: doc("三") },
        ],
        answerKey: { optionIds: [1] },
        knowledgePointIds: null,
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
    permissions: ["training:content"],
  })
  await mock("training/knowledge-points", [
    { id: 7, name: "算术", parentId: null },
  ])
  await mock("training/question-generations?*", { items: [record], total: 1 })
  await mock("training/question-generations/2", record)
  await mock("training/question-generations/2?activity=*", {
    task: 0,
    events: [],
  })
  let attempts = 0
  await page.route(
    "**/org/training/question-generations/2/edit",
    async (route) => {
      const payload = route.request().postDataJSON()
      expect(payload).toMatchObject({
        revision: 3,
        key: "q",
        points: 8,
        question: {
          kind: "multiple_choice",
          allowShuffle: true,
          knowledgePointIds: [7],
          answerKey: { optionIds: [1, 3] },
          options: [{ id: 1 }, { id: 2 }, { id: 3, content: doc("四") }],
        },
      })
      await route.fulfill({
        json:
          ++attempts === 1
            ? { code: 400, message: "请重试保存" }
            : { code: 0, data: null },
      })
    }
  )
  await page.goto("/dashboard/exams/studio")
  await page.getByRole("button", { name: "出题记录" }).click()
  await page.getByRole("button", { name: /算术测验/ }).click()
  const edit = page.getByRole("button", { name: "编辑", exact: true })
  await page.locator("article").last().hover()
  await edit.click()
  const dialog = page.getByRole("dialog", { name: "编辑试题" })
  const save = dialog.getByRole("button", { name: "保存并采用" })
  await expect(dialog.getByLabel("分值")).toHaveValue("5")
  await page.keyboard.press("Tab")
  await expect(dialog.locator(":focus")).toHaveCount(1)
  await page.keyboard.press("Escape")
  await expect(dialog).toHaveCount(0)
  await page.locator("article").last().hover()
  await edit.click()
  await dialog.getByText("多选", { exact: true }).click()
  await dialog.getByLabel("分值").fill("8")
  await save.click()
  await expect(dialog.getByText("请至少选择两个正确答案")).toBeVisible()
  await dialog.getByRole("button", { name: "添加选项" }).click()
  await dialog.getByRole("textbox", { name: "选项 C", exact: true }).fill("四")
  await dialog.getByLabel("将选项 C 标为正确答案").click()
  await dialog.getByText("允许考试时打乱选项").click()
  await save.click()
  await expect(dialog.getByText("请重试保存")).toBeVisible()
  await expect(dialog.getByLabel("分值")).toHaveValue("8")
  await page.emulateMedia({ colorScheme: "dark" })
  await page.setViewportSize({ width: 375, height: 760 })
  await expect(save).toBeInViewport()
  expect(await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(
    true
  )
  await save.click()
  await expect(dialog).toHaveCount(0)
  expect(attempts).toBe(2)
})

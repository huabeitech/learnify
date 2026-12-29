import { test, expect, type Browser, type Page } from "@playwright/test"

const server = process.env.LEARNIFY_TEST_API
test.skip(!server, "Requires the isolated Go training fixture")

async function popup(page: Page, label: string) {
  const opened = page.context().waitForEvent("page")
  await page.getByText(label, { exact: true }).first().click()
  return opened
}

async function submit(page: Page, answer: string) {
  await page.getByRole("button", { name: answer }).click()
  await page.getByRole("button", { name: "交卷", exact: true }).first().click()
  await page.getByRole("button", { name: "确认交卷" }).click()
  await expect(page.getByRole("heading", { name: "已交卷" })).toBeVisible()
}

async function login(browser: Browser, account: string, destination: string) {
  const context = await browser.newContext()
  await context.route("**/api/v1/**", async (route) => {
    const u = new URL(route.request().url())
    const response = await route.fetch({
      url: server + u.pathname + u.search,
    })
    await route.fulfill({ response })
  })
  const page = await context.newPage()
  await page.goto(destination)
  await page.locator("#account").fill(account)
  await page.locator("#password").fill("password123")
  await page.getByRole("button", { name: "登录", exact: true }).click()
  await page.waitForURL((url) => url.pathname === destination)
  return page
}

test("学员完成练习、独立考试、必修课程和补考，管理端核对记录", async ({
  browser,
}) => {
  const learner = await login(browser, "exam-peer", "/learn/practice")
  const practice = await popup(learner, "开始练习")
  await practice.getByRole("button", { name: "甲" }).click()
  await practice.getByText("提交答案", { exact: true }).click()
  await expect(practice.getByText(/回答正确/).first()).toBeVisible()
  await expect(
    practice.getByText("本轮首次答对 1 / 1 道可判分题")
  ).toBeVisible()
  await practice.close()
  await learner.bringToFront()
  await expect(learner.getByText("查看结果")).toBeVisible()
  await learner.goto("/learn/exams")
  const detail = await popup(learner, "查看考试")
  await detail.getByText("开始考试", { exact: true }).click()
  const attempt = await popup(detail, "确认开考")
  await attempt.getByRole("button", { name: "甲", exact: true }).click()
  await expect(
    attempt
      .getByRole("complementary", { name: "答题卡" })
      .getByText("已答 1 / 1 题")
  ).toBeVisible()
  await detail.reload()
  const takeover = await popup(detail, "继续考试")
  await expect(takeover.getByText("本次考试正在其他窗口作答")).toBeVisible()
  await takeover.getByRole("button", { name: "在此继续" }).click()
  await expect(
    takeover
      .getByRole("complementary", { name: "答题卡" })
      .getByText("已答 1 / 1 题")
  ).toBeVisible()
  await expect(attempt.getByText("已在其他窗口继续考试")).toBeVisible({
    timeout: 20000,
  })
  await takeover
    .getByRole("button", { name: "交卷", exact: true })
    .first()
    .click()
  await takeover.getByRole("button", { name: "确认交卷" }).dblclick()
  await expect(takeover.getByRole("heading", { name: "已交卷" })).toBeVisible()
  await takeover.close()
  await attempt.close()
  await detail.close()
  await learner.goto("/learn/courses?tab=mine")
  await learner.getByRole("link", { name: "查看课程 · 入职培训" }).click()
  const reader = await popup(learner, "开始学习")
  // Lose the response after the server commits the completion.
  await reader.route(
    "**/chapters/*/study",
    async (route) => {
      const url = new URL(route.request().url())
      const response = await route.fetch({ url: server + url.pathname })
      expect(response.ok()).toBe(true)
      await route.abort()
    },
    { times: 1 }
  )
  await reader.getByText("完成本章", { exact: true }).click()
  await reader.getByRole("button", { name: /重试/ }).click()
  await reader.getByText("开始考核", { exact: true }).first().click()
  const first = await popup(reader, "确认开始")
  await submit(first, "乙")
  await expect(first.getByText(/未通过/).first()).toBeVisible()
  await first.close()
  await reader.bringToFront()
  await reader.getByText("重新考核", { exact: true }).first().click()
  const second = await popup(reader, "确认开始")
  await submit(second, "甲")
  await expect(second.getByText(/已通过/).first()).toBeVisible()
  await second.close()
  await reader.bringToFront()
  await expect(reader.getByText("课程已完成", { exact: true })).toBeVisible()
  await learner.goto("/learn/user/practice-records")
  await expect(learner.getByText("入职练习", { exact: true })).toBeVisible()
  await expect(
    learner.getByText("首次答对 1 题", { exact: true })
  ).toBeVisible()
  await learner.goto("/learn/user/exam-records?source=course")
  await expect(
    learner.getByText("已通过", { exact: true }).first()
  ).toBeVisible()
  await learner.goto("/dashboard/courses/records")
  await expect(learner).toHaveURL(/\/learn$/)
  const manager = await login(
    browser,
    "exam-grader",
    "/dashboard/courses/records"
  )
  await expect(
    manager.getByText("exam-peer", { exact: true }).first()
  ).toBeVisible()
  await expect(
    manager.getByRole("button", { name: "exam-peer · 入职培训 · 查看学习明细" })
  ).toContainText("考核最高 100 分")
  await manager.goto("/dashboard/exams/records")
  const records = manager.getByRole("row").filter({ hasText: "exam-peer" })
  await expect(records).toHaveCount(3)
  await expect(records.filter({ hasText: "第 2 次" })).toContainText("100")
  await manager.context().close()
  await learner.context().close()
})

test("管理端发布试卷后退出详情，保存考试草稿并核对版本和分值", async ({
  browser,
}) => {
  const page = await login(browser, "exam-grader", "/dashboard/exams/papers")
  const click = (name: string) =>
    page.getByRole("button", { name, exact: true }).click()
  await click("新建试卷")
  await page.getByPlaceholder("输入试卷名称").fill("管理端回归试卷")
  await page
    .locator("article")
    .filter({ hasText: "发布时题干" })
    .getByRole("button", { name: /加入试卷/ })
    .click()
  await page.getByRole("spinbutton").fill("100")
  await click("发布试卷")
  await click("确认发布")
  const dialog = page.locator('[data-slot="dialog-content"]')
  await expect(dialog).toHaveAccessibleName("试卷详情")
  await expect(dialog.getByText("已发布", { exact: true })).toHaveCount(1)
  await click("完成")
  await expect(dialog).toHaveCount(0)
  await page.getByRole("link", { name: "考试管理", exact: true }).click()
  await click("新建考试")
  await dialog.locator('[name="title"]').fill("草稿回归")
  const year = new Date().getFullYear() + 1
  await dialog.locator('[name="startAt"]').fill(`${year}-01-01T08:00`)
  await dialog.locator('[name="endAt"]').fill(`${year}-01-01T12:00`)
  await dialog.locator('[name="duration"]').fill("30")
  await click("下一步")
  await dialog.getByText("选择参与对象").click()
  await page.getByText("exam-peer", { exact: true }).click()
  await click("确认选择")
  await click("下一步")
  await dialog.getByText("指定试卷", { exact: true }).click()
  await dialog.locator('[name="passScore"]').fill("60")
  await click("选择试卷")
  await page.getByText("管理端回归试卷", { exact: true }).last().click()
  await click("确认选择")
  await click("保存草稿")
  await page
    .getByRole("row")
    .filter({ hasText: "草稿回归" })
    .getByText("查看", { exact: true })
    .click()
  await expect(dialog).toContainText("管理端回归试卷 · 第 1 版")
  await expect(dialog).toContainText("满分 100 分 · 及格 60 分")
  await page.context().close()
})

test("知识点并发编辑保留先保存的内容和被拒绝的输入", async ({ browser }) => {
  const open = () =>
    login(browser, "exam-grader", "/dashboard/exams/knowledge-points")
  const first = await open()
  const second = await open()
  try {
    await first.getByRole("button", { name: "新建知识点" }).click()
    await first.getByLabel("名称", { exact: true }).fill("并发编辑知识点")
    await first.getByRole("button", { name: "保存", exact: true }).click()
    const edit = async (page: Page, title: string) => {
      await page
        .getByRole("row")
        .filter({ hasText: title })
        .getByRole("button", { name: "编辑", exact: true })
        .click()
    }
    await edit(first, "并发编辑知识点")
    await second.reload()
    await edit(second, "并发编辑知识点")
    await first.getByLabel("名称", { exact: true }).fill("已保存的知识点")
    await first.getByRole("button", { name: "保存", exact: true }).click()
    await expect(
      first.getByText("已保存的知识点", { exact: true })
    ).toBeVisible()
    await second.getByLabel("描述").fill("旧页面的修改")
    await second.getByRole("button", { name: "保存", exact: true }).click()
    await expect(second.getByText("知识点已更新，请重新打开编辑")).toBeVisible()
    await expect(second.getByLabel("描述")).toHaveValue("旧页面的修改")
    await second.getByRole("button", { name: "取消", exact: true }).click()
    await edit(second, "已保存的知识点")
    await expect(second.getByLabel("名称", { exact: true })).toHaveValue(
      "已保存的知识点"
    )
  } finally {
    await first.context().close()
    await second.context().close()
  }
})

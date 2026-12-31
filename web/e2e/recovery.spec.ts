import { test, expect, type Route } from "@playwright/test"

function ok(route: Route, data: unknown) {
  return route.fulfill({ json: { code: 0, data } })
}

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  await page.route("**/auth/me", (route) =>
    ok(route, {
      id: "1",
      username: "test",
      displayName: "测试用户",
      permissions: [],
    })
  )
  await page.route("**/org/learning-overview", (route) =>
    ok(route, {
      completedCourses: 0,
      studySeconds: 0,
      answered: 0,
      validCertificates: 0,
      days: [],
    })
  )
})

test("问答题保存失败可以切题，返回重试前不能交卷", async ({ page }) => {
  const id = "11111111-1111-4111-8111-111111111111"
  await page.route("**/org/exams/" + id, (route) =>
    ok(route, {
      id,
      title: "模拟考试",
      attempts: [],
      active: {
        id,
        attemptNo: 1,
        serverNow: new Date().toISOString(),
        deadlineAt: new Date(Date.now() + 600000).toISOString(),
        items: [1, 2].map((id) => ({
          id,
          kind: "essay",
          stem: "问题" + id,
          options: [],
          revision: 0,
          answer: null,
          points: 5,
        })),
      },
    })
  )
  await page.route("**/current-question", (route) => ok(route, null))
  let saves = 0
  await page.route("**/answers/1", (route) =>
    ++saves === 1
      ? route.abort()
      : ok(route, {
          revision: 1,
          answer: route.request().postDataJSON().answer,
        })
  )
  await page.goto("/learn/exams/" + id + "/attempt")
  await page.locator("textarea").fill("我的答案")
  await expect(page.getByText("重试保存")).toBeVisible()
  await page.getByText("下一题", { exact: true }).click()
  const submit = page.getByRole("button", { name: "交卷", exact: true }).first()
  await expect(submit).toBeDisabled()
  await page
    .getByRole("button", { name: /第 1 题未保存/ })
    .first()
    .click()
  await expect(page.locator("textarea")).toHaveValue("我的答案")
  await page.getByText("重试保存").click()
  await expect(submit).toBeEnabled()
  expect(saves).toBe(2)
})

for (const recovery of ["手动重试", "恢复联网"])
  test(`学习时长断网后${recovery}保留未确认的 30 秒`, async ({ page }) => {
    await page.clock.install()
    const path = "**/org/courses/learning/1"
    await page.route(path, (route) =>
      ok(route, {
        title: "培训课程",
        completionMode: "duration",
        defaultRequiredSeconds: 60,
        lessons: [
          {
            id: 11,
            kind: "text",
            title: "第一章",
            content: "<p>学习内容</p>",
            studySeconds: 0,
          },
        ],
      })
    )
    let opens = 0
    await page.route(path + "/chapters/11/open", (route) => {
      opens++
      return ok(route, null)
    })
    const pulses: unknown[] = []
    await page.route(path + "/chapters/11/study", (route) => {
      pulses.push(route.request().postDataJSON())
      return pulses.length === 1
        ? route.abort()
        : ok(route, { studySeconds: 30 })
    })
    await page.goto("/learn/courses/learning/1?read=1")
    await expect.poll(() => opens).toBe(1)
    await page.clock.fastForward(31000)
    const retry = page.getByRole("button", { name: /重试/ })
    await expect(retry).toBeVisible()
    if (recovery === "手动重试") await retry.click()
    else await page.evaluate(() => window.dispatchEvent(new Event("online")))
    await expect(retry).toBeHidden()
    const pulse = { baseSeconds: 0, seconds: 30, complete: false }
    expect(pulses).toEqual([pulse, pulse])
    expect(opens).toBe(1)
    await expect(page.getByText(/^00:3\d$/)).toBeVisible()
  })

for (const tabs of [false, true])
  test("组织详情返回保留查询和分页，多页签 " + tabs, async ({ page }) => {
    await page.addInitScript(
      (value) =>
        localStorage.setItem("learnify.workspace.tabs-enabled", String(value)),
      tabs
    )
    const org = {
      id: 1,
      name: "青禾",
      code: "abc",
      enabled: true,
      users: 1,
      courses: 1,
      exams: 1,
    }
    await page.route("**/admin/api/organizations?*", (route) =>
      ok(route, {
        items: [
          new URL(route.request().url()).searchParams.get("page") === "2"
            ? org
            : { ...org, id: 2, name: "青禾分校" },
        ],
        total: 11,
      })
    )
    await page.route("**/admin/api/organizations/1?*", (route) =>
      ok(route, org)
    )
    await page.route("**/admin/api/users?*", (route) =>
      ok(route, { items: [], total: 0 })
    )
    await page.goto("/admin/organizations")
    const search = page.locator("input[name=keyword]").first()
    await search.fill("青禾")
    await search.press("Enter")
    await page
      .getByRole("button", { name: /下一页/ })
      .first()
      .click()
    await page
      .getByRole("button", { name: "详情 · 青禾", exact: true })
      .press("Enter")
    await expect(page.getByRole("heading", { name: "青禾" })).toBeVisible()
    const dialog = page.getByRole("dialog", { name: "组织详情" })
    await expect(dialog.getByRole("button", { name: "退出全屏" })).toBeVisible()
    await expect(page).toHaveURL(/\/admin\/organizations$/)
    await page.keyboard.press("Escape")
    await expect(dialog).toHaveCount(0)
    await expect(
      page.getByRole("button", { name: "详情 · 青禾", exact: true })
    ).toBeFocused()
    await expect(search).toHaveValue("青禾")
  })

test("练习返回刷新保留已展开的第二页，加载失败可重试", async ({ page }) => {
  let fail = true,
    completed = false
  await page.route("**/org/practices?*", (route) => {
    const params = new URL(route.request().url()).searchParams
    if (params.get("group") === "other")
      return ok(route, { items: [], total: 0 })
    const second = params.get("page") === "2"
    if (second && fail) {
      fail = false
      return route.abort()
    }
    const items = Array.from({ length: second ? 1 : 10 }, (_, i) => ({
      id: second ? 11 : i + 1,
      title: "练习 " + (second ? 11 : i + 1),
      canAnswer: true,
      count: 2,
      started: second && completed,
      completed: second && completed,
      answered: second && completed ? 2 : 0,
    }))
    return ok(route, { items, total: 11 })
  })
  await page.goto("/learn/practice")
  await page.getByText("加载更多", { exact: true }).click()
  await page.getByText("重试", { exact: true }).click()
  await expect(page.getByText("练习 11", { exact: true })).toBeVisible()
  completed = true
  await page.evaluate(() => window.dispatchEvent(new Event("focus")))
  await expect(page.getByText("查看结果")).toBeVisible()
  await expect(page.getByText("练习 11", { exact: true })).toHaveCount(1)
})

test("考试列表加载失败后重试，空状态与错误状态分开", async ({ page }) => {
  let fail = true
  await page.route("**/org/exams?*", (route) => {
    if (fail && route.request().url().includes("group=active"))
      return route.abort()
    return ok(route, { items: [], total: 0 })
  })
  await page.goto("/learn/exams")
  const retry = page.getByRole("button", { name: "重试" })
  await expect(retry).toBeVisible()
  await expect(page.getByText("暂无可参加的考试")).toHaveCount(0)
  fail = false
  await retry.click()
  await expect(page.getByText("暂无可参加的考试")).toBeVisible()
})

test("校对未关联知识点的导入试题时可以编辑并应用评分要点", async ({ page }) => {
  await page.route("**/training/scorm-options", (route) =>
    ok(route, { enabled: false, maxUploadMB: 0 })
  )
  await page.route("**/auth/me", (route) =>
    ok(route, {
      id: "1",
      username: "reviewer",
      displayName: "校对人",
      isOrgAdmin: true,
      permissions: [],
    })
  )
  const now = new Date().toISOString()
  const row = {
    id: 1,
    title: "待校对样卷",
    status: "review",
    revision: 1,
    itemCount: 1,
    pendingCount: 0,
    totalPoints: 10,
    matchedCount: 0,
    materials: [{ key: "source", name: "验收稿", pasted: true }],
    progress: { activity: "", pagesRead: 1 },
    expired: false,
    paperId: 0,
    createdAt: now,
    expiresAt: new Date(Date.now() + 3600000).toISOString(),
  }
  const detail = {
    ...row,
    blocks: [],
    draft: {
      title: row.title,
      items: [
        {
          key: "q1",
          label: "1",
          points: 10,
          excluded: false,
          sources: [],
          answerSources: [],
          question: {
            id: "",
            kind: "essay",
            options: [],
            knowledgePointIds: null,
            stem: {
              schemaVersion: 1,
              doc: {
                type: "doc",
                content: [
                  {
                    type: "paragraph",
                    content: [{ type: "text", text: "请说明原因" }],
                  },
                ],
              },
            },
          },
        },
      ],
    },
  }
  await page.route("**/training/paper-imports?**", (route) =>
    ok(route, { items: [row], total: 1 })
  )
  await page.route("**/training/paper-imports/1", (route) => ok(route, detail))
  await page.route("**/training/knowledge-points", (route) => ok(route, []))
  await page.route("**/training/paper-imports/1/draft", (route) =>
    ok(route, {
      ...detail,
      draft: route.request().postDataJSON().draft,
      revision: 2,
    })
  )
  await page.goto("/dashboard/exams/paper-imports")
  await page.getByRole("tab", { name: "导入记录" }).click()
  await page.getByRole("button", { name: "开始校对" }).click()
  await page.getByRole("button", { name: "编辑试题" }).click()
  await page.locator('[contenteditable="true"]').nth(2).fill("理由明确得满分")
  await page.getByRole("button", { name: "应用到校对稿" }).click()
  await expect(page.getByText("理由明确得满分", { exact: true })).toBeVisible()
})

test("首次选择方形头像后直接保存，预览和上传均保留原图", async ({ page }) => {
  await page.route("**/org/auth/avatar", (route) =>
    ok(route, "/api/v1/org/auth/avatar/1234")
  )
  await page.goto("/learn/user/profile")
  const png = await page.evaluate(() => {
    const canvas = document.createElement("canvas")
    canvas.width = canvas.height = 256
    const ctx = canvas.getContext("2d")!
    ctx.fillStyle = "red"
    ctx.fillRect(0, 0, 256, 256)
    ctx.fillStyle = "blue"
    ctx.fillRect(4, 4, 248, 248)
    return canvas.toDataURL()
  })
  const buffer = Buffer.from(png.split(",")[1], "base64")
  const chooser = page.waitForEvent("filechooser")
  await page.getByRole("button", { name: "更换头像" }).click()
  await (
    await chooser
  ).setFiles({ name: "avatar.png", mimeType: "image/png", buffer })
  const preview = page.locator('canvas[aria-label="头像预览"]')
  expect(
    await preview.evaluate((canvas: HTMLCanvasElement) => canvas.toDataURL())
  ).toBe(png)
  const upload = page.waitForRequest("**/org/auth/avatar")
  await page.getByRole("button", { name: "保存头像" }).click()
  expect((await upload).postDataBuffer()).toEqual(buffer)
})

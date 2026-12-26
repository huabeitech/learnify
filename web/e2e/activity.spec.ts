import { test, expect, type Page } from "@playwright/test"

async function session(page: Page) {
  await page.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  await page.route("**/org/**", (r) =>
    r.fulfill({ json: { code: 0, data: [] } })
  )
  const mock = async (path: string, data: unknown) =>
    page.route("**/org/" + path, (r) => r.fulfill({ json: { code: 0, data } }))
  await mock("auth/me", {
    id: "1",
    username: "demo",
    displayName: "培训管理员",
    isOrgAdmin: true,
    permissions: [
      "course:manage",
      "training:content",
      "exam:results",
      "exam:manage",
    ],
  })
  return mock
}
for (const questions of [true, false]) {
  test(
    questions ? "AI 出题增量草稿与重连" : "课件试学进度与恢复",
    async ({ page }) => {
      const mock = await session(page)
      const base = questions
        ? "training/question-generations"
        : "training/courseware"
      const title = "办公室消防安全"
      const prompt = questions
        ? "围绕办公室消防安全生成 3 道判断题，每题 5 分。"
        : "制作一份办公室消防安全课件，包含疏散指引和互动练习。"
      const record = {
        id: 1,
        title,
        prompt,
        status: questions ? "generating" : "running",
        updatedAt: new Date().toISOString(),
        revision: 0,
        turns: questions ? [{ prompt, reply: "", revision: null }] : [],
        items: [],
        activity: "正在分析需求",
      }
      await mock("training/scorm-options", { enabled: true })
      await mock("training/course-categories**", { categories: [] })
      await mock(
        base + "?*",
        questions ? { items: [record], total: 1 } : [record]
      )
      await mock(base + "/1", record)
      const draft = questions
        ? [
            "发现办公室冒烟，应立即通知附近人员并报警。",
            "疏散时可以乘坐普通电梯快速下楼。",
            "逃生时，应沿疏散标志指示的方向撤离。",
          ]
        : [
            "识别身边的火灾隐患",
            "发现火情时如何报警",
            "沿安全通道有序撤离",
            "互动练习 · 选择逃生路线",
          ]
      const start = Date.now() - 38000
      const steps = [
        "queued",
        "running",
        "reading",
        "planning",
        "model",
        "received",
        "start_write_file",
        "write_file",
        questions ? "questions" : "sections",
        questions ? "checking" : "start_browser_test",
      ]
      let requests = 0
      await page.route("**/org/" + base + "/1?activity=*", async (r) => {
        const url = new URL(r.request().url()),
          after = Number(url.searchParams.get("after"))
        const stream = url.searchParams.get("activity") === "stream"
        if (stream && requests++ === 0) return r.abort()
        const events = steps
          .map((code, i) => ({
            id: i + 1,
            at: new Date(start + i * 3500).toISOString(),
            attempt: 1,
            code,
            ...(i === 8 ? { draft, count: draft.length } : {}),
          }))
          .slice(after, stream ? 10 : 9)
        const batch = {
          task: 7,
          started: new Date(start).toISOString(),
          status: "running",
          cursor: events.at(-1)?.id ?? after,
          events,
        }
        if (!stream) return r.fulfill({ json: { code: 0, data: batch } })
        await r.fulfill({
          contentType: "text/event-stream",
          body: "data: " + JSON.stringify(batch) + "\n\n",
        })
      })
      await page.goto(
        questions ? "/dashboard/exams/studio" : "/dashboard/courses/studio"
      )
      await page
        .getByRole("button", { name: questions ? "出题记录" : "历史对话" })
        .click()
      await page.getByText(title, { exact: true }).first().click()
      await expect(page.getByText(draft[0], { exact: true })).toBeVisible()
      await expect(
        page.getByText(questions ? "正在校验作品" : "正在试学桌面端和手机端", {
          exact: true,
        })
      ).toBeVisible()
      await expect(page.getByText(draft[0], { exact: true })).toHaveCount(1)
      const more = page.getByRole("button", { name: /查看全部.*条动态/ })
      await more.click()
      await expect(
        page.getByText("正在读取资料", { exact: true })
      ).toBeVisible()
      await page.getByRole("button", { name: "收起早期动态" }).click()
      await page
        .locator("summary")
        .filter({ hasText: questions ? "正在校验作品" : "正在试学" })
        .click()
      await expect(more).toBeHidden()
      await page.keyboard.press("Enter")
      await expect(more).toBeVisible()
      await page.reload()
      await page
        .getByRole("button", { name: questions ? "出题记录" : "历史对话" })
        .click()
      await page.getByText(title, { exact: true }).first().click()
      await expect(page.getByText(draft[0], { exact: true })).toHaveCount(1)
      await page.setViewportSize({ width: 390, height: 844 })
      await page
        .getByRole("button", { name: questions ? "试卷" : "预览", exact: true })
        .click()
      await expect(page.getByText(draft[0], { exact: true })).toBeVisible()
      await page.getByRole("button", { name: "对话", exact: true }).click()
      await expect(
        page.getByRole("button", {
          name: questions ? "停止" : "停止生成",
          exact: true,
        })
      ).toBeVisible()
    }
  )
}

const attempt = {
  id: "a",
  attemptNo: 1,
  status: "submitted",
  submittedAt: "2026-01-02T08:00:00Z",
  submitType: "manual",
  score: null,
  passed: null,
  pendingReview: true,
  gradingState: "running",
}
const exam = {
  id: "e",
  title: "办公室消防安全测验",
  phase: "open",
  enabled: true,
  counts: { participants: 24, started: 22, submitted: 20 },
  startAt: "2026-01-02T07:00:00Z",
  endAt: "2026-01-02T09:00:00Z",
}
test("学员交卷仅展示阅卷数量", async ({ page }) => {
  const mock = await session(page)
  await mock("exams/00000000-0000-4000-8000-000000000001", {
    ...exam,
    attempts: [{ ...attempt, gradingState: "", graded: 6, gradingTotal: 10 }],
  })
  await page.goto("/learn/exams/00000000-0000-4000-8000-000000000001/attempt")
  await expect(page.getByText("已阅 6 / 10 题")).toBeVisible()
  await expect(page.getByText("待阅卷")).toBeVisible()
  await expect(page.getByText("标准答案")).toHaveCount(0)
  await mock("exams/00000000-0000-4000-8000-000000000001", {
    ...exam,
    attempts: [{ ...attempt, gradingState: "", pendingReview: false }],
  })
  await expect(page.getByText("待公布", { exact: true })).toBeVisible()
  await expect(page.getByRole("progressbar")).toHaveCount(0)
  await expect(page.getByText("标准答案")).toHaveCount(0)
})
test("整场阅卷和答卷逐题进度", async ({ page }) => {
  const mock = await session(page)
  await mock("training/exams?*", { items: [exam], total: 1 })
  await mock("training/exams/e/roster?*", {
    ...exam.counts,
    grading: { done: 15, running: 4, manual: 1 },
    items: [
      {
        userId: "u",
        name: "示例学员",
        status: "submitted",
        attempts: [attempt],
      },
    ],
    total: 1,
    totalScore: 100,
  })
  const items = [
    "遇到火灾时应该选择安全通道撤离。",
    "火警电话是 119。",
    "疏散时应乘坐普通电梯。",
    "发现烟雾时应及时报警。",
    "灭火前应确保自己有安全退路。",
  ].map((stem, i) => ({
    id: i + 1,
    questionId: i + 1,
    position: i + 1,
    points: 20,
    gradeSource: ["rule", "ai", "ai_key"][i],
    gradingStage: i === 3 ? "正在复核答案" : undefined,
    reviewReason: i === 4 ? "待人工确认" : undefined,
    awardedPoints: i < 3 ? 20 : null,
    content: {
      stem,
      kind: "true_false",
      options: [
        { id: 1, content: "正确" },
        { id: 2, content: "错误" },
      ],
    },
    answer: { optionIds: [1] },
  }))
  await mock("training/exams/e/attempts/a", {
    ...attempt,
    items,
    name: "示例学员",
    title: exam.title,
    rule: { aiGrading: true, config: {} },
  })
  await page.goto("/dashboard/exams/list")
  await page.getByRole("button", { name: /测验的更多操作/ }).click()
  await page.getByText("成绩", { exact: true }).first().click()
  await expect(page.getByText("已阅 15 / 20 份")).toBeVisible()
  await page.getByRole("button", { name: "查看答卷" }).click()
  await expect(page.getByText("已阅 3 / 5 题")).toBeVisible()
  await expect(page.getByText("第 4 题 · 正在复核答案")).toBeVisible()
})

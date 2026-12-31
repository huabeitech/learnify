import { expect, test } from "@playwright/test"
import { Permission } from "../src/generated/permissions"

for (const canCreate of [true, false]) {
  test(
    canCreate ? "有新增用户权限的成员可生成邀请" : "仅查看人员无法发起邀请",
    async ({ page }) => {
      await page.addInitScript(() =>
        localStorage.setItem("learnify.access-token", "test")
      )
      const permissions = canCreate
        ? [Permission.UserView, Permission.UserCreate]
        : [Permission.UserView]
      await page.route("**/api/v1/org/**", (route) => {
        const url = new URL(route.request().url())
        const path = url.pathname.split("/org/")[1]
        let data: unknown = { items: [], total: 0 }
        if (path === "auth/me")
          data = {
            id: "1",
            displayName: "陈老师",
            organizationName: "青禾学院",
            permissions,
          }
        if (path === "departments/tree")
          data = {
            totalMembers: 0,
            departments: [{ id: 4, name: "销售部", parentId: 0, members: 0 }],
          }
        if (path === "invitations/options")
          data = { remaining: 5, mailReady: true }
        if (path === "invitations") {
          const input = route.request().postDataJSON()
          expect(input).toEqual({
            departmentId: 4,
            days: 7,
            maxUses: 2,
            note: "内部",
          })
          data = {
            ...input,
            id: 1,
            joined: 0,
            link: "https://example.com/join/demo",
            expiresAt: "2099-01-01T00:00:00Z",
          }
        }
        return route.fulfill({ json: { code: 0, data } })
      })
      await page.goto("/dashboard/settings/departments")
      await page.getByText("销售部", { exact: true }).first().click()
      const invite = page.getByRole("button", { name: "邀请学员" })
      if (!canCreate) {
        await expect(invite).toHaveCount(0)
        return
      }
      await invite.click()
      await page.getByText("限制人数", { exact: true }).click()
      await page.getByLabel("人数上限").fill("2")
      await page.locator("#invite-note").fill("内部")
      await page.getByRole("button", { name: "生成邀请" }).click()
      await expect(page.getByLabel("邀请链接")).toHaveValue(
        "https://example.com/join/demo"
      )
      await expect(
        page.getByRole("button", { name: "下载二维码" })
      ).toBeEnabled()
      await page.keyboard.press("Escape")
      await expect(invite).toBeFocused()
    }
  )
}

test("修改邮箱清空验证码，验证后才能创建学员并进入学习首页", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 })
  const email = "xiaolin@example.com",
    token = "demo"
  let joined = false
  await page.route("**/api/v1/org/**", (route) => {
    const request = route.request()
    const path = new URL(request.url()).pathname.split("/org/")[1]
    let data: unknown = []
    if (path === "auth/join/demo")
      data = {
        organization: "青禾学院",
        organizationId: 1,
        department: "研发中心 / 前端组",
      }
    if (path === "learning-overview")
      data = {
        completedCourses: 0,
        studySeconds: 0,
        answered: 0,
        validCertificates: 0,
        days: [],
      }
    if (path === "learner-home/courses") data = { items: [], mine: false }
    if (path === "learner-home/schedule")
      data = {
        pendingCourses: 0,
        pendingPractices: 0,
        openExams: 0,
        tasks: [],
        records: false,
        serverNow: new Date().toISOString(),
      }
    if (path === "auth/join/code") {
      expect(request.postDataJSON()).toEqual({
        token,
        email: expect.any(String),
      })
      data = null
    }
    if (path === "auth/join/verify") {
      const body = request.postDataJSON()
      if (body.code !== "123456")
        return route.fulfill({
          status: 400,
          json: { code: 40000, message: "验证码错误" },
        })
      expect(body).toEqual({ token, email, code: "123456" })
      data = { existing: false, ticket: "proof" }
    }
    if (path === "auth/join") {
      expect(request.postDataJSON()).toEqual({
        name: "小林",
        email,
        token,
        ticket: "proof",
        password: "Hello2027",
      })
      joined = true
      data = { accessToken: "demo" }
    }
    if (path === "auth/me")
      data = {
        id: "2",
        organizationId: 1,
        displayName: "小林",
        permissions: [],
      }
    return route.fulfill({ json: { code: 0, data } })
  })
  await page.goto("/join/demo")
  const send = page.getByRole("button", { name: "发送验证码" })
  const next = page.getByRole("button", { name: "验证并继续" })
  await next.click()
  await expect(page.getByText("请填写姓名")).toBeVisible()
  await page.locator("#name").fill("小林")
  await page.locator("#email").fill("first@example.com")
  await send.click()
  await expect(page.getByText(/秒后重发/)).toBeDisabled()
  await page.locator("#code").fill("111111")
  await page.locator("#email").fill(email)
  await expect(page.locator("#code")).toHaveValue("")
  await send.click()
  await expect(page.getByText(/秒后重发/)).toBeDisabled()
  await page.locator("#code").fill("000000")
  await next.click()
  await expect(page.getByText("验证码错误")).toBeVisible()
  await page.locator("#code").fill("123456")
  await next.click()
  await page.locator("#password").fill("Hello2027")
  await page.locator("#confirmPassword").fill("Hello2028")
  await page.getByRole("button", { name: "加入组织" }).click()
  await expect(page.getByText(/不一致/)).toBeVisible()
  expect(joined).toBe(false)
  await page.locator("#confirmPassword").fill("Hello2027")
  await page.getByRole("button", { name: "加入组织" }).click()
  await expect(page).toHaveURL("/learn")
  expect(joined).toBe(true)
})

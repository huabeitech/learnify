import { expect, test } from "@playwright/test"

test.beforeEach(async ({ page }) => {
  // Keep the socket open but withhold all development messages.
  await page.routeWebSocket(/\/_next\/hmr(?:\?|$)/, () => {})
  await page.route("**/api/v1/org/**", (route) =>
    route.fulfill({ status: 503 })
  )
})

for (const { name, isOrgAdmin, redirect, destination } of [
  { name: "管理员直登进入学员端", isOrgAdmin: true, destination: "/learn" },
  {
    name: "管理员登录后回到管理端原页面",
    isOrgAdmin: true,
    redirect: "/dashboard/profile?from=login#profile",
    destination: "/dashboard/profile?from=login#profile",
  },
  {
    name: "学员登录后仍受管理端路由权限限制",
    isOrgAdmin: false,
    redirect: "/dashboard/profile",
    destination: "/learn",
  },
]) {
  test(name, async ({ page }) => {
    await page.route("**/org/auth/login", (route) =>
      route.fulfill({ json: { code: 0, data: { accessToken: "test" } } })
    )
    await page.route("**/org/auth/me", (route) =>
      route.fulfill({
        json: {
          code: 0,
          data: {
            id: "1",
            displayName: "测试账号",
            isOrgAdmin,
            permissions: [],
          },
        },
      })
    )
    await page.goto(
      redirect ? `/login?redirect=${encodeURIComponent(redirect)}` : "/login"
    )
    await page.getByLabel("账号").fill("test")
    await page.getByLabel("密码", { exact: true }).fill("test-password")
    await page.getByRole("button", { name: "登录", exact: true }).click()
    await expect(page).toHaveURL(destination)
  })
}

test("热更新通道无响应时，访客从根路径仍能打开登录表单", async ({ page }) => {
  await page.goto("/")
  await expect(page).toHaveURL("/login?redirect=%2Flearn")
  await expect(
    page.getByRole("button", { name: "登录", exact: true })
  ).toBeVisible()
})

test("热更新通道无响应时，已登录管理员从根路径直接进入学员端", async ({
  page,
}) => {
  await page.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  await page.route("**/org/auth/me", (route) =>
    route.fulfill({
      json: {
        code: 0,
        data: {
          id: "1",
          displayName: "管理员",
          isOrgAdmin: true,
          permissions: [],
        },
      },
    })
  )
  await page.goto("/")
  await expect(page).toHaveURL("/learn")
  await expect(
    page
      .getByRole("navigation", { name: "学员端导航" })
      .filter({ visible: true })
  ).toBeVisible()
})

test("忘记密码与一次性重置链接", async ({ page }) => {
  const ticket = "12." + "a".repeat(43)
  let used = false
  await page.route("**/org/auth/password-reset/*", (route) => {
    const req = route.request()
    const body = req.postDataJSON()
    if (req.url().endsWith("/request"))
      expect(body).toEqual({ email: "member@example.com" })
    else {
      expect(body.ticket).toBe(ticket)
      if (used)
        return route.fulfill({
          status: 400,
          json: { code: 40000, message: "重置链接已失效" },
        })
      if (req.url().endsWith("/confirm")) {
        expect(body.password).toBe("changed123")
        used = true
      }
    }
    return route.fulfill({ json: { code: 0, data: null } })
  })
  await page.goto("/login")
  await page.getByRole("link", { name: "忘记密码？" }).click()
  await page.getByRole("button", { name: "发送重置邮件" }).click()
  await expect(page.getByLabel("邮箱", { exact: true })).toBeFocused()
  await page.getByLabel("邮箱", { exact: true }).fill("member@example.com")
  await page.keyboard.press("Enter")
  await expect(page.getByText(/如果该邮箱已关联/)).toBeVisible()
  await expect(
    page.getByRole("button", { name: /秒后重新发送/ })
  ).toBeDisabled()
  const url = "/reset-password#" + ticket
  await page.goto(url)
  await page.getByLabel("新密码", { exact: true }).fill("changed123")
  await page.getByLabel("确认新密码").fill("changed124")
  await page.getByRole("button", { name: "重置密码" }).click()
  await expect(page.getByText("两次输入的密码不一致")).toBeVisible()
  await page.getByLabel("确认新密码").fill("changed123")
  await page.keyboard.press("Enter")
  await expect(page.getByRole("heading", { name: "密码已重置" })).toBeVisible()
  await page.getByRole("link", { name: "返回登录" }).click()
  await expect(page.getByLabel("账号")).toBeVisible()
  await page.goto(url)
  await page.getByRole("link", { name: "重新申请" }).click()
  await expect(page.getByLabel("邮箱")).toBeVisible()
})

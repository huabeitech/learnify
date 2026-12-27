import { expect, test } from "@playwright/test"

test.beforeEach(async ({ page }) => {
  // Keep the socket open but withhold all development messages.
  await page.routeWebSocket(/\/_next\/hmr(?:\?|$)/, () => {})
})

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

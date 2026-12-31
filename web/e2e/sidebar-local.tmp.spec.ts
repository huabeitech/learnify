import { expect, test } from "@playwright/test"

test("desktop sidebar preferences survive reopening on each platform", async ({
  context,
}) => {
  await context.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  await context.route(/\/api\//, (route) => {
    const data = route.request().url().endsWith("/auth/me")
      ? {
          id: "1",
          username: "test",
          displayName: "测试用户",
          organizationName: "测试组织",
          userType: "admin",
          isOrgAdmin: true,
          permissions: [],
        }
      : route.request().url().includes("/api/v1/org/")
        ? []
        : { items: [], total: 0 }
    return route.fulfill({ json: { code: 0, data } })
  })
  for (const path of [
    "/dashboard/settings/permissions",
    "/admin/organizations",
  ]) {
    let page = await context.newPage()
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(path)
    await page.getByRole("button", { name: "收起侧栏", exact: true }).click()
    await page.reload()
    await expect(
      page.getByRole("button", { name: "展开侧栏", exact: true })
    ).toBeVisible()
    await page.close()
    page = await context.newPage()
    await page.setViewportSize({ width: 390, height: 844 })
    await page.emulateMedia({ colorScheme: "dark" })
    await page.goto(path)
    await page.getByRole("button", { name: "展开侧栏", exact: true }).click()
    await expect(page.getByRole("dialog")).toBeVisible()
    await page.keyboard.press("Escape")
    await expect(page.getByRole("dialog")).toBeHidden()
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.getByRole("button", { name: "展开侧栏", exact: true }).click()
    await page.close()
    page = await context.newPage()
    await page.goto(path)
    await expect(
      page.getByRole("button", { name: "收起侧栏", exact: true })
    ).toBeVisible()
    // Leave dashboard collapsed to check that the admin starts expanded.
    if (path === "/dashboard/settings/permissions")
      await page.getByRole("button", { name: "收起侧栏", exact: true }).click()
    await page.close()
  }
})

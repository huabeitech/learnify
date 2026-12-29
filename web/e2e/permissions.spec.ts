import { test, expect } from "@playwright/test"
import { Permission } from "../src/generated/permissions"

for (const create of [false, true]) {
  test(
    create ? "有新增权限的成员可以打开角色表单" : "只读角色无法新增角色",
    async ({ page }) => {
      await page.addInitScript(() =>
        localStorage.setItem("learnify.access-token", "test")
      )
      await page.route("**/api/v1/org/**", (route) => {
        const profile = {
          id: "1",
          displayName: "组织成员",
          isOrgAdmin: false,
          permissions: create
            ? [Permission.RoleView, Permission.RoleCreate]
            : [Permission.RoleView],
        }
        const data = route.request().url().endsWith("/auth/me") ? profile : []
        return route.fulfill({ json: { code: 0, data } })
      })
      await page.goto("/dashboard/settings/permissions")
      await expect(
        page.getByRole("heading", { name: "角色列表" })
      ).toBeVisible()
      const add = page.getByRole("button", { name: "添加角色" })
      if (!create) {
        await expect(add).toHaveCount(0)
        return
      }
      await add.click()
      await expect(page.getByRole("dialog", { name: "添加角色" })).toBeVisible()
    }
  )
}

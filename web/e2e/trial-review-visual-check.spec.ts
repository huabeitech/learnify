import { expect, test } from "@playwright/test"

for (const width of [1280, 375]) {
  for (const theme of ["light", "dark"]) {
    test(`审核确认 ${width} ${theme}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 720 })
      await page.emulateMedia({ reducedMotion: "reduce" })
      await page.addInitScript(
        (theme) => localStorage.setItem("learnify-theme", theme),
        theme
      )
      const writes: Array<{ accepted: boolean; feedback: string }> = []
      let fail = true
      let resolved = false
      const trial = {
        id: 1,
        organizationId: 1,
        organizationName: "试用测试组织",
        trial: true,
        contact: "联系人",
        email: "applicant@example.test",
        phone: "13800138000",
        createdAt: "2026-12-30T00:00:00Z",
      }
      await page.route("**/admin/api/**", async (route) => {
        const path = new URL(route.request().url()).pathname
        if (path.endsWith("/billing/resolve")) {
          writes.push(route.request().postDataJSON())
          if (fail) {
            fail = false
            await route.fulfill({
              status: 400,
              json: { code: 40000, message: "请稍后重试" },
            })
            return
          }
          resolved = true
        }
        const data = path.endsWith("/auth/me")
          ? { id: "1", displayName: "平台管理员" }
          : { items: resolved ? [] : [trial], total: resolved ? 0 : 1 }
        await route.fulfill({ json: { code: 0, data } })
      })
      await page.goto("/admin/service-requests")
      const sheet = page.getByRole("dialog")
      await expect(async () => {
        if (!(await sheet.isVisible()))
          await page.getByRole("button", { name: /^审核 ·/ }).press("Enter")
        await expect(sheet).toBeVisible({ timeout: 750 })
      }).toPass({ timeout: 8000 })
      const approve = sheet.getByRole("button", { name: "通过并开通试用" })
      const reject = sheet.getByRole("button", { name: "退回申请" })
      const dialog = page.getByRole("alertdialog")
      await expect(reject).toBeDisabled()
      await approve.click()
      await expect(dialog).toHaveAccessibleName("确认开通专业版试用？")
      await expect(dialog).toContainText("14 天")
      await expect(dialog.getByRole("button", { name: "取消" })).toBeFocused()
      await page.keyboard.press("Escape")
      await expect(dialog).toBeHidden()
      await expect(approve).toBeFocused()
      expect(writes).toHaveLength(0)

      const feedback = sheet.getByRole("textbox", { name: "处理说明" })
      await feedback.fill("请补充信息")
      await reject.click()
      await expect(dialog).toContainText("applicant@example.test")
      await dialog.getByRole("button", { name: "取消" }).click()
      await expect(reject).toBeFocused()
      await expect(feedback).toHaveValue("请补充信息")
      expect(writes).toHaveLength(0)

      const approveNow = theme === "light"
      await (approveNow ? approve : reject).click()
      const submit = dialog.getByRole("button", {
        name: approveNow ? "确认开通" : "确认退回",
      })
      await page.screenshot({
        path: `/tmp/learnify-review-${width}-${theme}.png`,
        fullPage: true,
        animations: "disabled",
      })
      await submit.click()
      await expect(dialog.getByRole("alert")).toContainText("请稍后重试")
      await submit.click()
      await expect(dialog).toBeHidden()
      await expect(sheet).toBeHidden()
      expect(writes).toEqual([
        { id: 1, accepted: approveNow, feedback: "请补充信息" },
        { id: 1, accepted: approveNow, feedback: "请补充信息" },
      ])
    })
  }
}

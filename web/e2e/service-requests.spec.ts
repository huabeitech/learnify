import { expect, test } from "@playwright/test"

for (const width of [1280, 375]) {
  for (const theme of ["light", "dark"]) {
    test(`试用提交后留在弹窗 ${width}px ${theme}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 720 })
      await page.addInitScript((theme) => {
        localStorage.setItem("learnify.access-token", "test")
        localStorage.setItem("learnify-theme", theme)
      }, theme)
      const submissions: Record<string, unknown>[] = []
      let purchase: Record<string, unknown> | undefined
      let edition = "free"
      let trialAvailable = true
      let trialResolved = false
      await page.route("**/api/v1/org/**", async (route) => {
        const path = new URL(route.request().url()).pathname
        let data: unknown = null
        if (path.endsWith("/auth/me")) {
          data = {
            id: "1",
            username: "admin",
            displayName: "组织管理员",
            organizationName: "试用测试组织",
            isOrgAdmin: true,
            email: "owner@example.com",
            permissions: [],
          }
        } else if (path.endsWith("/training/workbench")) {
          data = { totals: {}, schedule: [], courses: [], events: [] }
        } else if (path.endsWith("/billing")) {
          data = {
            active: true,
            cloud: true,
            service: {
              edition,
              name: "免费版",
              members: 10,
              storageMB: 1024,
              mode: "once",
              creditUnits: 10000,
              features: [],
            },
            available: 0,
            members: 1,
            bytes: 0,
            held: 0,
            used: 0,
            trialAvailable,
            requests: [
              ...(purchase ? [{ ...purchase, id: 2 }] : []),
              ...(submissions.length === 2
                ? [
                    {
                      ...submissions[1],
                      id: 1,
                      accepted: false,
                      feedback: trialResolved ? "请补充信息" : "",
                      resolvedAt: trialResolved
                        ? "2026-12-30T00:00:00Z"
                        : undefined,
                    },
                  ]
                : []),
            ],
          }
        } else if (path.endsWith("/billing/requests")) {
          const submission = route.request().postDataJSON()
          if (!submission.trial) {
            purchase = submission
            await route.fulfill({ json: { code: 0, data } })
            return
          }
          submissions.push(submission)
          if (submissions.length === 1) {
            await route.abort()
            return
          }
        }
        await route.fulfill({ json: { code: 0, data } })
      })

      await page.goto("/dashboard")
      await expect(page.locator("html")).toHaveClass(new RegExp(theme))
      await expect(
        page.getByRole("button", { name: "申请专业版试用" })
      ).toBeEnabled()
      await page.getByRole("button", { name: "咨询购买", exact: true }).click()
      const dialog = page.getByRole("dialog")
      await expect(dialog.getByLabel("意向购买人数")).toHaveValue("100")
      await expect(dialog.getByText(/试用测试组织|线下付款/)).toHaveCount(0)
      await expect(dialog.getByText("*", { exact: true })).toHaveCount(5)
      await page.keyboard.press("Escape")
      await expect(dialog).toBeHidden()

      await page.goto("/dashboard?trial=300")
      const contact = dialog.getByRole("textbox", { name: /^联系人/ })
      const phone = dialog.getByLabel("联系电话")
      const submit = dialog.getByRole("button", { name: "提交试用申请" })
      await expect(dialog).toHaveAccessibleName("申请专业版试用")
      await expect(dialog.getByText("*", { exact: true })).toHaveCount(4)
      await expect(dialog.getByLabel("意向购买人数")).toHaveCount(0)
      await expect(dialog.getByText(/试用测试组织|审核通过后试用/)).toHaveCount(
        0
      )
      await submit.click()
      await expect(contact).toBeFocused()
      await expect(dialog.getByText("请输入联系人")).toBeVisible()
      await expect(dialog.getByText("请输入有效的联系电话")).toBeVisible()
      expect(submissions).toHaveLength(0)

      await contact.fill("试用联系人")
      await phone.fill("13800138000")
      await dialog.getByRole("checkbox").check()
      await submit.click()
      await expect(dialog.getByRole("alert")).toBeVisible()
      await expect(contact).toHaveValue("试用联系人")
      await submit.click()

      await expect(dialog).toHaveAccessibleName("试用申请已提交")
      await expect(dialog.getByText(/尽快.*联系.*协助开通试用/)).toBeVisible()
      await expect(contact).toHaveCount(0)
      expect(submissions).toHaveLength(2)
      expect(submissions[1]).not.toHaveProperty("members")
      const close = dialog.getByRole("button", { name: "关闭", exact: true })
      await expect(close).toBeFocused()
      const bounds = await dialog.boundingBox()
      expect(bounds!.x).toBeGreaterThanOrEqual(0)
      expect(bounds!.x + bounds!.width).toBeLessThanOrEqual(width)
      await close.press("Enter")
      await expect(dialog).toBeHidden()
      const pending = page.getByRole("button", { name: "试用待审核" })
      await expect(pending).toBeVisible()
      await expect(pending).toBeFocused()
      if (width === 1280) {
        await pending.hover()
      } else {
        await pending.click()
      }
      await expect(dialog).toHaveAccessibleName("试用申请已提交")
      await expect(dialog.getByText(/等待工作人员审核/)).toBeVisible()
      await page.screenshot({ path: info.outputPath("trial-status.png") })
      await page.keyboard.press("Escape")
      await expect(dialog).toBeHidden()
      await expect(page.getByRole("button", { name: "咨询购买" })).toBeEnabled()
      await expect(page.getByRole("button", { name: "服务详情" })).toBeEnabled()

      trialResolved = true
      await page.goto("/dashboard")
      const applyAgain = page.getByRole("button", { name: "申请专业版试用" })
      await expect(applyAgain).toBeEnabled()
      await expect(page.getByText(/试用申请未通过|请补充信息/)).toHaveCount(0)
      await applyAgain.click()
      await expect(dialog).toHaveAccessibleName("申请专业版试用")
      await expect(contact).toHaveValue("试用联系人")
      await page.keyboard.press("Escape")
      await expect(applyAgain).toBeFocused()

      await page.getByRole("button", { name: "咨询购买", exact: true }).click()
      await contact.fill("购买联系人")
      await phone.fill("13800138000")
      await dialog.getByRole("checkbox").check()
      await dialog.getByRole("button", { name: "提交购买咨询" }).click()
      await expect(dialog).toHaveAccessibleName("购买咨询已提交")
      await expect(dialog.getByText(/确认规格、报价和服务期/)).toBeVisible()
      await expect(close).toBeFocused()
      await close.press("Enter")
      await expect(dialog).toBeHidden()
      const purchaseStatus = page.getByRole("button", { name: "咨询待跟进" })
      await expect(purchaseStatus).toBeFocused()
      if (width === 1280) {
        await purchaseStatus.hover()
      } else {
        await purchaseStatus.press("Enter")
      }
      await expect(dialog).toHaveAccessibleName("购买咨询已提交")
      await expect(
        dialog.getByText(/意向 100 人档 · 等待电话或邮件联系/)
      ).toBeVisible()
      const popoverBounds = await dialog.boundingBox()
      expect(popoverBounds!.x).toBeGreaterThanOrEqual(0)
      expect(popoverBounds!.x + popoverBounds!.width).toBeLessThanOrEqual(width)
      await page.screenshot({ path: info.outputPath("purchase-status.png") })
      await page.keyboard.press("Escape")
      await expect(dialog).toBeHidden()

      purchase = {
        ...purchase,
        resolvedAt: "2026-12-30T00:00:00Z",
        feedback: "已电话联系",
      }
      trialAvailable = false
      for (const [currentEdition, label] of [
        ["trial", "试用中"],
        ["free", "试用已结束"],
        ["pro", "已开通专业版"],
      ]) {
        edition = currentEdition
        await page.goto("/dashboard")
        const status = page.getByRole("button", { name: label, exact: true })
        await expect(status).toBeVisible()
        await expect(status).toBeDisabled()
        await expect(page.getByText(/购买咨询已跟进|已电话联系/)).toHaveCount(0)
        if (currentEdition === "trial") {
          await expect(status).toHaveClass(/bg-orange-100/)
          await expect(
            page.getByRole("button", { name: "咨询购买" })
          ).toBeEnabled()
          await page.screenshot({ path: info.outputPath("active-trial.png") })
        }
      }
    })
  }
}

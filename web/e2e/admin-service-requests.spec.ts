import { test, expect } from "@playwright/test"

for (const width of [1440, 375]) {
  for (const theme of ["light", "dark"] as const) {
    test(`服务申请审核与跟进 ${width} ${theme}`, async ({ page }, info) => {
      await page.setViewportSize({ width, height: 850 })
      await page.emulateMedia({ colorScheme: theme })
      await page.addInitScript(
        (theme) => localStorage.setItem("learnify-theme", theme),
        theme
      )
      const rows = ["云杉科技", "青山教育", "松林学院"].map(
        (organizationName, i) => ({
          id: i + 1,
          organizationId: i + 1,
          organizationName,
          contact: ["林老师", "陈老师", "刘老师"][i],
          trial: i !== 1,
          members: i === 1 ? 300 : 0,
          phone: "13800000000",
          email: "training@example.com",
          note: "希望了解培训和考试功能。",
          createdAt: "2026-12-20T08:30:00Z",
          resolvedAt: "",
          accepted: false,
          feedback: "",
          operator: "",
        })
      )
      await page.route("**/admin/api/**", async (route) => {
        const url = new URL(route.request().url())
        let data: unknown = null
        if (url.pathname.endsWith("/auth/me"))
          data = {
            id: "1",
            userType: "admin",
            username: "admin",
            displayName: "平台管理员",
            status: 1,
          }
        if (url.pathname.endsWith("/service-requests")) {
          const status = url.searchParams.get("status")
          const items = rows.filter(
            (r) =>
              !status ||
              (status === "pending" && !r.resolvedAt) ||
              (status === "returned" && r.resolvedAt && !r.accepted)
          )
          data = { items, total: items.length }
        }
        if (url.pathname.endsWith("/resolve")) {
          const body = route.request().postDataJSON()
          const row = rows.find((r) => r.id === body.id)!
          expect(url.pathname).toBe(
            "/admin/api/organizations/" +
              row.organizationId +
              "/billing/resolve"
          )
          Object.assign(row, body, {
            resolvedAt: "2026-12-20T09:20:00Z",
            operator: "admin",
          })
        }
        await route.fulfill({ json: { code: 0, data } })
      })
      await page.goto("/admin/service-requests")
      const button = (name: string) =>
        page.getByRole("button", { name, exact: true })
      await expect(button("审核 · 云杉科技")).toBeVisible({ timeout: 10000 })
      await page.screenshot({
        path: info.outputPath("list.png"),
        fullPage: true,
      })
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth)
      ).toBe(width)
      await button(width < 600 ? "云杉科技" : "审核 · 云杉科技").click()
      await expect(button("退回申请")).toBeDisabled()
      await page.getByLabel("处理说明").fill("请补充培训计划")
      await expect(button("退回申请")).toBeEnabled()
      await page.screenshot({
        path: info.outputPath("review.png"),
        fullPage: true,
      })
      await button("退回申请").click()
      await button("确认退回").click()
      await button("跟进 · 青山教育").click()
      await button("标记已跟进").click()
      await button("审核 · 松林学院").click()
      await button("通过并开通试用").click()
      await button("确认开通").click()
      await expect(page.getByText("暂无待处理申请")).toBeVisible()
      expect(rows.map((r) => r.accepted)).toEqual([false, true, true])
      await page
        .getByLabel("处理状态", { exact: true })
        .selectOption("returned")
      await button("查询").click()
      await button("详情 · 云杉科技").click()
      await expect(page.getByText("请补充培训计划")).toBeVisible()
      await page.keyboard.press("Escape")
      await expect(page.getByRole("dialog")).toHaveCount(0)
    })
  }
}

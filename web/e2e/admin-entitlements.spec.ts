import { test, expect } from "@playwright/test"

test("组织权益与单独积分调整分开提交", async ({ page }) => {
  const service = {
    name: "专业版",
    code: "pro",
    edition: "pro",
    planId: 2,
    start: "2026-01-01",
    end: "2026-12-31",
    members: 100,
    storageMB: 51200,
    features: ["ai_grading"],
    mode: "monthly",
    creditUnits: 10000000,
  }
  const writes: Record<string, unknown>[] = []
  await page.route("**/admin/api/**", async (route) => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    let data: unknown = { items: [], total: 0 }
    if (path.endsWith("/auth/me"))
      data = {
        id: "1",
        username: "admin",
        displayName: "管理员",
        userType: "admin",
      }
    if (path.endsWith("/organizations/1"))
      data = {
        id: 1,
        name: "青山教育",
        enabled: true,
        users: 1,
        courses: 0,
        exams: 0,
      }
    if (path.endsWith("/plans"))
      data = { items: [{ ...service, id: 2, enabled: true }], total: 1 }
    if (path.endsWith("/billing")) {
      if (req.method() === "POST") writes.push(req.postDataJSON())
      data = {
        service,
        version: 3,
        active: true,
        bytes: 0,
        members: 1,
        available: 10000000,
        used: 0,
        held: 0,
        usage: [],
        logs: [],
      }
    }
    await route.fulfill({ json: { code: 0, data } })
  })
  await page.goto("/admin/organizations/1")
  const tab = (name: string) => page.getByRole("tab", { name, exact: true })
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true })
  await tab("服务与权益").click()
  for (const name of ["积分流水", "模型调用"]) {
    await tab(name).click()
    await expect(page.getByRole("grid", { name, exact: true })).toBeVisible()
    await expect(page.getByRole("dialog").getByText("显示列")).toHaveCount(0)
  }
  await button("调整权益").click()
  const dialog = page.getByRole("dialog", { name: "调整权益", exact: true })
  const members = dialog.getByLabel(/学员名额/)
  await members.fill("105")
  await tab("单独调整积分").click()
  const gift = dialog.getByLabel("调整数量")
  await gift.fill("0")
  await dialog.getByLabel("调整原因", { exact: true }).fill("核对用量")
  await button("调整积分").click()
  await expect(dialog.getByText("调整数量不能为 0")).toBeVisible()
  await gift.fill("-2.5")
  await expect(dialog.getByText(/线下增购/)).toBeHidden()
  await button("调整积分").click()
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "取消" })
    .click()
  await tab("套餐与额度").click()
  await expect(members).toHaveValue("105")
  await tab("单独调整积分").click()
  await expect(gift).toHaveValue("-2.5")
  await button("调整积分").click()
  await button("确认调整").click()
  await expect(dialog).toHaveCount(0)
  expect(writes).toHaveLength(1)
  expect(writes[0]).toMatchObject({
    gift: -25000,
    version: 3,
    purchased: false,
    until: "",
    reason: "核对用量",
  })
  expect(writes[0]).not.toHaveProperty("service")
  await button("调整权益").click()
  await members.fill("120")
  await button("保存权益").click()
  await button("确认保存").click()
  await expect(dialog).toHaveCount(0)
  expect(writes).toHaveLength(2)
  expect(writes[1]).toMatchObject({
    service: { members: 120, creditUnits: 10000000 },
    version: 3,
  })
  expect(writes[1]).not.toHaveProperty("gift")
})

import { expect, test } from "@playwright/test"

test("个人资料独立绑定和换绑邮箱", async ({ page }) => {
  await page.addInitScript(() =>
    localStorage.setItem("learnify.access-token", "test")
  )
  const user = {
    id: "1",
    username: "chen",
    displayName: "陈老师",
    organizationName: "青禾学院",
    phone: "",
    email: "",
    permissions: [],
  }
  let sent = ""
  await page.route("**/api/v1/org/**", (route) => {
    const req = route.request()
    const path = new URL(req.url()).pathname
    if (path.endsWith("/auth/email/code")) sent = req.postDataJSON().email
    if (path.endsWith("/auth/email")) {
      const body = req.postDataJSON()
      expect(body.email).toBe(sent)
      expect(body.currentPassword).toBe("test-password")
      if (body.code !== "123456")
        return route.fulfill({
          json: { code: 40001, message: "验证码错误，请重新输入", data: null },
        })
      user.email = body.email
    }
    if (path.endsWith("/auth/profile"))
      expect(req.postDataJSON()).not.toHaveProperty("email")
    return route.fulfill({
      json: { code: 0, data: path.endsWith("/auth/me") ? user : null },
    })
  })
  await page.goto("/learn/user/profile")
  const dialog = page.getByRole("dialog", { name: /^(绑定|修改)邮箱$/ })
  const bind = page.getByRole("button", { name: "绑定邮箱", exact: true })
  await bind.click()
  await page.keyboard.press("Escape")
  await expect(bind).toBeFocused()
  await bind.click()
  await dialog.getByLabel("新邮箱").fill("chen@example.com")
  await dialog.getByText("获取验证码").click()
  await expect(dialog.getByText(/秒后重发/)).toBeDisabled()
  await dialog.getByLabel("邮箱验证码").fill("000000")
  await dialog.getByLabel("当前密码").fill("test-password")
  await dialog.getByText("确认绑定").click()
  await expect(dialog.getByText(/验证码错误/)).toBeVisible()
  await dialog.getByLabel("邮箱验证码").fill("123456")
  await dialog.getByText("确认绑定").click()
  await expect(
    page.getByText("chen@example.com", { exact: true }).first()
  ).toBeVisible()
  await page.reload()
  for (const width of [320, 640, 768, 1024, 1440]) {
    await page.setViewportSize({ width, height: 850 })
    await page.getByRole("button", { name: "修改邮箱", exact: true }).click()
    await expect(dialog).toBeVisible()
    await expect
      .poll(() => dialog.evaluate((el) => el.scrollWidth - el.clientWidth))
      .toBeLessThanOrEqual(1)
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth)
    ).toBeLessThanOrEqual(width)

    if (width !== 1440) await dialog.getByText("取消").click()
  }
  await dialog.getByLabel("新邮箱").fill("new@example.com")
  await dialog.getByText("获取验证码").click()
  await dialog.getByLabel("邮箱验证码").fill("123456")
  await dialog.getByLabel("当前密码").fill("test-password")
  await dialog.getByText("确认修改").click()
  await expect(
    page.getByText("new@example.com", { exact: true }).first()
  ).toBeVisible()
  await page.getByText("保存资料").click()
  await expect(page.getByText("个人资料已保存")).toBeVisible()
})

for (const platform of [false, true]) {
  test(
    (platform ? "平台" : "组织") + "编辑成员时可保存登录账号和邮箱",
    async ({ page }) => {
      await page.addInitScript(() =>
        localStorage.setItem("learnify.access-token", "test")
      )
      const member = {
        id: "2",
        username: "chen",
        displayName: "陈老师",
        userType: "user",
        status: 1,
        organizationId: 1,
        organizationName: "青禾学院",
        phone: "",
        email: "chen@example.com",
        manageable: true,
        roleNames: [],
        roleIds: [],
      }
      const writes: unknown[] = []
      await page.route(
        platform ? "**/admin/api/**" : "**/api/v1/org/**",
        (route) => {
          if (["PATCH", "PUT"].includes(route.request().method())) {
            const data = route.request().postDataJSON()
            writes.push(data)
            Object.assign(member, {
              username: data.username,
              email: data.email,
            })
            return route.fulfill({ json: { code: 0, data: member } })
          }
          const path = new URL(route.request().url()).pathname
          let data: unknown = { items: [], total: 0 }
          if (path.endsWith("/auth/me"))
            data = {
              id: "1",
              username: "admin",
              userType: platform ? "admin" : "user",
              displayName: "管理员",
              isOrgAdmin: true,
              permissions: [],
            }
          if (path.endsWith("/users")) data = { items: [member], total: 1 }
          if (path.endsWith("/departments/tree"))
            data = { totalMembers: 1, departments: [] }
          return route.fulfill({ json: { code: 0, data } })
        }
      )
      await page.goto(
        platform ? "/admin/users" : "/dashboard/settings/departments"
      )
      for (const width of [1440, 375]) {
        await page.setViewportSize({ width, height: 850 })
        await page.emulateMedia({
          colorScheme: width === 375 ? "dark" : "light",
        })
        await expect(page.getByText("陈老师").first()).toBeVisible()
        const edit = page.getByRole("button", { name: /^编辑 · / }).first()
        if (width === 1440) {
          // 将整列滚入视口，避免浏览器聚焦时再次横向滚动。
          await edit.evaluate((button) =>
            button
              .closest('[data-column-id="actions"]')
              ?.scrollIntoView({ inline: "end", block: "nearest" })
          )
          await edit.click()
        } else await edit.press("Enter")
        const dialog = page.getByRole("dialog", { name: "编辑用户" })
        const username = dialog.getByRole("textbox", { name: "登录账号" })
        const email = dialog.getByRole("textbox", { name: "邮箱" })
        await expect(username).toHaveValue(member.username)
        await expect(email).toHaveValue(member.email)
        const updates = {
          username: `chen-${width}`,
          email: `chen-${width}@example.com`,
        }
        await username.fill(updates.username)
        await email.fill(updates.email)
        await dialog.getByRole("button", { name: /^保存/ }).click()
        await expect(dialog).toBeHidden()
        expect(writes.at(-1)).toMatchObject(updates)
      }
    }
  )
}

import { test, expect } from "@playwright/test"

test("注册邮箱验证通过后用一次性凭据创建组织", async ({ page }) => {
  const email = "owner@example.com"
  let created = false
  await page.route("**/api/v1/org/**", (route) => {
    const req = route.request()
    const path = new URL(req.url()).pathname.split("/org/")[1]
    let data: unknown = null
    if (path === "auth/registration") {
      if (req.method() === "GET") data = { enabled: true }
      else {
        expect(req.postDataJSON()).toEqual({
          email,
          ticket: "ticket",
          name: "测试学校",
          password: "Hello2027",
        })
        created = true
        data = { accessToken: "registered" }
      }
    }
    if (path === "auth/registration/code")
      expect(req.postDataJSON()).toEqual({ email })
    if (path === "auth/registration/verify") {
      expect(req.postDataJSON()).toEqual({ email, code: "123456" })
      data = { existing: false, ticket: "ticket" }
    }
    if (path === "auth/me" && created)
      data = { id: "1", displayName: "负责人", permissions: [] }
    return route.fulfill({ json: { code: 0, data } })
  })
  await page.goto("/register")
  await page.locator("#email").fill(email)
  await page.locator("#terms").check()
  await page.getByRole("button", { name: "发送验证码" }).click()
  await expect(page.getByText(/秒后重发/)).toBeDisabled()
  await page.locator("#code").fill("123456")
  await page.getByRole("button", { name: "验证并继续" }).click()
  await page.locator("#name").fill("测试学校")
  await page.locator("#password").fill("Hello2027")
  await page.getByRole("button", { name: "创建免费组织并登录" }).click()
  await expect.poll(() => created).toBe(true)
})

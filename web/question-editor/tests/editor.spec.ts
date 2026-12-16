import { expect, test, type Page } from "@playwright/test"
import { existsSync, readFileSync } from "node:fs"
const schema = JSON.parse(
  readFileSync(
    new URL("../src/question-content.schema.json", import.meta.url),
    "utf8"
  )
)

async function load(page: Page, doc: unknown, schemaVersion = 1) {
  const details = page.locator("details").filter({ hasText: "加载正文 JSON" })
  if ((await details.getAttribute("open")) === null)
    await details.locator("summary").click()
  await details
    .getByLabel("正文 JSON")
    .fill(JSON.stringify({ schemaVersion, doc }))
  await details.getByRole("button", { name: "加载", exact: true }).click()
}
test.beforeEach(async ({ page }) => {
  await page.goto("/")
  await expect(page.getByRole("textbox", { name: "试题正文" })).toBeVisible()
})
test("空位按正文顺序关联答案并支持撤销、试填和只读", async ({ page }) => {
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body
    .locator("p")
    .first()
    .click({ position: { x: 1, y: 10 } })
  await page.keyboard.press("ArrowLeft")
  await page.keyboard.press("Shift+ArrowRight")
  await page.getByRole("button", { name: "设为空位" }).click()
  const answer = page.getByLabel("标准答案", { exact: true })
  await expect(answer).toHaveValue("一")
  await answer.fill("壹")
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "插入空位", exact: true })
    .click()
  const blanks = body.locator("[data-blank-id]")
  await expect(blanks).toHaveCount(2)
  await page.getByRole("button", { name: "撤销", exact: true }).click()
  await expect(blanks).toHaveCount(1)
  await page.getByRole("button", { name: "重做", exact: true }).click()
  await expect(blanks).toHaveCount(2)
  await blanks.first().click()
  await expect(answer).toHaveValue("壹")
  await page.keyboard.press("Escape")
  await page.getByRole("button", { name: "预览", exact: true }).click()
  const input = page.getByRole("textbox", { name: "空 1", exact: true })
  await expect(input).toHaveJSProperty("placeholder", "")
  await input.fill("42")
  await expect(page.getByText("已填写 1 / 2 空")).toBeVisible()
  await page.getByRole("button", { name: "返回编辑" }).click()
  await blanks.first().click()
  await expect(answer).toHaveValue("壹")
  await page.keyboard.press("Escape")
  await page.getByLabel("只读", { exact: true }).check()
  await expect(page.getByRole("toolbar")).toHaveCount(0)
  await expect(input).toHaveAttribute("readonly", "")
})
test("规范样例通过编辑器回填，未知版本或字段保留当前输入", async ({ page }) => {
  const source = new URL(
    "../../../shared/question/content/schema.json",
    import.meta.url
  )
  expect(schema).toEqual(JSON.parse(readFileSync(source, "utf8")))

  // A public checkout includes the shared schema and editor examples.
  const examples = new URL("../README.md", import.meta.url)
  const spec = new URL(
    "../../../docs/docs/question-schema/试题内容格式规范.md",
    import.meta.url
  )
  if (existsSync(spec)) {
    const original = new URL("question-content.schema.json", spec)
    expect(schema).toEqual(JSON.parse(readFileSync(original, "utf8")))
  }
  const docs = (existsSync(spec) ? [spec, examples] : [examples])
    .flatMap((file) => [
      ...readFileSync(file, "utf8").matchAll(/^```json\n([\s\S]*?)\n```/gm),
    ])
    .map((m) => JSON.parse(m[1]))
    .map((v) => v.doc ?? v)
    .filter((v) => v.type === "doc")
  expect(docs.length).toBeGreaterThan(0)
  for (const doc of docs) {
    await load(page, doc)
    await expect(page.getByRole("alert")).toHaveCount(0)
    await expect(page.locator("[data-testid=json]")).toContainText(
      JSON.stringify(doc.content[0].type)
    )
  }
  await expect(page.getByRole("textbox", { name: "试题正文" })).toContainText(
    "<b>A</b>"
  )
  await load(page, {
    type: "doc",
    content: [{ type: "paragraph", extra: "保留" }],
  })
  await expect(page.getByRole("alert")).toContainText("不符合")
  await expect(page.getByRole("textbox", { name: "试题正文" })).toContainText(
    "<b>A</b>"
  )
})
test("工具栏创建表格、公式与窄屏分栏", async ({ page }) => {
  await load(page, { type: "doc", content: [{ type: "paragraph" }] })
  await page.getByRole("button", { name: "公式", exact: true }).click()
  await page.getByRole("radio", { name: "独立公式" }).check()
  await page.getByRole("button", { name: "切换到 LaTeX 源码" }).click()
  await page.getByLabel("LaTeX 源码").fill("\\frac{1}{2}")
  await page.getByRole("button", { name: "确定", exact: true }).click()
  await expect(page.locator(".qe-prose .katex")).toBeVisible()
  await page.getByLabel("插入内容").selectOption("columns")
  await page.getByRole("button", { name: "确定", exact: true }).click()
  await expect(page.locator("[data-q-node=column]")).toHaveCount(2)
  await page.locator("[data-q-node=column] p").first().click()
  await page.getByLabel("表格", { exact: true }).selectOption("插入表格")
  await expect(page.locator(".qe-prose table")).toHaveCount(1)
  await page.setViewportSize({ width: 360, height: 800 })
  const columns = await page
    .locator("[data-q-node=column]")
    .evaluateAll((ns) => ns.map((n) => n.getBoundingClientRect().top))
  expect(columns[1]).toBeGreaterThan(columns[0])
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth
    )
  ).toBeTruthy()
})
test("同题复制生成独立空位和答案，剪切移动保留 ID", async ({
  page,
  context,
}) => {
  await context.grantPermissions(["clipboard-read", "clipboard-write"])
  const body = page.getByRole("textbox", { name: "试题正文" })
  const blanks = body.locator("[data-blank-id]")
  const answer = page.getByLabel("标准答案", { exact: true })
  await blanks.first().click()
  await page.keyboard.press("Escape")
  await page.keyboard.press("ControlOrMeta+c")
  await body
    .locator("p")
    .first()
    .click({ position: { x: 1, y: 10 } })
  await page.keyboard.press("ControlOrMeta+v")
  await expect(blanks).toHaveCount(2)
  await blanks.first().click()
  await expect(answer).toHaveValue("24")
  await answer.fill("25")
  await page.getByRole("button", { name: "保存空位", exact: true }).click()
  const id = await blanks.first().getAttribute("data-blank-id")
  expect(id).not.toBe("area")
  await page.keyboard.press("ControlOrMeta+x")
  await expect(blanks).toHaveCount(1)
  await body.locator("p").last().click()
  await page.keyboard.press("ControlOrMeta+v")
  await expect(blanks).toHaveCount(2)
  await body.locator(`[data-blank-id="${id}"]`).click()
  await expect(answer).toHaveValue("25")
})
test("公式可回改，资源通过版本 ID 显示，JSON 往返保留图注", async ({
  page,
}) => {
  await page.locator(".tiptap-mathematics-render").first().click()
  await page.getByRole("button", { name: "切换到 LaTeX 源码" }).click()
  await page.getByLabel("LaTeX 源码").fill("S=24")
  await page.getByRole("button", { name: "确定", exact: true }).click()
  await expect(page.locator("[data-testid=json]")).toContainText("S=24")
  await page.getByLabel("插入内容").selectOption("figure")
  const choosing = page.waitForEvent("filechooser")
  await page.getByRole("button", { name: "选择文件" }).click()
  const chooser = await choosing
  await chooser.setFiles({
    name: "测量图.svg",
    mimeType: "image/svg+xml",
    buffer: Buffer.from(
      '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><circle cx="10" cy="10" r="5"/></svg>'
    ),
  })
  await page.getByLabel("替代文字").fill("测量示意图")
  await page.getByRole("button", { name: "确定", exact: true }).click()
  await expect(page.getByAltText("测量示意图")).toBeVisible()
  await page.locator("figcaption").click()
  await page.keyboard.type("Figure A")
  const json = JSON.parse(
    (await page.locator("[data-testid=json]").textContent())!
  )
  expect(JSON.stringify(json)).not.toContain("blob:")
  expect(JSON.stringify(json)).toContain("Figure A")
  await load(page, json.doc)
  await expect(page.getByAltText("测量示意图")).toBeVisible()
})

test("跨空位应用文字样式，并回填媒体和组合标记", async ({ page }) => {
  const paragraph = {
    type: "paragraph",
    content: [
      { type: "text", text: "左" },
      { type: "blank", attrs: { id: "constructor" } },
      { type: "text", text: "右" },
    ],
  }
  await load(page, { type: "doc", content: [paragraph] })
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body.locator("p").click({ position: { x: 1, y: 8 } })
  await page.keyboard.press("ControlOrMeta+a")
  await page.getByRole("button", { name: "加粗", exact: true }).click()
  await expect(body.locator("strong")).toHaveCount(2)
  await expect(page.getByRole("alert")).toHaveCount(0)
  await page.getByRole("button", { name: "预览", exact: true }).click()
  await page.getByRole("textbox", { name: "空 1", exact: true }).fill("1")
  await expect(page.getByText("已填写 1 / 1 空")).toBeVisible()
  await page.getByRole("button", { name: "返回编辑" }).click()
  const content = [
    {
      type: "paragraph",
      content: [
        {
          type: "text",
          text: "重点",
          marks: [
            { type: "textStyle", attrs: { color: "#17468C" } },
            { type: "highlight", attrs: { color: "#FFF2A8" } },
            { type: "italic" },
          ],
        },
        { type: "inlineImage", attrs: { assetId: "meter", alt: "仪表标记" } },
      ],
    },
    ...["audio", "video", "attachment"].map((type) => ({
      type,
      attrs: { assetId: type, label: type + " 示例" },
    })),
  ]
  await load(page, { type: "doc", content })
  await expect(body.locator("mark")).toHaveText("重点")
  await expect(body.getByText("仪表标记")).toBeVisible()
  await expect(body.getByText("attachment 示例")).toBeVisible()
})

test("行内公式在句中插入、回改和切换显示方式", async ({ page }) => {
  await load(page, {
    type: "doc",
    content: [{ type: "paragraph", content: [{ type: "text", text: "左右" }] }],
  })
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body.locator("p").click({ position: { x: 1, y: 8 } })
  await page.keyboard.press("ArrowRight")
  await page.getByRole("button", { name: "公式", exact: true }).click()
  const dialog = page.getByRole("dialog", { name: "插入公式" })
  await expect(dialog.getByRole("radio", { name: "行内公式" })).toBeChecked()
  await dialog.getByRole("button", { name: "切换到 LaTeX 源码" }).click()
  await expect(dialog.getByLabel("LaTeX 源码")).toBeFocused()
  await dialog.getByLabel("LaTeX 源码").fill("\\frac{")
  await dialog.getByRole("button", { name: "确定" }).click()
  await expect(dialog.getByRole("alert")).toContainText("无法解析")
  await dialog.getByLabel("LaTeX 源码").fill("a+b")
  await expect(dialog.locator(".katex")).toBeVisible()
  await dialog.getByRole("button", { name: "确定" }).click()
  const json = () =>
    page
      .getByTestId("json")
      .textContent()
      .then((s) => JSON.parse(s!).doc)
  expect((await json()).content[0].content).toEqual([
    { type: "text", text: "左" },
    { type: "inlineMath", attrs: { latex: "a+b" } },
    { type: "text", text: "右" },
  ])
  await body.locator('[data-type="inline-math"]').click()
  const edit = page.getByRole("dialog", { name: "编辑公式" })
  await edit.getByRole("radio", { name: "独立公式" }).check()
  await edit.getByRole("button", { name: "确定" }).click()
  expect((await json()).content.map((n: { type: string }) => n.type)).toEqual([
    "paragraph",
    "blockMath",
    "paragraph",
  ])
  await body.locator('[data-type="block-math"]').click()
  await edit.getByRole("radio", { name: "行内公式" }).check()
  await edit.getByRole("button", { name: "确定" }).click()
  await expect(body.locator('p [data-type="inline-math"]')).toHaveCount(1)
})
test("取消选词设空和编辑已有答案时保留原值，移动端弹窗不溢出", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 740 })
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body
    .locator("p")
    .first()
    .click({ position: { x: 1, y: 8 } })
  await page.keyboard.press("Shift+ArrowRight")
  await page.getByRole("button", { name: "设为空位" }).click()
  const dialog = page.getByRole("dialog")
  await expect(dialog.getByLabel("标准答案")).toBeFocused()
  await expect(dialog.getByLabel("其他可接受答案")).toBeVisible()
  await dialog.getByLabel("标准答案").fill("临时答案")
  expect(
    await dialog.evaluate(
      (el) =>
        el.scrollWidth <= el.clientWidth &&
        el.getBoundingClientRect().width <= innerWidth
    )
  ).toBe(true)
  await page.keyboard.press("Escape")
  await expect(dialog).toHaveCount(0)
  expect(await page.evaluate(() => getSelection()?.toString())).toBe("一")
  await expect(body.locator("[data-blank-id]")).toHaveCount(1)
  await body.getByRole("button", { name: "空 1" }).click()
  await dialog.getByLabel("标准答案").fill("新值")
  await dialog.getByRole("button", { name: "取消" }).click()
  await page.keyboard.press("Enter")
  await expect(dialog.getByLabel("标准答案")).toHaveValue("24")
  await expect(dialog.getByLabel("其他可接受答案")).toHaveValue("二十四")
})

test("两种模式在桌面和手机共用固定位置的切换与全屏按钮", async ({ page }) => {
  for (const width of [1200, 360]) {
    await page.setViewportSize({ width, height: 720 })
    const toggle = page.getByRole("button", { name: "预览", exact: true })
    const full = page.getByRole("button", { name: "全屏", exact: true })
    const initial = await toggle.boundingBox()
    const initialFull = await full.boundingBox()
    expect(initialFull!.x).toBeGreaterThan(initial!.x)
    await toggle.click()
    const edit = page.getByRole("button", { name: "返回编辑" })
    expect(await edit.boundingBox()).toEqual(initial)
    expect(await full.boundingBox()).toEqual(initialFull)
    await full.click()
    const shell = page.locator(".qe-shell")
    await expect(shell).toHaveAttribute("data-fullscreen", "true")
    const bounds = await shell.boundingBox()
    expect(bounds).toMatchObject({ x: 0, y: 0, width, height: 720 })
    await edit.click()
    await page.getByRole("button", { name: "公式", exact: true }).click()
    await page.keyboard.press("Escape")
    await expect(page.getByRole("dialog")).toHaveCount(0)
    await expect(shell).toHaveAttribute("data-fullscreen", "true")
    await page.keyboard.press("Escape")
    await expect(shell).not.toHaveAttribute("data-fullscreen", "true")
    expect(await toggle.boundingBox()).toEqual(initial)
  }
})

test("空位宽度逐空保存，旧题使用默认宽度，试填与回填使用同一宽度", async ({
  page,
}) => {
  await load(page, {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [
          { type: "blank", attrs: { id: "short" } },
          { type: "text", text: " 和 " },
          { type: "blank", attrs: { id: "long" } },
        ],
      },
    ],
  })
  const blanks = page.locator(".qe-prose button[data-blank-id]")
  await blanks.last().click()
  const dialog = page.getByRole("dialog")
  const width = dialog.getByRole("spinbutton", { name: "填写宽度" })
  await expect(width).toHaveValue("10")
  await width.fill("81")
  await dialog.getByRole("button", { name: "保存空位" }).click()
  await expect(dialog.getByRole("alert")).toContainText("整数宽度")
  await width.fill("32")
  await dialog.getByRole("button", { name: "保存空位" }).click()
  const json = JSON.parse((await page.getByTestId("json").textContent())!)
  expect(json.schemaVersion).toBe(2)
  expect(json.doc.content[0].content[0].attrs).toEqual({ id: "short" })
  expect(json.doc.content[0].content[2].attrs).toEqual({
    id: "long",
    widthCh: 32,
  })
  const editWidth = (await blanks.last().boundingBox())!.width
  expect(editWidth).toBeGreaterThan(
    (await blanks.first().boundingBox())!.width * 2
  )
  await page.getByRole("button", { name: "预览", exact: true }).click()
  const fields = page.locator(".qe-preview input[data-blank-id]")
  expect((await fields.last().boundingBox())!.width).toBe(editWidth)
  await fields.first().fill("12345678901234567890")
  await page.getByRole("button", { name: "返回编辑" }).click()
  await load(page, { type: "doc", content: [{ type: "paragraph" }] })
  await load(page, json.doc, 1)
  await expect(page.getByRole("alert")).toContainText("不符合")
  await load(page, json.doc, 2)
  await blanks.last().click()
  await expect(width).toHaveValue("32")
  await width.fill("5")
  await dialog.getByRole("button", { name: "取消" }).click()
  await blanks.last().click()
  await expect(width).toHaveValue("32")
})

test("空位弹窗可用键盘录入多种答案并在题干中预览宽度", async ({ page }) => {
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body.getByRole("button", { name: "空 1" }).click()
  const dialog = page.getByRole("dialog")
  const answer = dialog.getByRole("textbox", { name: "标准答案" })
  const other = dialog.getByRole("textbox", { name: "其他可接受答案" })
  const width = dialog.getByRole("spinbutton", { name: "填写宽度" })
  const preview = dialog.getByRole("figure", { name: "空位预览" })
  await expect(preview).toContainText("展板的面积为")
  await expect(preview).toContainText("平方厘米")
  await answer.press("Enter")
  await expect(other).toBeFocused()
  await other.fill("二十四")
  await other.press("End")
  await other.press("Enter")
  await other.press("2")
  await other.press("4")
  await other.press("Tab")
  await expect(width).toBeFocused()
  const slot = preview.locator(".qe-blank")
  await expect(slot).toBeEmpty()
  const oldWidth = (await slot.boundingBox())!.width
  await width.fill("20")
  expect((await slot.boundingBox())!.width).toBeCloseTo(oldWidth * 2, 0)
  await width.press("ControlOrMeta+Enter")
  await expect(dialog).toHaveCount(0)
  await body.getByRole("button", { name: "空 1" }).click()
  await expect(other).toHaveValue("二十四\n24")
  await expect(width).toHaveValue("20")
})

test("可视化分式可填写、保存和回改，取消保留旧公式", async ({ page }) => {
  await load(page, { type: "doc", content: [{ type: "paragraph" }] })
  await page.getByRole("button", { name: "公式", exact: true }).click()
  const dialog = page.getByRole("dialog")
  await dialog.getByRole("button", { name: "分式", exact: true }).click()
  await dialog.getByRole("button", { name: "确定", exact: true }).click()
  await expect(dialog.getByRole("alert")).toContainText("填完")
  await expect(dialog.locator("math-field")).toBeFocused()
  await page.keyboard.type("1")
  await page.keyboard.press("ArrowRight")
  await page.keyboard.type("2")
  await page.keyboard.press("ControlOrMeta+Enter")
  await expect(dialog).toHaveCount(0)
  const math = page.locator('.qe-prose [data-type="inline-math"]')
  await expect(math.locator("mfrac")).toHaveCount(1)
  const before = await page.getByTestId("json").textContent()
  await math.click()
  await expect(dialog.locator("math-field")).toBeFocused()
  await dialog.getByRole("button", { name: "根号", exact: true }).click()
  await page.keyboard.press("Escape")
  await expect(dialog).toHaveCount(0)
  expect(await page.getByTestId("json").textContent()).toBe(before)
})

test("窄屏数学键盘在弹窗内输入并与源码互通", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 640 })
  await page.getByRole("button", { name: "公式", exact: true }).click()
  const dialog = page.getByRole("dialog")
  const field = dialog.locator("math-field")
  await field.locator('[part="virtual-keyboard-toggle"]').click()
  const keys = dialog.locator(".ML__keyboard.is-visible")
  await keys.locator('.MLK__keycap[aria-label="7"]:visible').click()
  await dialog.getByRole("button", { name: "切换到 LaTeX 源码" }).click()
  const source = dialog.getByLabel("LaTeX 源码", { exact: true })
  await expect(source).toHaveValue("7")
  await source.fill("x^2")
  await dialog.getByRole("button", { name: "切换到可视化编辑" }).click()
  await expect(field).toBeFocused()
  await dialog.getByRole("button", { name: "确定" }).click()
  await expect(page.getByTestId("json")).toContainText('"latex": "x^2"')
})

test("回改旧公式时保留原始 LaTeX 写法", async ({ page }) => {
  const latex = String.raw`\frac{a}{b} + x^{2}`
  await load(page, {
    type: "doc",
    content: [{ type: "blockMath", attrs: { latex } }],
  })
  await page.locator('.qe-prose [data-type="block-math"]').click()
  const dialog = page.getByRole("dialog")
  await expect(dialog.locator("math-field")).toBeFocused()
  await dialog.getByRole("button", { name: "切换到 LaTeX 源码" }).click()
  await expect(dialog.getByLabel("LaTeX 源码")).toHaveValue(latex)
  await dialog.getByRole("button", { name: "切换到可视化编辑" }).click()
  await expect(dialog.locator("math-field")).toBeFocused()
  await dialog.getByRole("button", { name: "确定", exact: true }).click()
  const saved = JSON.parse((await page.getByTestId("json").textContent())!)
  expect(saved.doc.content[0].attrs.latex).toBe(latex)
})

test("简单模式保留换行和文档，富文本使用完整编辑器", async ({ page }) => {
  await page.goto("/?mode=simple")
  const body = page.getByRole("textbox", { name: "试题正文" })
  await body.fill("甲\n\n乙")
  const json = page.getByTestId("json")
  const original = await json.textContent()
  await page.getByRole("button", { name: "展开编辑" }).click()
  await expect(body).toBeFocused()
  await expect(body.locator("p")).toHaveCount(3)
  await page.getByRole("button", { name: "收起编辑" }).click()
  await expect(body).toBeFocused()
  await expect(body).toHaveValue("甲\n\n乙")
  expect(await json.textContent()).toBe(original)
  await load(page, {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [{ type: "text", marks: [{ type: "bold" }], text: "甲" }],
      },
    ],
  })
  await expect(body.locator("strong")).toHaveText("甲")
  await expect(page.getByRole("button", { name: "收起编辑" })).toHaveCount(0)
})

test("模式切换位于编辑框内，窄屏长文本留出按钮空间", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 740 })
  await page.goto("/?mode=simple")
  const simple = page.locator(".qe-simple")
  const body = simple.getByRole("textbox")
  await body.fill("这是一条较长的选项内容。".repeat(16))
  const expand = simple
    .getByRole("toolbar")
    .getByRole("button", { name: "展开编辑" })
  const inputRect = (await body.boundingBox())!
  const expandRect = (await expand.boundingBox())!
  const simpleRect = (await simple.boundingBox())!
  expect(expandRect.y).toBe(inputRect.y)
  expect(inputRect.x + inputRect.width).toBeLessThanOrEqual(expandRect.x)
  expect(expandRect.x + expandRect.width).toBeLessThan(
    simpleRect.x + simpleRect.width
  )
  await body.press("Tab")
  await expect(expand).toBeFocused()
  await expand.press("Enter")
  const normal = page.locator(".qe-normal")
  const collapse = normal.getByRole("toolbar").getByRole("button").last()
  await expect(collapse).toHaveAccessibleName("收起编辑")
  await collapse.press("Enter")
  await expect(body).toBeFocused()
})

test("高分式和短根式在编辑和预览时完整显示，无需滚动", async ({ page }) => {
  const latex = String.raw`\sqrt[6]{8^5}\div\sqrt{8}\times\sqrt[3]{8}\div\left(\dfrac{1}{8}\right)^0`
  await load(page, {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [
          { type: "inlineMath", attrs: { latex } },
          { type: "inlineMath", attrs: { latex: "\\sqrt{2}" } },
        ],
      },
      { type: "blockMath", attrs: { latex: "\\dfrac{1}{8}" } },
    ],
  })
  for (const name of ["试题正文", "试题预览"]) {
    if (name === "试题预览")
      await page.getByRole("button", { name: "预览", exact: true }).click()
    const formulas = page
      .getByRole("textbox", { name })
      .locator('[data-type="inline-math"] > .katex, [data-type="block-math"]')
    await expect(formulas).toHaveCount(3)
    await page.evaluate(() => document.fonts.ready)
    expect(
      await formulas.evaluateAll((nodes) =>
        nodes.every(
          (node) =>
            node.scrollHeight === node.clientHeight &&
            node.scrollWidth === node.clientWidth
        )
      )
    ).toBe(true)
  }
})

test("混排的行内公式和独立长公式在编辑和试读时分别排版", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 850 })
  const latex = Array.from({ length: 16 }, (_, i) => "x_{" + i + "}").join("+")
  await load(page, {
    type: "doc",
    content: [
      {
        type: "paragraph",
        content: [
          { type: "text", text: "如图，取" },
          { type: "inlineMath", attrs: { latex: "\\pi\\approx3.14" } },
        ],
      },
      { type: "blockMath", attrs: { latex } },
      { type: "paragraph", content: [{ type: "text", text: "计算结果。" }] },
    ],
  })
  for (const name of ["试题正文", "试题预览"]) {
    if (name === "试题预览")
      await page.getByRole("button", { name: "预览", exact: true }).click()
    const root = page.getByRole("textbox", { name })
    const block = root.locator('[data-type="block-math"]')
    await expect(
      root.locator('[data-type="inline-math"] .katex-display')
    ).toHaveCount(0)
    await expect(root.locator('[data-type="inline-math"] .katex')).toHaveCount(
      1
    )
    await expect(block.locator(".katex-display")).toHaveCount(1)
    await expect(block).toHaveCSS("overflow-x", "auto")
    expect(await block.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(
      true
    )
    expect(
      await root.evaluate((el) => el.scrollWidth <= el.clientWidth + 1)
    ).toBe(true)
  }
})

test("窄屏连线题保留两列，推导、表格和图注能在编辑与预览中显示", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 850 })
  const paragraph = (text: string) => ({
    type: "paragraph",
    content: [{ type: "text", text }],
  })
  const latex = "\\begin{aligned}a&=b+c\\\\&=d\\end{aligned}"
  await load(page, {
    type: "doc",
    content: [
      {
        type: "columns",
        attrs: { ratios: [1, 1] },
        content: [
          { type: "column", content: [paragraph("甲 ●"), paragraph("乙 ●")] },
          { type: "column", content: [paragraph("● A"), paragraph("● B")] },
        ],
      },
      { type: "blockMath", attrs: { latex } },
      {
        type: "table",
        content: [
          {
            type: "tableRow",
            content: [
              { type: "tableHeader", content: [paragraph("项目")] },
              { type: "tableCell", content: [paragraph("数值")] },
            ],
          },
        ],
      },
      {
        type: "figure",
        attrs: { assetId: "meter", alt: "仪表", align: "center", widthPct: 60 },
        content: [
          { type: "caption", content: [{ type: "text", text: "图 1" }] },
        ],
      },
    ],
  })
  for (const name of ["试题正文", "试题预览"]) {
    if (name === "试题预览")
      await page.getByRole("button", { name: "预览", exact: true }).click()
    const root = page.getByRole("textbox", { name })
    const columns = root.locator("[data-q-node=column]")
    await expect(columns).toHaveCount(2)
    const [left, right] = await columns.evaluateAll((nodes) =>
      nodes.map((el) => el.getBoundingClientRect())
    )
    expect(left.top).toEqual(right.top)
    expect(left.right).toBeLessThan(right.left)
    await expect(root.locator(".katex-display")).toHaveCount(1)
    await expect(root.locator("table th")).toHaveText("项目")
    await expect(root.locator("figure figcaption")).toHaveText("图 1")
    expect(
      await root.evaluate((el) => el.scrollWidth <= el.clientWidth + 1)
    ).toBe(true)
  }
})

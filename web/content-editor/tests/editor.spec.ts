import {
  expect,
  test,
  type Page,
  type Locator,
  type JSHandle,
} from "@playwright/test"
import { mkdir } from "node:fs/promises"
import { join } from "node:path"

const raw = (page: Page) => page.getByTestId("output")
const richText = (page: Page) =>
  page.getByRole("textbox", { name: "富文本正文" })
const image = {
  name: "sample.png",
  mimeType: "image/png",
  buffer: Buffer.from(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+ip1sAAAAASUVORK5CYII=",
    "base64"
  ),
}

async function screenshot(page: Page, filename: string) {
  const directory = process.env.CONTENT_EDITOR_SCREENSHOTS
  if (!directory) return
  await mkdir(directory, { recursive: true })
  await page.screenshot({
    path: join(directory, filename),
    animations: "disabled",
    fullPage: true,
  })
}

test.beforeEach(async ({ page }) => {
  await page.goto("/")
  await expect(richText(page)).toBeVisible()
})

test("富文本工具栏、撤销重做、链接和仅预览", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("完成信息安全培训")
  await editor.press("ControlOrMeta+a")
  await page
    .getByRole("group", { name: "文字格式" })
    .getByRole("button", { name: "加粗", exact: true })
    .click()
  await expect(raw(page)).toContainText("<strong>完成信息安全培训</strong>")
  await page
    .getByRole("group", { name: "选区格式" })
    .getByRole("button", { name: "下划线", exact: true })
    .click()
  await expect(editor.locator("u")).toHaveText("完成信息安全培训")
  await page.getByRole("button", { name: "撤销", exact: true }).click()
  await expect(editor.locator("u")).toHaveCount(0)
  await page.getByRole("button", { name: "重做", exact: true }).click()
  await expect(editor.locator("u")).toHaveText("完成信息安全培训")
  await editor.press("ControlOrMeta+a")
  await page
    .getByRole("group", { name: "文字格式" })
    .getByRole("button", { name: "链接", exact: true })
    .click()
  await page.getByLabel("链接地址").fill("https://example.com/training")
  await page.getByRole("button", { name: "确定" }).click()
  await expect(editor.locator("a")).toHaveAttribute(
    "href",
    "https://example.com/training"
  )
  const preview = page.getByRole("button", { name: "仅预览" })
  const beforePreview = await raw(page).textContent()
  await preview.click()
  await expect(editor).toHaveCount(0)
  await expect(
    page.getByRole("group", { name: "编辑工具" }).getByRole("button")
  ).toHaveCount(2)
  await expect(
    page.getByRole("link", { name: "完成信息安全培训" })
  ).toBeVisible()
  await screenshot(page, "04-rich-text-preview.png")
  await page.getByRole("button", { name: "返回编辑" }).click()
  await expect(editor).toBeVisible()
  await expect(raw(page)).toHaveText(beforePreview!)
  await expect(page.getByRole("button", { name: "段落样式" })).toBeEnabled()
})

test("全屏可退出并保留内容", async ({ page }) => {
  const wrapper = page.locator(".content-editor")
  const paragraph = richText(page).locator("p").first()
  const embeddedWidth = (await paragraph.boundingBox())!.width
  const fullscreen = page.getByRole("button", { name: "全屏", exact: true })
  await fullscreen.click()
  await expect(wrapper).toHaveAttribute("data-fullscreen", "true")
  expect((await paragraph.boundingBox())!.width).toBeGreaterThan(embeddedWidth)
  await expect(page.locator("body")).toHaveCSS("overflow", "hidden")
  await richText(page).press("Escape")
  await expect(wrapper).not.toHaveAttribute("data-fullscreen", "true")
  await expect(page.locator("body")).not.toHaveCSS("overflow", "hidden")

  await page.getByText("设置", { exact: true }).click()
  await page.getByLabel("主题").selectOption("dark")
  await page.getByText("设置", { exact: true }).click()
  await fullscreen.click()
  await expect(richText(page).locator("h1")).toHaveText("街区声音观察手记")
  await expect(wrapper).toHaveAttribute("data-theme", "dark")
  await screenshot(page, "02-fullscreen-dark.png")
  await page.getByRole("button", { name: "退出全屏" }).click()
  await expect(wrapper).not.toHaveAttribute("data-fullscreen", "true")
  await expect(raw(page)).toContainText("<h1>街区声音观察手记</h1>")
})

test("只读和恢复编辑", async ({ page }) => {
  const initial = await raw(page).textContent()
  await page.getByText("设置", { exact: true }).click()
  await page.getByLabel("只读").check()
  await expect(richText(page)).toHaveAttribute("contenteditable", "false")
  await expect(richText(page).locator("h1")).toHaveText("街区声音观察手记")
  await expect(
    page.getByRole("button", { name: "加粗", exact: true })
  ).toHaveCount(0)
  await expect(raw(page)).toHaveText(initial!)
  await page.getByLabel("只读").uncheck()
  await expect(richText(page)).toHaveAttribute("contenteditable", "true")
  await expect(raw(page)).toHaveText(initial!)
  await richText(page).fill("实际修改")
  await expect(raw(page)).toContainText("实际修改")
})

test("富文本图片上传、失败反馈和恢复", async ({ page }) => {
  const upload = page.locator(".content-editor-html input[type=file]")
  // 课程编辑器所在的 Ant Design 表单会将原生文件控件设为 block。
  await page.locator(".demo").evaluate((demo) => demo.classList.add("ant-form"))
  await page.addStyleTag({
    content: '.ant-form input[type="file"] { display: block }',
  })
  await expect(upload).toBeHidden()
  await page.getByText("设置", { exact: true }).click()
  await page.getByLabel("模拟上传失败").check()
  await upload.setInputFiles(image)
  await expect(page.getByRole("alert")).toHaveText("图片上传失败")
  await expect(richText(page).locator("img")).toHaveCount(0)
  await page.getByLabel("模拟上传失败").uncheck()
  const chooser = page.waitForEvent("filechooser")
  await page.getByRole("button", { name: "上传图片" }).click()
  await (await chooser).setFiles(image)
  await expect(richText(page).getByAltText("sample.png")).toHaveAttribute(
    "src",
    /^data:image\/png/
  )
  await expect(raw(page)).toContainText('alt="sample.png"')
  await expect(page.getByRole("alert")).toHaveCount(0)
})

test("空白富文本正文铺满面板，点击右下角即可输入", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("")
  await page.getByRole("button", { name: "恢复示例" }).focus()
  const frame = page.locator(".content-editor-html")
  const idleBorder = await frame.evaluate(
    (element) => getComputedStyle(element).borderColor
  )
  const body = page.locator(".content-editor-html-body")
  const bounds = (await body.boundingBox())!
  await body.click({ position: { x: bounds.width - 8, y: bounds.height - 8 } })
  await expect(editor).toBeFocused()
  await expect(editor).toHaveCSS("outline-style", "none")
  await expect(frame).toHaveCSS("border-color", idleBorder)
  await page.keyboard.insertText("新章节正文")
  await expect(raw(page)).toContainText("新章节正文")
})

test("390 像素窄屏富文本和页面滚动", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.getByText("设置", { exact: true }).click()
  await page.getByLabel("页面滚动").check()
  await expect(page.locator(".content-editor")).toHaveAttribute(
    "data-scroll",
    "document"
  )
  await expect(richText(page).locator("h1")).toHaveText("街区声音观察手记")
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(
    390
  )
  await screenshot(page, "03-mobile.png")
  await richText(page).fill(
    Array.from({ length: 80 }, (_, index) => `第 ${index + 1} 行`).join("\n")
  )
  await expect(raw(page)).toContainText("第 80 行")
  expect(
    await page.evaluate(() => document.documentElement.scrollHeight)
  ).toBeGreaterThan(844)
})

test("标记字符按原文保存", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("")
  await editor.pressSequentially("# title **plain** ")
  await expect(raw(page)).toHaveText("<p># title **plain** </p>")
  await page.getByRole("button", { name: "恢复示例" }).click()
  await expect(editor.locator("h1")).toHaveText("街区声音观察手记")
})

test("长正文可以滚到底部，滚动区域裁切在圆角内", async ({ page }) => {
  const editor = richText(page)
  await editor.fill(
    Array.from({ length: 80 }, (_, i) => `第 ${i + 1} 行`).join("\n")
  )
  const body = page.locator(".content-editor-html-body")
  await body.evaluate((element) => {
    element.scrollTop = element.scrollHeight
  })
  expect(await body.evaluate((element) => element.scrollTop)).toBeGreaterThan(0)
  const frame = page.locator(".content-editor-html")
  await frame.scrollIntoViewIfNeeded()
  const cornerIsClipped = await frame.evaluate((element) => {
    const { right, bottom } = element.getBoundingClientRect()
    return !element.contains(
      document.elementFromPoint(right - 1.5, bottom - 1.5)
    )
  })
  expect(cornerIsClipped).toBe(true)
})

test("空段插入、中文选词、键盘筛选和取消", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("")
  await editor.pressSequentially("/")
  await expect(
    page
      .getByRole("group", { name: "编辑菜单" })
      .getByRole("button", { name: "引用", exact: true })
  ).toBeVisible()
  await editor.evaluate((el) =>
    el.dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "Enter",
        isComposing: true,
        bubbles: true,
        cancelable: true,
      })
    )
  )
  await expect(editor.locator("blockquote")).toHaveCount(0)
  await page.keyboard.insertText("引用")
  await expect(page.locator(".ce-choice")).toHaveCount(1)
  await editor.press("Enter")
  await expect(editor.locator("blockquote")).toBeVisible()
  await page.keyboard.insertText("实地记录")
  await expect(editor.locator("blockquote")).toHaveText("实地记录")
  await editor.fill("/")
  await editor.press("Escape")
  await expect(page.locator(".ce-choice")).toHaveCount(0)
  await expect(editor).toHaveText("/")
  await editor.fill("https://example.com/")
  await expect(page.locator(".ce-choice")).toHaveCount(0)
  await page.getByRole("button", { name: "段落样式", exact: true }).click()
  await page.keyboard.press("ArrowDown")
  await page.keyboard.press("ArrowDown")
  await page.keyboard.press("Enter")
  await expect(editor.locator("h2")).toHaveText("https://example.com/")
})

test("链接就地创建、取消、修改和移除", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("外部资料")
  await editor.press("ControlOrMeta+a")
  await editor.press("ControlOrMeta+k")
  await page.getByLabel("链接地址").fill("https://example.com")
  await page.getByLabel("显示文字").fill("阅读资料")
  await page.getByLabel("链接地址").press("Enter")
  await expect(editor.locator("a")).toHaveText("阅读资料")
  await editor.locator("a").click()
  await editor.press("ControlOrMeta+k")
  await expect(page.getByLabel("链接地址")).toHaveValue("https://example.com")
  await page.getByLabel("链接地址").press("Escape")
  await expect(page.getByRole("dialog", { name: "编辑链接" })).toHaveCount(0)
  await expect(editor).toBeFocused()
  await editor.press("ControlOrMeta+k")
  await page.getByLabel("链接地址").fill("https://example.org")
  await page.getByLabel("链接地址").press("Enter")
  await expect(editor.locator("a")).toHaveAttribute(
    "href",
    "https://example.org"
  )
  await editor.press("ControlOrMeta+k")
  await page.getByRole("button", { name: "移除链接" }).click()
  await expect(editor.locator("a")).toHaveCount(0)
})

test("窄容器单行工具和统一版心", async ({ page }) => {
  const editor = richText(page)
  const width = await editor.evaluate(
    (e) => getComputedStyle(e).paddingInlineStart
  )
  expect(parseFloat(width)).toBeLessThanOrEqual(40)
  await page.getByRole("button", { name: "仅预览" }).click()
  await expect(page.locator(".content-editor-prose")).toHaveCSS(
    "padding-inline-start",
    width
  )
  await page.getByRole("button", { name: "返回编辑" }).click()
  await page
    .locator(".content-editor")
    .evaluate((el) => (el.style.width = "320px"))
  const bar = page.getByRole("group", { name: "编辑工具" })
  expect(await bar.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(
    true
  )
  expect(
    await bar.evaluate(
      (el) =>
        new Set(
          [...el.querySelectorAll("button")]
            .filter((b) => b.offsetWidth)
            .map((b) => b.offsetTop)
        ).size
    )
  ).toBe(1)
  const paragraphTools = bar.getByRole("group", { name: "段落格式" })
  await expect(paragraphTools).toHaveCSS("display", "none", { pseudo: "before" })
  const textTools = bar.getByRole("group", { name: "文字格式" })
  await expect(textTools).toHaveCSS("display", "block", { pseudo: "before" })
  await expect(textTools).toHaveCSS("height", "14px", { pseudo: "before" })
  await expect(bar.getByRole("button", { name: "加粗" })).toBeVisible()
  await expect(bar.getByRole("button", { name: "有序列表" })).toHaveCount(0)
  await page.getByRole("button", { name: "更多格式" }).click()
  await expect(page.getByRole("button", { name: "有序列表" })).toBeVisible()
  await expect(page.getByRole("button", { name: "撤销" })).toBeVisible()
})

test("桌面工具栏直接操作常用段落格式", async ({ page }) => {
  const bar = page.getByRole("group", { name: "编辑工具" })
  await expect(
    bar.getByRole("button", { name: "插入", exact: true })
  ).toHaveCount(0)
  const blocks = bar.getByRole("group", { name: "段落格式" })
  const editor = richText(page)
  await editor.fill("准备记录")
  for (const [label, tag] of [
    ["无序列表", "ul"],
    ["有序列表", "ol"],
    ["引用", "blockquote"],
  ]) {
    async function trigger() {
      if (tag !== "blockquote") {
        await blocks.getByRole("button", { name: "列表样式" }).click()
        return page
          .getByRole("group", { name: "编辑菜单" })
          .getByRole("button", { name: label })
      }
      return blocks.getByRole("button", { name: label })
    }
    await (await trigger()).click()
    await expect(editor.locator(tag)).toContainText("准备记录")
    const active = await trigger()
    await expect(active).toHaveAttribute("aria-pressed", "true")
    await active.click()
    await expect(editor.locator(tag)).toHaveCount(0)
  }
})

test("滚动条出现和消失时正文宽度与折行稳定", async ({ page }) => {
  const editor = richText(page)
  const body = page.locator(".content-editor-html-body")
  await page.addStyleTag({
    content:
      ".content-editor{width:535px}.content-editor-html-body::-webkit-scrollbar{width:18px}",
  })
  const line = "在同一个位置停留三分钟，听清周围的声音。".repeat(3)
  const layout = () =>
    body.evaluate((el) => {
      const range = document.createRange()
      range.selectNodeContents(
        el.querySelector(".content-editor-prose > :first-child")!
      )
      return {
        width: el.clientWidth,
        lines: Array.from(range.getClientRects(), (r) => [r.x, r.width]),
      }
    })
  await editor.fill(line)
  expect(await body.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(
    false
  )
  const before = await layout()
  await editor.fill([line, ...Array(44).fill("追加一段文字")].join("\n"))
  expect(await body.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(
    true
  )
  expect(await layout()).toEqual(before)
  await editor.fill(line)
  expect(await body.evaluate((el) => el.scrollHeight > el.clientHeight)).toBe(
    false
  )
  expect(await layout()).toEqual(before)
})

test("桌面高亮、上下标和对齐可以编辑并预览", async ({ page }) => {
  const editor = richText(page)
  const bar = page.getByRole("group", { name: "编辑工具" })
  await editor.fill("参考资料")
  await editor.press("ControlOrMeta+a")
  const format = bar.getByRole("group", { name: "文字格式" })
  for (const [label, tag] of [
    ["删除线", "s"],
    ["行内代码", "code"],
    ["高亮", "mark"],
  ]) {
    const btn = format.getByRole("button", { name: label, exact: true })
    await btn.click()
    await expect(editor.locator(tag)).toHaveText("参考资料")
    await expect(btn).toHaveAttribute("aria-pressed", "true")
    if (tag !== "mark") await btn.click()
  }
  await bar.getByRole("button", { name: "上标", exact: true }).click()
  await expect(editor.locator("sup")).toHaveText("参考资料")
  await bar.getByRole("button", { name: "下标", exact: true }).click()
  await expect(editor.locator("sup")).toHaveCount(0)
  await expect(editor.locator("sub")).toHaveText("参考资料")
  for (const [label, value] of [
    ["居中对齐", "center"],
    ["右对齐", "right"],
    ["两端对齐", "justify"],
    ["左对齐", "left"],
  ]) {
    const btn = bar.getByRole("button", { name: label, exact: true })
    await btn.click()
    await expect(editor.locator(":scope > :first-child")).toHaveCSS(
      "text-align",
      value
    )
    await expect(btn).toHaveAttribute("aria-pressed", "true")
  }
  await bar.getByRole("button", { name: "居中对齐" }).click()
  await bar.getByRole("button", { name: "仅预览" }).click()
  const preview = page.locator(".content-editor-prose")
  await expect(preview.locator("mark")).toHaveText("参考资料")
  await expect(preview.locator("sub")).toHaveText("参考资料")
  await expect(preview.locator(":scope > :first-child")).toHaveCSS(
    "text-align",
    "center"
  )
  await bar.getByRole("button", { name: "返回编辑" }).click()
  await expect(editor.locator("sub")).toHaveText("参考资料")
})

async function imageTransfer(page: Page, names: string[]) {
  return page.evaluateHandle(async (names) => {
    const canvas = document.createElement("canvas")
    canvas.width = 240
    canvas.height = 120
    const ctx = canvas.getContext("2d")!
    ctx.fillStyle = "#46778c"
    ctx.fillRect(0, 0, 240, 120)
    const blob = await new Promise<Blob>((resolve) =>
      canvas.toBlob((b) => resolve(b!), "image/png")
    )
    const transfer = new DataTransfer()
    for (const name of names)
      transfer.items.add(new File([blob], name, { type: "image/png" }))
    return transfer
  }, names)
}

async function pasteImages(editor: Locator, transfer: JSHandle<DataTransfer>) {
  await editor.evaluate((el, clipboardData) => {
    el.dispatchEvent(
      new ClipboardEvent("paste", {
        clipboardData,
        bubbles: true,
        cancelable: true,
      })
    )
  }, transfer)
}

async function delayUpload(page: Page) {
  await page.evaluate(() => {
    const read = FileReader.prototype.readAsDataURL
    FileReader.prototype.readAsDataURL = function (blob) {
      window.addEventListener(
        "complete-test-upload",
        () => read.call(this, blob),
        { once: true }
      )
    }
  })
}

test("拖入多图后按落点和文件顺序插入，编辑期间保持光标", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("开始")
  await editor.press("End")
  await editor.press("Enter")
  await page.keyboard.insertText("结束")
  const first = editor.locator(":scope > :first-child")
  const coords = await first.boundingBox()
  await delayUpload(page)
  const transfer = await imageTransfer(page, ["第一张.png", "第二张.png"])
  await editor.dispatchEvent("drop", {
    dataTransfer: transfer,
    clientX: coords!.x + 1,
    clientY: coords!.y + coords!.height / 2,
  })
  await expect(editor.getByRole("status")).toHaveText("正在上传 2 张图片…")
  await expect(raw(page)).not.toContainText("正在上传")
  await editor.press("ControlOrMeta+End")
  await page.keyboard.insertText("，继续记录")
  await page.evaluate(() =>
    window.dispatchEvent(new Event("complete-test-upload"))
  )
  await expect(editor.locator("img")).toHaveCount(2)
  await expect(editor.locator("img").nth(0)).toHaveAttribute(
    "alt",
    "第一张.png"
  )
  await expect(editor.locator("img").nth(1)).toHaveAttribute(
    "alt",
    "第二张.png"
  )
  await expect(raw(page)).toHaveText(
    /第一张.png.*第二张.png.*开始.*结束，继续记录/
  )
  await page.keyboard.insertText("。")
  await expect(raw(page)).toContainText("结束，继续记录。")
})

test("粘贴截图后拖动四角等比缩放，支持撤销重做和预览", async ({ page }) => {
  const editor = richText(page)
  await editor.fill("图片")
  await editor.press("ControlOrMeta+End")
  await editor.press("Enter")
  const transfer = await imageTransfer(page, ["截图.png"])
  await pasteImages(editor, transfer)
  const img = editor.getByAltText("截图.png")
  await expect(img).toBeVisible()
  await img.click()
  await expect(editor.locator(".ce-resize-handle:visible")).toHaveCount(4)
  const before = await img.boundingBox()
  expect(before!.width).toBe(240)
  const handle = editor.getByRole("button", { name: "从右下角缩放图片" })
  const h = await handle.boundingBox()
  const x = h!.x + h!.width / 2,
    y = h!.y + h!.height / 2
  await page.mouse.move(x, y)
  await page.mouse.down()
  await page.mouse.move(x + 80, y + 40, { steps: 8 })
  await page.mouse.up()
  await expect(img).toHaveAttribute("width", "320")
  await expect(img).toHaveAttribute("height", "160")
  await page.getByRole("button", { name: "撤销", exact: true }).click()
  await expect(img).not.toHaveAttribute("width", /.+/)
  await expect(img).toHaveCSS("width", "240px")
  await page.getByRole("button", { name: "重做", exact: true }).click()
  await expect(img).toHaveCSS("width", "320px")
  await page.getByRole("button", { name: "仅预览" }).click()
  const preview = page.locator(".content-editor-prose img")
  await expect(preview).toHaveCSS("width", "320px")
  await expect(page.locator(".ce-resize-handle")).toHaveCount(0)
  await page.setViewportSize({ width: 320, height: 760 })
  const narrow = await preview.boundingBox()
  expect(narrow!.width).toBeLessThan(320)
  expect(Math.abs(narrow!.width / narrow!.height - 2)).toBeLessThan(0.02)
  await page.getByRole("button", { name: "返回编辑" }).click()
  await expect(editor.getByAltText("截图.png")).toHaveAttribute("width", "320")
})

test("粘贴图片上传失败时原选区保留，可以再次粘贴", async ({ page }) => {
  const editor = richText(page)
  await page.getByText("设置", { exact: true }).click()
  await page.getByLabel("模拟上传失败").check()
  await editor.fill("保留原文")
  await editor.press("ControlOrMeta+a")
  const transfer = await imageTransfer(page, ["重试.png"])
  await pasteImages(editor, transfer)
  await expect(page.getByRole("alert")).toHaveText("图片上传失败")
  await expect(editor).toHaveText("保留原文")
  await expect(editor.getByRole("status")).toHaveCount(0)
  await page.getByLabel("模拟上传失败").uncheck()
  await pasteImages(editor, transfer)
  await expect(editor.getByAltText("重试.png")).toBeVisible()
  await expect(raw(page)).not.toContainText("保留原文")
})

test("上传中打开预览，图片完成后仍能显示并继续编辑", async ({ page }) => {
  await delayUpload(page)
  const editor = richText(page)
  await editor.fill("配图")
  await editor.press("End")
  const transfer = await imageTransfer(page, ["预览.png"])
  await pasteImages(editor, transfer)
  await expect(editor.getByRole("status")).toBeVisible()
  await page.getByRole("button", { name: "仅预览" }).click()
  await page.evaluate(() =>
    window.dispatchEvent(new Event("complete-test-upload"))
  )
  await expect(page.getByAltText("预览.png")).toBeVisible()
  await page.getByRole("button", { name: "返回编辑" }).click()
  await expect(editor.getByAltText("预览.png")).toBeVisible()
})

# @learnify/question-editor

独立的 React / Tiptap 试题正文组件。直接读写 `{ schemaVersion, doc }`。包自带 v1/v2 校验文件，测试会对照[共享 Schema](../../shared/question/content/schema.json)检查其与服务端一致。

## 本地演示

在仓库根目录启动。demo 支持编辑矩形计算题、预览试填、选择本地媒体、查看与回填 JSON。

```sh
cd web
corepack pnpm install --frozen-lockfile
corepack pnpm --filter @learnify/question-editor dev
```

## 编辑正文

宿主 workspace 包声明依赖 `"@learnify/question-editor": "workspace:*"`。按题目 ID 挂载编辑器，切换题目时使用新 key，隔离撤销栈和答案草稿。

```tsx
"use client"

import { useState } from "react"
import {
  QuestionEditor, emptyContent, type BlankSettings,
} from "@learnify/question-editor"

export function QuestionForm() {
  const [value, setValue] = useState(emptyContent)
  const [settings, setSettings] = useState<BlankSettings>({})

  return <QuestionEditor value={value} blankSettings={settings}
    onChange={(next, answers) => {
      setValue(next)
      setSettings(answers)
    }} />
}
```

| 参数 | 用途 |
| --- | --- |
| value、onChange | 受控正文和变更回调。回调第二个参数是只含当前空位的答案配置。保存草稿时允许答案尚未填写。 |
| blankSettings | 管理端的标准答案和其他可接受答案。按空位 ID 关联，与正文分别保存。 |
| role、allowBlanks | role 可取 stem（默认）、option、material、explanation、answer。只有 stem 可包含空位；选择题题干可传 allowBlanks={false}。 |
| readOnly、ariaLabel | 展示只读正文，或给编辑区域设置表单的无障碍名称。 |
| pickAsset | 可选异步资源选择器，返回 {assetId, label} 或 null。assetId 由宿主分配并引用固定版本。 |
| resolveAsset | 将资源版本 ID 解析为当前可访问的地址。建议传稳定的函数。缺少资源时显示替代文字；demo 的本地文件只在当前页面会话内可用。 |

工具栏右侧固定提供预览切换和全屏，Esc 可退出全屏。空位弹窗支持设置 4–80 字符的显示宽度，默认 10；自定义宽度保存在 v2 正文中，原 v1 题目可直接加载。

工具栏的“公式”默认打开可视化编辑器。点选分式、根号、上下标、求和或积分后，在占位框直接填写；也可打开数学键盘选择符号。弹窗支持切换行内／独立显示和 LaTeX 源码模式。点击已有公式可继续编辑。

可视化输入使用按需加载的 [MathLive](https://mathlive.io/mathfield/)，字体随组件打包，虚拟键盘挂在当前弹窗内。Tiptap 的 `inlineMath`、`blockMath` 仍通过 `attrs.latex` 保存，提交前使用 KaTeX 校验，正文和只读预览沿用 KaTeX 排版。

点击“插入空位”或选中文字后点击“设为空位”，在弹窗里填写标准答案及其他可接受答案。选中的文字会带入标准答案。点击已有空位可重新设置，选中公式或空位后按 Enter 也可编辑。确认后应用更改；取消或按 Esc 回到原选区。插图等资源仍可双击编辑属性。

## 预览和填写

`QuestionPreview` 接受公开正文和资源解析器。传入受控的 responses、onResponsesChange 可在题干中填写；省略回调时空位只读。宿主负责将作答按题目保存。出题页的“预览”使用独立试填状态。

```tsx
<QuestionPreview value={value} resolveAsset={resolveAsset}
  responses={responses} onResponsesChange={setResponses} />
```

`contentError(value, allowBlanks?)` 校验原始对象，返回错误消息或 undefined。加载未知版本或无效结构会显示错误并保留宿主原值。正式考试的资源权限、答案配置完整性、评分和历史快照由业务服务端处理。

## 正文样例

把下面的 JSON 粘到演示页中，公式会排版，文本中的 HTML 标签会保留为普通文字。

```json
{
  "schemaVersion": 1,
  "doc": {
    "type": "doc",
    "content": [
      {
        "type": "paragraph",
        "content": [
          { "type": "text", "text": "已知 " },
          { "type": "inlineMath", "attrs": { "latex": "x=2" } },
          { "type": "text", "text": "，选项 <b>A</b> 是否正确？" }
        ]
      }
    ]
  }
}
```

## 验证

在 web 目录执行。浏览器测试需要安装 Playwright Chromium。

```sh
corepack pnpm --filter @learnify/question-editor build
corepack pnpm --filter @learnify/question-editor exec playwright install chromium
corepack pnpm --filter @learnify/question-editor test
```

选项等短内容可传入 `defaultMode="simple"`。普通段落默认使用一行起步的 textarea，支持换行和展开编辑。带格式的内容直接使用完整编辑器。两种模式共用 `value` 和 `onChange`，单独切换模式不会触发内容变更。可在本地 demo 的 `/?mode=simple` 体验。

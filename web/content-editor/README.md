# Content Editor

## 启动调试页

在 Learnify 的 `web/` 目录执行：

```sh
pnpm install --frozen-lockfile
pnpm --filter @learnify/content-editor dev
```

调试页支持浅色和深色主题、只读、页面滚动和上传失败模拟。调试页在本地读取图片，并同步展示组件输出的 HTML。

## 引用组件

```tsx
import { useState } from "react";
import { ContentEditor } from "@learnify/content-editor";

export function Example() {
  const [value, setValue] = useState("");

  return <ContentEditor value={value} onChange={setValue} />;
}
```

编辑值为 HTML 字符串。`theme` 控制主题，`height` 和 `scrollMode` 控制高度和滚动。将 `allowPreview` 设为 `false` 可隐藏工具栏的预览入口，默认显示。

`onUploadImage` 接收文件并返回图片 URL 和可选的替代文本、标题。选择文件、拖入本地图片和粘贴剪贴板图片都使用这个回调。点击正文中的图片后，拖动任意角点可等比缩放，尺寸会保存在 HTML 中。上传失败时可通过 `onError` 获取错误。

## 构建与功能测试

```sh
pnpm --filter @learnify/content-editor build
pnpm --filter @learnify/content-editor exec playwright install chromium
pnpm --filter @learnify/content-editor test
```

测试自动启动调试页。设置 `CONTENT_EDITOR_SCREENSHOTS` 为输出目录可生成测试截图。

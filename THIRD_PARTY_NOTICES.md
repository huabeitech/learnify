# 组件与许可说明

仓库根目录的 [AGPL-3.0-only](LICENSE) 适用于 Learnify 项目。另有许可的组件和资源保留其原有声明。

| 组件或资源 | 位置与许可 |
| --- | --- |
| 独立内容编辑器 | [web/content-editor，Apache-2.0](web/content-editor/LICENSE) |
| Tablecn 组件 | [web/components/data-grid/tablecn，MIT](web/components/data-grid/tablecn/LICENSE) |
| KaTeX 公式渲染、样式和字体 | [共享渲染脚本](shared/question/math/katex.min.js)与[服务端资源，MIT](server/internal/pkg/questioncontent/view/katex/LICENSE) |
| [scorm-again 3.9.2](https://github.com/jcputney/scorm-again) | [播放器运行时，MIT](server/internal/pkg/scorm/player/LICENSE) |
| 电子证书二维码、PDF 与 ZIP 导出 | [qrcode](web/features/certificates/licenses/qrcode.txt)、[pdf-lib](web/features/certificates/licenses/pdf-lib.txt)、[fflate](web/features/certificates/licenses/fflate.txt)，MIT |
| Noto Sans SC 字体 | [试卷导出字体，SIL OFL 1.1](server/internal/services/training/fonts/OFL.txt) |

官方 Agent 作为独立镜像提供，自有 shared 代码另行授权给官方 Agent 使用。公开仓库中 shared 的许可保持 AGPL-3.0-only。镜像内的二进制使用许可和 Go 依赖声明分别位于 `/app/LICENSE.txt` 和 `/app/licenses/`。

此表列出仓库中的独立许可和部分随附资源。Go 依赖见 [Server](server/go.mod)、[Shared](shared/go.mod)，前端依赖见 [pnpm 锁文件](web/pnpm-lock.yaml)。Web 构建会复制 PDF.js 的许可与资源。分发打包产物和容器镜像时，还需按实际包含的依赖、字体及系统工具核对许可与署名。

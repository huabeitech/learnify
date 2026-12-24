# 参与 Learnify

- 功能建议可开普通 Issue。请说明使用角色、当前步骤、遇到的困难和预期结果。涉及权限或数据模型的改动，建议先讨论方案。
- 功能异常请使用「问题反馈」模板。安全问题请按[安全策略](SECURITY.md)报告。
- 请使用虚构的课程、学员和题目。不要提交本地配置、令牌、数据库或真实培训资料。

## 开发和验证

按[开发与部署指南](deploy/README.md)准备环境。修改前阅读[技术规范](DEVELOPMENT.md)，涉及入口和权限时阅读[平台职责划分](DEVELOPMENT.md#平台职责划分)，涉及界面时阅读[设计规范](DESIGN.md)。

| 修改内容 | 建议在仓库根目录执行 |
| --- | --- |
| Go | `task fmt:go`、`task check:go`、`task test` |
| Web | `task fmt:web`、`task check:web`、`task build:web` |
| 试题编辑器 | 参照[编辑器说明](web/question-editor/README.md#验证)安装 Chromium 并运行浏览器测试 |

提交 PR 时说明问题、改动范围和验证结果。只提交与需求相关的改动，避免混入格式化噪声。请确认有权提交代码及素材，并同意按相应目录适用的许可贡献。新增第三方资源时请注明出处并保留许可文件。

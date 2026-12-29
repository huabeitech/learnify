# Learnify Web

从仓库根目录安装依赖并启动开发服务器。

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web dev
```

在 `web/` 目录使用 `pnpm dlx shadcn@latest add <组件名>` 添加组件。配置见 [components.json](components.json)。

访问 `http://localhost:3000/login` 登录。组织接口默认转发至 `http://127.0.0.1:8080`，可通过环境变量 `LEARNIFY_API_ORIGIN` 配置 API 服务地址。

## 培训流程回归

启动本地 Web 后，在仓库根目录执行以下命令。首次使用 Playwright 时需要安装 Chromium。自定义 Web 地址可设置 `LEARNIFY_WEB_URL`。

```sh
pnpm --dir web exec playwright install chromium
pnpm --dir web exec playwright test recovery.spec.ts
LEARNIFY_BROWSER_TEST=1 go -C server test -count=1 ./internal/http/integration -run '^TestBrowserTraining$'
```

第一组使用模拟响应验证断网重试、切题、列表刷新和详情返回。第二组创建临时 SQLite 数据库和 HTTP 服务，预置组织、人员、已发布的练习、考试和必修课程。浏览器用学员身份作答、学习和补考，再用管理账号核对记录、发布试卷、保存考试草稿并核对试卷版本和分数。服务随测试关闭，无需启动本地业务后端。

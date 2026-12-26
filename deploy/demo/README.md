# 本机演示

在仓库根目录运行 `sh deploy/demo/start.sh`。默认入口为 <http://127.0.0.1:3100>。启动时拉取 Server、Web、PostgreSQL 和 Caddy 镜像，无需登录 GHCR。Caddy 仅监听本机端口，供浏览器访问演示后台和学员端。若需要本地编译，运行 `sh deploy/demo/start.sh --build`，构建时还需访问 Go 模块源、npm 和 Google Fonts。本地构建使用独立的镜像名，沿用同一套演示数据。无需安装 Go、Node.js 或 PostgreSQL。

首次运行会生成权限为 600 的 `deploy/demo/app.env`，保存 PostgreSQL 和 Server 的连接配置。可选的 `.env` 只用于 Compose，可从 [.env.example](.env.example) 复制后设置端口、镜像版本或项目名，也可以用 `DEMO_PORT=3101 sh deploy/demo/start.sh` 临时指定端口。

首次启动时，在终端输入平台管理员的用户名、邮箱和密码，再输入组织名称以及组织管理员的用户名、邮箱和密码。两个账号的用户名和邮箱必须分别不同，输入重复时脚本会提示重输。密码输入不回显，登录凭据仅用于初始化，数据库保存密码哈希。平台管理员从 `/admin/login` 登录。组织管理员使用同一账号访问 `/dashboard` 和 `/learn`。

已有演示环境可以直接重跑启动脚本。脚本会保留数据库连接、已有账号和组织，清理旧环境文件中的登录凭据。已有平台管理员和组织时，重启无需再次输入。启动脚本会为新建的组织发布示例课程和练习。演示环境不启动 Agent，AI 导入与 DOCX 转换请参照[部署指南](../README.md)。

- 查看状态和日志可运行 `docker compose -f deploy/demo/compose.yaml ps` 和 `docker compose -f deploy/demo/compose.yaml logs --tail=80`。
- 停止并保留数据可运行 `docker compose -f deploy/demo/compose.yaml down`。再次运行启动脚本恢复。
- 如果首次填充中断，组织可能已创建且示例不全。**仅在确认演示数据均可丢弃时**，使用 `docker compose -f deploy/demo/compose.yaml down -v` 删除演示数据库和附件卷，再运行启动脚本重新设置演示账号。

同一台机器上的多个副本默认共用 Compose 项目名 `learnify-demo`，请避免同时操作。如果需要相互独立的实例，请为每份副本设置不同的 `COMPOSE_PROJECT_NAME` 和 `DEMO_PORT`，在启动、查看和停止时保持一致。

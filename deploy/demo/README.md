# 本机演示

在仓库根目录运行 `sh deploy/demo/start.sh`。默认入口为 <http://127.0.0.1:3100>。默认拉取指定版本的 Server、Web 镜像以及 PostgreSQL，无需登录 GHCR。若需要本地编译，运行 `sh deploy/demo/start.sh --build`，构建时还需访问 Go 模块源、npm 和 Google Fonts。本地构建使用独立的镜像名，沿用同一套演示数据。无需安装 Go、Node.js 或 PostgreSQL。

首次运行会生成权限为 600 的 `deploy/demo/.env`。脚本通过真实 API 创建体验组织、添加两名用户、发布课程和练习。它只对空的演示实例填充示例，重启不会重置账号、答案或自行修改的课程。演示环境不启动 Agent，AI 导入与 DOCX 转换请参照[部署指南](../../docs/deployment.md)。

- 查看状态和日志可运行 `docker compose -f deploy/demo/compose.yaml ps` 和 `docker compose -f deploy/demo/compose.yaml logs --tail=80`。
- 停止并保留数据可运行 `docker compose -f deploy/demo/compose.yaml down`。再次运行启动脚本恢复。
- 如果首次填充中断，组织可能已创建且示例不全。**仅在确认演示数据均可丢弃时**，使用 `docker compose -f deploy/demo/compose.yaml down -v` 删除演示数据库和附件卷，再运行启动脚本。保留原环境文件会沿用原密码。

同一台机器上的多个副本默认共用 Compose 项目名 `learnify-demo`，请避免同时操作。如果需要相互独立的实例，请为每份副本设置不同的 `COMPOSE_PROJECT_NAME` 和 `DEMO_PORT`，在启动、查看和停止时保持一致。

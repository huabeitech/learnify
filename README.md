<div align="center">
  <img src="web/public/brand/logo.svg" width="68" alt="">
  <h1>青禾学院 · Learnify</h1>
  <p>可自部署的企业培训与在线考试系统</p>
  <p>
    <strong><a href="https://learnify.huabei.pro/">官网</a></strong> ·
    <strong><a href="https://learnify-app.huabei.pro/">在线体验</a></strong> ·
    <strong><a href="https://learnify.huabei.pro/docs/start/">使用文档</a></strong>
  </p>
  <p>
    <a href="#本机体验">本机体验</a> ·
    <a href="#产品截图">产品截图</a> ·
    <a href="deploy/README.md">开发与部署</a> ·
    <a href="#商业服务">商业服务</a>
  </p>
</div>

培训负责人可以把入职手册做成分章课程，用现有题库发布练习，再组织限时考试、阅卷和查成绩。学员用同一个账号读课件、做题、查记录。课程、题库和学员数据可以保存在自己的服务器上。

![组织管理工作台展示近期练习、参与进度、课程和常用操作](.github/images/admin.png)

## 本机体验

准备好 Git、Docker Compose 2.24.4 或更高版本、OpenSSL 和 POSIX Shell。Windows 可在 WSL 中运行。首次启动从 GHCR 拉取 Server 和 Web，从 Docker Hub 拉取 PostgreSQL 和 Caddy。无需登录 GitHub 或安装编译工具。

```sh
git clone https://github.com/huabeitech/learnify.git
cd learnify
sh deploy/demo/start.sh
```

使用源码压缩包时，解压并进入根目录，直接运行最后一行。要体验本地源码的修改，改用 `sh deploy/demo/start.sh --build`。首次启动时，按终端提示设置平台管理员、组织名称和组织管理员。输入密码时终端不会回显。

1. 用刚设置的平台管理员登录[平台后台](http://127.0.0.1:3100/admin/login)，查看已创建的组织。
2. 用组织管理员登录[组织后台](http://127.0.0.1:3100/dashboard)，管理课程、练习和题库。
3. 用同一个组织管理员账号打开[学员端](http://127.0.0.1:3100/learn)，学习「新员工入职指南」并完成「项目会议三问」。

默认演示仅监听本机，使用独立的 PostgreSQL 和附件卷，无需 AI 密钥。需要运行技能脚本时可启用 [OpenSandbox 演示](deploy/demo/README.md#可选的-opensandbox-演示)。再次运行保留已有数据。[查看日志与重置方法](deploy/demo/README.md)。端口被占用时用 `DEMO_PORT=3101 sh deploy/demo/start.sh`。停止服务可运行 `docker compose -f deploy/demo/compose.yaml down`。请保管好启动时生成的 `deploy/demo/app.env`，不要把演示环境对外开放。

## 能做什么

| 场景 | 学员 | 培训负责人 |
| --- | --- | --- |
| 新员工入职 | 自主加入课程，按章节读图文、PDF | 编辑课程草稿、发布新版、查看学习记录 |
| 岗位练习 | 逐题练习或背题，查看答案和解析 | 维护知识点，录入含公式的试题，批量导入 Excel 题库 |
| 制度考核 | 限时作答、继续未完成的考试、查成绩 | 组卷、指定人员、发布考试、人工阅卷 |
| 多组织培训 | 查看本人的课程与任务 | 按组织管理人员、部门、角色和权限 |

Excel 题库可直接导入。Word、PDF 试卷的 AI 导入和课程 DOCX 转 PDF 需要[配置 Agent](deploy/README.md#agent-配置)。AI 导入会向模型服务发送原文或页面图片，请先确认资料允许发送。

查看使用指南中的 [AI 课件制作](GUIDE.md#ai-课件制作)、[考试自动批卷](GUIDE.md#考试自动批卷)和[正式考试防作弊](GUIDE.md#正式考试防作弊)。

## 产品截图

以下截图来自上面的体验环境，使用虚构的组织、学员和课程。

| 学员首页 | 课程阅读 |
| --- | --- |
| [![学员首页展示待练习和开放课程](.github/images/learner.png)](.github/images/learner.png) | [![课程阅读页展示章节、正文和本章目录](.github/images/reader.png)](.github/images/reader.png) |

<details>
<summary>查看管理端题库</summary>

![题库中的选项和标准答案](.github/images/questions.png)

</details>

## 自行部署

使用 [Docker Compose](deploy/README.md#独立部署与升级) 部署 Server 和 Web，另备 PostgreSQL 和持久化附件存储。需要从源码运行时，参见[本地启动](deploy/README.md#本地启动)。

## 商业服务

自行部署无需购买服务。如需内网部署、数据迁移、定制开发或长期维护，可[提交商业咨询](https://github.com/huabeitech/learnify/issues/new?template=service.yml)，说明使用场景、人数范围和需求。服务范围、费用和验收方式由双方约定，开源许可保持不变。

Issue 公开可见。请勿提交联系方式、账号、日志、合同或真实培训资料。

## 参与项目

欢迎提交可复现的问题和改进建议。请先阅读[贡献指南](CONTRIBUTING.md)及[安全问题报告方式](SECURITY.md)。

官方 Agent 以闭源 Docker 镜像提供，可免费自部署和商用，具体条款见镜像中的 `/app/LICENSE.txt`。本仓库的 Server、Web 和 shared 采用 [GNU AGPL v3.0](LICENSE)（`AGPL-3.0-only`）。允许商用。如果修改后通过网络向用户提供服务，须按第 13 条向与该版本远程交互的用户显著提供免费获取对应源代码的途径。另有许可声明的组件保留各自的许可，见[组件与许可说明](THIRD_PARTY_NOTICES.md)。

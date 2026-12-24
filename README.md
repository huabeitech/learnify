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
    <a href="#商业服务">商业服务</a> ·
    <a href="https://github.com/huabeitech/learnify/issues/new?template=service.yml">咨询私有部署与定制</a>
  </p>
</div>

培训负责人可以把入职手册做成分章课程，用现有题库发布练习，再组织限时考试、阅卷和查成绩。学员用同一个账号读课件、做题、查记录。课程、题库和学员数据可以保存在自己的服务器上。

![组织管理工作台展示近期练习、参与进度、课程和常用操作](.github/images/admin.png)

## 本机体验

准备好 Git、Docker Compose v2 或更高版本、OpenSSL 和 POSIX Shell。Windows 可在 WSL 中运行。首次启动从 GHCR 拉取 Server 和 Web，从 Docker Hub 拉取 PostgreSQL。无需登录 GitHub 或安装编译工具。

```sh
git clone https://github.com/huabeitech/learnify.git
cd learnify
sh deploy/demo/start.sh
```

使用源码压缩包时，解压并进入根目录，直接运行最后一行。要体验本地源码的修改，改用 `sh deploy/demo/start.sh --build`。启动完成后，终端会显示两个账号的随机密码。

1. 用 `learner@example.com` 打开[学员端](http://127.0.0.1:3100/learn)，加入「新员工入职指南」，读完第一章后做「项目会议三问」。
2. 用另一个浏览器或无痕窗口，以 `admin@example.com` 登录[管理后台](http://127.0.0.1:3100/dashboard)，查看练习参与情况，再去「考试管理 → 题库管理」看看这三道题。
3. 试着换成自己的内容。新建一门图文课程，发布后回到学员端查看。

演示仅监听本机，使用独立的 PostgreSQL 和附件卷，无需 AI 密钥。再次运行保留已有数据。[查看日志与重置方法](deploy/demo/README.md)。端口被占用时用 `DEMO_PORT=3101 sh deploy/demo/start.sh`。停止服务可运行 `docker compose -f deploy/demo/compose.yaml down`。请保管好 `deploy/demo/.env`，不要把演示环境对外开放。

## 能做什么

| 场景 | 学员 | 培训负责人 |
| --- | --- | --- |
| 新员工入职 | 自主加入课程，按章节读图文、PDF | 编辑课程草稿、发布新版、查看学习记录 |
| 岗位练习 | 逐题练习或背题，查看答案和解析 | 维护知识点，录入含公式的试题，批量导入 Excel 题库 |
| 制度考核 | 限时作答、继续未完成的考试、查成绩 | 组卷、指定人员、发布考试、人工阅卷 |
| 多组织培训 | 查看本人的课程与任务 | 按组织管理人员、部门、角色和权限 |

**有现成试卷？** 可以直接批量导入 Excel 题库。Word、PDF 试卷的 AI 导入和课程 DOCX 转 PDF 依赖可选的闭源 Agent。官方 Agent 镜像可以匿名下载，普通部署可直接使用 PDF 课件。AI 导入会向所选模型服务发送原文或页面图片，请先确认资料允许发送。[查看 Agent 配置](deploy/README.md#agent-配置)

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

[Server](https://github.com/orgs/huabeitech/packages/container/package/learnify-server)、[Web](https://github.com/orgs/huabeitech/packages/container/package/learnify-web) 和可选的 [Agent](https://github.com/orgs/huabeitech/packages/container/package/learnify-agent) 均提供 Linux AMD64 和 ARM64 镜像。部署时推荐使用 [Compose 示例](deploy/docker/compose.yaml)中经过验证的版本。

Go + PostgreSQL 提供业务服务，Next.js 提供学员端和管理后台，访问根路径 `/` 自动跳转至登录页 `/login`。附件可使用本地目录或阿里云 OSS。[开发与部署指南](deploy/README.md)介绍了如何创建首个组织、配置存储和执行 Agent 自检。

## 商业服务

可以先在[本机试用](#本机体验)，再决定哪些工作由自己的团队完成，哪些需要协助。自行部署无需购买服务。

| 你遇到的问题 | 可以一起评估的工作 | 验收示例 |
| --- | --- | --- |
| 培训资料要留在组织内网 | 环境评估、安装、存储配置、备份恢复、管理员培训 | 在目标网络里发布一门课，用测试账号学习，并完成一次恢复演练 |
| 旧系统有大量试题和人员 | 字段映射、小批量试导、异常清单、正式迁移和数量核对 | 核对导入前后的题数、选项、答案和异常记录 |
| 自有账号体系、流程或报表需要对接 | 梳理接口、权限和异常流程，按确认的范围开发 | 用约定角色完成登录、授权、学习和报表核对 |
| 缺少长期运维人手 | 升级评估、故障排查、巡检和技术支持 | 确认支持时段、响应方式、升级和回退步骤 |

以上是可洽谈的服务范围。费用、交付时间、支持时段与验收标准由双方按项目约定。购买部署或开发服务不会自动改变开源许可。

### 如何咨询

[新建商业咨询 Issue](https://github.com/huabeitech/learnify/issues/new?template=service.yml)，说明业务场景、人数区间和最希望解决的问题。例如：

> 我们计划给约 300 名员工做入职培训。已有一批 Excel 题目，需要部署到内网。希望先用一门课和一场考试做试点，想了解迁移前需要准备哪些材料。

Issue 对所有人可见。请勿留下姓名、电话、邮箱、微信号、组织全名、内网地址、账号、原始试卷、日志或合同。后续通过 GitHub 通知跟进，涉及保密信息时先约定私下沟通方式。

发现可复现的产品问题？请使用[问题反馈](https://github.com/huabeitech/learnify/issues/new?template=bug.yml)。安全问题请看[安全策略](SECURITY.md)。

## 参与项目

欢迎提交可复现的问题和改进建议。请先阅读[贡献指南](CONTRIBUTING.md)及[安全问题报告方式](SECURITY.md)。

官方 Agent 以闭源 Docker 镜像提供，可免费自部署和商用，具体条款见镜像中的 `/app/LICENSE.txt`。本仓库的 Server、Web 和 shared 采用 [GNU AGPL v3.0](LICENSE)（`AGPL-3.0-only`）。允许商用。如果修改后通过网络向用户提供服务，须按第 13 条向与该版本远程交互的用户显著提供免费获取对应源代码的途径。另有许可声明的组件保留各自的许可，见[组件与许可说明](THIRD_PARTY_NOTICES.md)。

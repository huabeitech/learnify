<div align="center">
  <img src="web/public/brand/logo.svg" width="68" alt="">
  <h1>青禾学院 · Learnify</h1>
  <p><strong>开源、可自部署的企业培训与在线考试平台</strong></p>
  <p>
    <a href="https://qinghe.huabei.pro/">官网</a> ·
    <a href="https://qinghe-app.huabei.pro/learn">学员端</a> ·
    <a href="https://qinghe-app.huabei.pro/dashboard">管理端</a> ·
    <a href="https://qinghe.huabei.pro/docs/start/">使用文档</a> ·
    <a href="#本机体验">本机体验</a>
  </p>
</div>

从新员工入职到岗位认证，Learnify 把课程、练习、考试和证书放在一起。学员打开首页，就知道今天要学什么、哪场考试快截止了。培训负责人可以跟进每个人的学习进度，查看答卷，按规则发放证书。

已有培训手册和题库？可以用它们开课、组卷，也可以让 AI 协助制作互动课件、出题和阅卷。课程和学习记录可以留在自己的服务器上。

![学员首页展示待完成的练习、考试截止时间和在学课程](.github/images/learner.png)

## 从一门入职课开始

以「开好第一次项目会」为例。把团队手册拆成会前、会中、会后三章，配上几道工作中会遇到的选择题，再把课程指派给新同事。其他同事也可以从开放课程里自主加入。

**在手机上，学员可以读一章、练几题，随时回看自己的进度。**

| 按章节学习 | 查看答题解析 | 回顾学习记录 |
| :---: | :---: | :---: |
| ![手机阅读课程中的会议邀请示例](.github/images/reader-mobile.png) | ![练习对照所选答案与正确答案，解释行动项应包含哪些信息](.github/images/practice-mobile.png) | ![个人中心展示学习趋势和最近练习](.github/images/profile-mobile.png) |

「大家尽快确认场地」和「林晓周五前提交场地确认单」，哪一条更容易跟进？学员选错后，解析会指出一条行动项要写清负责人、截止时间和交付物。学员可以在错题本里重练，也可以收藏题目留作复习。

<details>
<summary>查看电脑端课程阅读界面</summary>

![课程阅读页左侧切换章节，右侧定位本章内容](.github/images/reader.png)

</details>

## 培训负责人如何跟进

在组织工作台，负责人可以看到近期安排、练习参与人数和课程报名情况。从学习记录可以进一步查看每位学员的章节进度，找出需要跟进的人。

![组织工作台展示近期安排、课程报名、待办事项和最近动态](.github/images/admin.png)

- **复用已有资料**。课程支持图文、PDF 和 SCORM 互动课件。已有的 Excel 题库可以批量导入，同一批题可以用于日常练习和正式考试。
- **按岗位组织考核**。可以给课程加上结业考核，也可以单独安排考试。支持指定试卷或按知识点、题型随机抽题，设置限时、及格线和考试次数。
- **复核考试结果**。有标准答案的客观题自动判分，问答题可以人工评阅。正式考试可按需打乱题目和选项顺序，也可以开启切屏检测，考后复核异常记录。
- **按规则发证**。证书可以关联课程或考试，也可以手动颁发。学员在个人中心查看获得的证书，管理员保留发放记录。

<details>
<summary>查看同一组题目在题库和正式考试中的样子</summary>

管理端可以筛选题型和知识点，核对选项与标准答案。

![题库管理展示三道项目沟通题及其标准答案](.github/images/questions.png)

考试时，学员可以查看剩余时间，通过答题卡定位未答的题目。

![限时考试中的单选题、倒计时和答题卡](.github/images/exam.png)

</details>

## AI 能帮上什么忙

- **制作互动课件**。上传培训资料，描述教学目标，生成可试学的互动课件。可以通过对话修改，满意后再创建课程。
- **准备题库**。从课程章节或上传的资料生成题目，核对后再入库。已有 Word、PDF 试卷也可以用 AI 辅助导入。
- **辅助阅卷**。按场次启用 AI 阅卷，评分依据不足时交给人工复核。需要调整评分标准时，可以在本场考试内对同一道题重新评阅。

日常授课、练习、考试和人工阅卷无需 AI。使用 AI 需另行[配置 Agent 和模型服务](deploy/README.md#agent-配置)，互动课件还需[配置 SCORM 播放环境](deploy/README.md#scorm-课件)。相关资料或作答内容会发送给所配置的模型服务，请先确认数据使用范围。

## 本机体验

想先试一遍？本机演示自带「新员工入职指南」和「项目会议三问」。用同一个组织管理员账号，先到[学员端](http://127.0.0.1:3100/learn)读课、做题，再到[管理端](http://127.0.0.1:3100/dashboard)查看学习记录。上面的截图使用虚构数据，另加了示例课程和考试。

<details>
<summary>用 Docker 启动本机演示</summary>

准备 Git、Docker Compose 2.24.4 或更高版本、OpenSSL 和 POSIX Shell。Windows 可使用 WSL。

```sh
git clone https://github.com/huabeitech/learnify.git
cd learnify
sh deploy/demo/start.sh
```

首次启动按提示创建平台管理员、组织和组织管理员。[平台后台](http://127.0.0.1:3100/admin/login)使用独立的平台管理员账号。演示环境仅供本机使用，重启保留数据。详见[演示环境说明](deploy/demo/README.md)。

</details>

## 自行部署与支持

Learnify 支持在自己的服务器上保存课程、题库、附件和学习记录。不同组织的数据和权限相互隔离，组织内可以按部门管理人员，按角色分配管理权限。

自行部署无需购买服务。查看[部署与升级指南](deploy/README.md#独立部署与升级)，或就内网部署、数据迁移、定制开发和长期维护[提交商业咨询](https://github.com/huabeitech/learnify/issues/new?template=service.yml)。Issue 公开可见，请勿提交联系方式、账号、日志、合同或真实培训资料。

欢迎[参与贡献](CONTRIBUTING.md)。发现安全问题时，请按[安全策略](SECURITY.md)报告。

## 许可

官方 Agent 以闭源 Docker 镜像提供，可免费自部署和商用，具体条款见镜像中的 `/app/LICENSE.txt`。本仓库的 Server、Web 和 shared 采用 [GNU AGPL v3.0](LICENSE)（`AGPL-3.0-only`）。允许商用。如果修改后通过网络向用户提供服务，须按第 13 条向与该版本远程交互的用户显著提供免费获取对应源代码的途径。另有许可声明的组件保留各自的许可，见[组件与许可说明](THIRD_PARTY_NOTICES.md)。

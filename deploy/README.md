# Learnify 开发与部署

[本机演示](../README.md#本机体验) · [本地启动](#本地启动) · [独立部署与升级](#独立部署与升级) · [创建组织](#创建第一个组织) · [文件存储](#文件存储) · [Agent 配置](#agent-配置) · [OpenSandbox](#opensandbox) · [SCORM 课件](#scorm-课件)

## 本地启动

准备 Go（见 `go.work`）、Node.js 22.13 或更高版本、pnpm 10.30.2、Task（本地验证版本 3.53.1）和一个空的 PostgreSQL 数据库。数据库账号需要能在目标 schema 建表和建索引。

1. 在仓库根目录运行 `task setup`。
2. 创建 `server/config/.env`，按下例填写自己的数据库连接及平台管理员的用户名、邮箱和密码。

   ```dotenv
   DB_DSN="host=127.0.0.1 port=5432 user=YOUR_DB_USER password=YOUR_DB_PASSWORD dbname=learnify sslmode=disable"
   AUTH_INITIAL_ADMIN_USERNAME=platform
   AUTH_INITIAL_ADMIN_EMAIL=platform@example.com
   AUTH_INITIAL_ADMIN_PASSWORD=
   ```

   仅在尚无平台管理员时使用初始化配置创建首个账号。之后可在「平台管理员」中修改用户名和登录邮箱，重启不会重建旧账号。平台管理员可使用用户名或邮箱登录。密码至少 8 位，并包含字母和数字。

3. 如已检出 Agent，在 `server/config/.env` 和 `agent/config/.env` 中设置相同的随机 `AGENT_TOKEN`。只在 Agent 端填写模型配置，具体见下方 [Agent 配置](#agent-配置)。没有 Agent 源码可跳过此步。
4. 运行 `task doctor` 检查工具、Web 依赖、环境变量与本地 `.env`，按提示补齐缺项。此命令不解析 YAML，不连接数据库、Server 或模型服务。Go 格式化工具的安装命令见[下文](#go-代码格式化)。
5. 运行 `task dev`。Server 健康检查通过后，脚本会启动 Web，并在存在 `agent/go.mod` 时从源码运行 Agent。此过程无需 Docker，也不会下载 Agent 镜像。Agent 退出后 Server 与 Web 继续运行。按 Ctrl+C 停止本次启动的服务。
6. 服务启动后，[创建第一个组织](#创建第一个组织)。

在仓库根目录运行 `task` 查看全部命令。单独调试时使用 `task dev:server`、`task dev:web` 或 `task dev:agent`。修改 Server 端口后，同步调整 Web 的 `LEARNIFY_API_ORIGIN` 和 Agent 的 `LEARNIFY_SERVER_URL`。

### Go 代码格式化

首次使用时安装格式化工具，并确保 Go 的二进制安装目录已加入 `PATH`。

```bash
go install github.com/segmentio/golines@v0.13.0
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2
```

格式化和检查命令见[贡献指南](../CONTRIBUTING.md#开发和验证)。

## 独立部署与升级

三个镜像都支持 Linux AMD64 和 ARM64。使用 [Compose 示例](docker/compose.yaml)部署时，Server 和 Web 共用 `LEARNIFY_VERSION`，也可用 `SERVER_IMAGE` 和 `WEB_IMAGE` 指定完整地址或固定摘要。可选的 Agent 通过 `AGENT_IMAGE` 单独选版。线上部署应固定经验证的版本或摘要，升级前备份数据库和附件。

从源码构建时，Server 使用 [server/Dockerfile](../server/Dockerfile) 和仓库根目录作为构建上下文，Web 使用 [web/Dockerfile](../web/Dockerfile) 和 `web/` 作为构建上下文。Agent 的 Dockerfile 位于独立 Agent 源码目录。

| 镜像 | 用途 |
| --- | --- |
| `docker.io/mlogclub/learnify-server` | Go 业务服务，默认监听宿主机回环地址 8080 端口 |
| `ghcr.io/huabeitech/learnify-web` | Next.js 服务，默认监听宿主机回环地址 3000 端口 |
| `docker.io/mlogclub/learnify-agent` | 可选的文档转换和 AI 任务执行器，无需入站端口 |

Server 和 Agent 的新版本发布到 Docker Hub。升级到这些版本时，在部署目录的 `.env` 中分别使用 `SERVER_IMAGE=docker.io/mlogclub/learnify-server:<标签>` 和 `AGENT_IMAGE=docker.io/mlogclub/learnify-agent:<标签>`，并为 Web 单独选定匹配版本。Compose 默认固定的历史镜像仍从原仓库拉取。

Server 和 Agent 的 GitHub Actions 分别需要 `DOCKERHUB_USERNAME` 和 `DOCKERHUB_TOKEN` 两个 Secrets。凭证须有对应 `mlogclub` 镜像仓库的推送权限。

### 部署目录

将 [`deploy/docker/`](docker/) 连同子目录复制到部署目录，例如 `/opt/learnify`。在该目录运行 Compose。数据库地址必须能从 Server 容器访问，反向代理和附件存储也需提前准备。

```text
/opt/learnify/
├── compose.yaml
├── .env                       # 镜像、宿主机端口、Web 到 Server 的地址和可选沙箱参数
├── opensandbox/               # 可选，保留此子目录及其中的 Dockerfile 和 Python 文件
├── app.env                    # Server、Agent 共用的应用配置，按注释分区
├── compose.override.yaml      # 可选，用于挂载自定义 YAML
├── server.yaml                # 可选，Server 的结构化配置
├── agent.yaml                 # 可选，Agent 的结构化配置
├── compose.apparmor.yaml      # AppArmor 宿主机上的 Agent 覆盖配置
├── learnify-agent.apparmor    # Agent 的 AppArmor 规则
├── agent-seccomp.json         # Agent 的 seccomp 规则
└── Caddyfile.example          # 反向代理示例
```

首次部署时，从 [.env.example](docker/.env.example) 和 [app.env.example](docker/app.env.example) 创建 `.env` 和 `app.env`，填写数据库连接、初始化管理员和实际镜像版本。启用 Agent 时，用 `openssl rand -hex 32` 生成令牌，在 `app.env` 中填写一次 `AGENT_TOKEN`。实际配置和密钥只保存在部署环境。

Compose 将整个 `app.env` 注入 Server 和启用的 Agent。文件里的注释用于分组，两个容器都能看到其中的变量。应用环境变量优先于 YAML。Server 容器固定监听 8080，附件目录为 `/app/data/attachments`，Agent 通过 `http://server:8080` 访问 Server。宿主机端口由 `.env` 中的 `SERVER_PUBLISHED_PORT` 控制。

### 从旧部署环境文件迁移

1. 备份原 Compose 文件、`deploy.env`、数据库及附件。记录现有容器的 `com.docker.compose.project` 标签，把该值写入新 `.env` 的 `COMPOSE_PROJECT_NAME`，或在每条命令中沿用原来的 `-p`，以便复用已存在的容器和命名卷。
2. 按下表迁移旧环境文件及启动时由 Shell 覆盖的实际值。复制赋值时保留带空格、引号或 `$` 的值的原有写法。若值引用了旧文件中的其他变量，将其实际值写入目标文件。
3. 若旧配置未设置 `APP_ENV` 或将它留空，在 `app.env` 中写入 `APP_ENV=production`，沿用原部署默认值。将已有的 Server 和 Agent 自定义变量一并迁入 `app.env`，保留原有的 `AGENT_TOKEN` 值。若之前已经拆成 `server.env` 和 `agent.env`，按模板合并到 `app.env`，相同键只保留一处。
4. 在新目录执行 `docker compose config --quiet`。启用 Agent 时另执行 `docker compose --profile agent config --quiet`。确认项目名、端口和数据挂载后，再按下方命令启动。

| 目标文件 | 从旧配置迁入的变量 |
| --- | --- |
| `.env` | `LEARNIFY_VERSION`、`SERVER_IMAGE`、`WEB_IMAGE`、`AGENT_IMAGE`、`WEB_PORT`、`LEARNIFY_API_ORIGIN`；旧 `SERVER_PORT` 改名为 `SERVER_PUBLISHED_PORT` |
| `app.env` 共享区 | `AGENT_TOKEN` |
| `app.env` Server 区 | `DB_DSN`、`APP_ENV`、`SCORM_*`、`STORAGE_*`、`AUTH_*`、`AI_AGENT_*`。容器固定的 `STORAGE_LOCAL_DIR` 由 Compose 提供 |
| `app.env` Agent 区 | `AI_ENDPOINT`、`AI_API_KEY`、`AI_MODEL`、`AI_TIMEOUT_SECONDS`、`AI_STREAM`、`AI_IMAGE_*`、`AGENT_NAME`、`AGENT_CONCURRENCY`、`AGENT_SKILLS_DIR`、`AGENT_SANDBOX_*`、`AGENT_DYNAMIC_PYTHON` |

### 启动服务

生产反向代理须保留原始 Host，将 `/admin` 和 `/admin/*`（含 `/admin/api/*`）交给 Web。禁止公网直接访问 `/api/v1/admin/` 和 `/internal/v2/`。参见 [Caddy 配置](docker/Caddyfile.example)。

```sh
cd /opt/learnify
docker compose up -d server web
# 确认 /api/v1/system/health 正常后，按需启动 Agent。
docker compose pull agent
docker compose run --rm --no-deps agent -check
docker compose up -d agent
```

如果 Docker 宿主机已启用 AppArmor（例如 Ubuntu 24.04），先在部署目录执行 `sudo apparmor_parser -r ./learnify-agent.apparmor`。涉及 Agent 的命令使用 `docker compose -f compose.yaml -f compose.apparmor.yaml`。如有自定义覆盖文件，也加上 `-f compose.override.yaml`。宿主机重启后需重新加载规则，或将其安装到系统的 AppArmor 配置目录。

如需自定义 YAML，在同一目录保存对应的 `server.yaml` 或 `agent.yaml`，并在 `compose.override.yaml` 中为相应服务配置只读挂载。只配置实际使用的文件。

```yaml
services:
  server:
    volumes:
      - type: bind
        source: ./server.yaml
        target: /app/config/config.yaml
        read_only: true
        bind:
          create_host_path: false
  agent:
    volumes:
      - type: bind
        source: ./agent.yaml
        target: /app/config/config.yaml
        read_only: true
        bind:
          create_host_path: false
```

Agent 镜像随附转换工具、中文和数学字体。示例使用非 root 用户、只读根文件系统、独立 tmpfs 和专用 [seccomp 规则](docker/agent-seccomp.json)，允许 Bubblewrap 在非特权用户命名空间内创建隔离挂载。宿主机仍须支持非特权用户命名空间。更换宿主架构、内核或基础镜像后复跑自检和实际样卷。不要用特权容器或取消隔离解决自检失败。

### 初始化与升级

Server 启动时自动同步表结构、补齐权限、执行迁移并初始化平台管理员。多实例串行初始化，失败的迁移下次启动时重试。已有管理员密码不会被覆盖。

同步升级 Server 和 Web。旧会话缺少入口信息时，用户需要重新登录。

停机前为 Agent 预留 30 秒退出。升级前确认数据库和附件备份可恢复，升级后检查登录权限、附件读写和服务健康状态。

## 创建第一个组织

在主站的 `/admin/login` 使用初始化的平台管理员用户名或邮箱及密码登录。进入「组织管理 → 创建组织」，填写组织信息以及首位管理员账号。初始密码只在本次操作中展示，请通过可信渠道交付。组织管理员在 `/login` 登录，修改初始密码后重新进入 `/dashboard`。平台与组织登录状态独立，可在同一个浏览器中同时使用。

组织管理员在「人员管理」添加成员，在「权限管理」创建角色并分配权限，再回到用户列表为成员分配角色。

## 第三方登录

服务端包含企业微信、钉钉、飞书对接逻辑。当前 Web 登录页面支持用户名或邮箱加密码登录，第三方账号登录需完成前端接入和具体应用的联调后再启用。

服务端预留 `AUTH_EXTERNAL_LOGIN_ORIGIN`（部署的 HTTPS 源地址）、`AUTH_EXTERNAL_LOGIN_KEY`（32 字节随机密钥的 Base64 表示，可用 `openssl rand -base64 32` 生成）。所有 API 实例需共用同一密钥。备份数据库时也应妥善备份密钥。回调路径为 `/api/v1/org/auth/external/callback`。

## 文件存储

`storage.provider` 默认为 `local`，文件写入 `storage.local.dir`（默认 `data/attachments`）。部署时将本地目录挂载到持久存储并与数据库一起备份。多个 API 实例需要能访问同一个本地附件目录。

使用阿里云 OSS 时，在服务端配置中选择 `oss`，并填写私有 Bucket 的信息。

```yaml
storage:
  provider: oss
  oss:
    accessId: ""
    accessSecret: ""
    region: cn-hangzhou
    bucket: learnify-example
    endpoint: ""
    cname: false
  local:
    dir: data/attachments
```

- 在部署环境通过 `STORAGE_OSS_ACCESS_ID` 和 `STORAGE_OSS_ACCESS_SECRET` 注入凭证。凭证需要对目标 Bucket 有 `oss:PutObject`、`oss:GetObject` 和 `oss:DeleteObject` 权限。
- `endpoint` 留空时使用 SDK 按地域选择的默认地址。可填同地域内网 Endpoint。使用绑定到 Bucket 的自定义域名时，填写该域名并设置 `cname: true`。
- 支持通过 `STORAGE_PROVIDER`、`STORAGE_LOCAL_DIR`、`STORAGE_OSS_REGION`、`STORAGE_OSS_BUCKET`、`STORAGE_OSS_ENDPOINT` 和 `STORAGE_OSS_CNAME` 覆盖 YAML。旧的 `ATTACHMENT_DIR` 仍可用。
- 切换 provider 只影响新上传。旧文件按原存储位置读取，切换后需保留原目录或 Bucket 的访问配置。

共享 Bucket 时按部署设置 `APP_ENV`，避免不同环境读写同一前缀。已发布素材可能仍引用原始对象，请勿按工作空间路径批量清理。

## Agent 配置

Agent 需要访问 Server 和已启用的模型服务。启用脚本时额外访问独立的 OpenSandbox 服务。Agent 通过 Server 处理业务数据和附件，无需挂载附件卷或开放入站端口。将 `/internal/v2/` 限制在可信网络内，跨主机使用 HTTPS。Server 和 Agent 的 `AGENT_TOKEN` 必须一致。Docker 部署的模型配置填在 `app.env` 的 Agent 区。

| 环境变量 | 用途 |
| --- | --- |
| `LEARNIFY_SERVER_URL` | Agent 访问 Server 的地址。Compose 已配置为 `http://server:8080`，跨主机时使用可信的 HTTPS 地址 |
| `AI_ENDPOINT` | OpenAI 兼容服务的 Base URL，例如 `https://example.com/compatible-mode/v1` |
| `AI_MODEL` | 请求使用的模型名称 |
| `AI_API_KEY` | 服务密钥，免鉴权的接口可留空 |
| `AI_TIMEOUT_SECONDS` | 单次请求超时秒数，默认 90 |
| `AI_STREAM` | 默认关闭。模型服务支持 Chat Completions 流式响应时可设为 `true`，课件和出题会报告当前调用已接收的数据量。工具进度和草稿展示无需开启此选项。 |

离线部署时，在与目标机器架构一致的联网机器上拉取镜像并用 `docker image save` 导出，传输到目标机器后执行 `docker image load`。在部署环境文件中将 `AGENT_IMAGE` 设为已加载的镜像名，跳过部署命令中的 pull 步骤。Server、Web、数据库镜像及模型服务也需要预先准备。

运行 `agent -check` 检查鉴权、模型配置、临时目录和文档工具。自检不会调用模型或领取任务。上线前用脱敏样本验证实际结果和用量。

### 课程文档预览

PDF 可直接阅读。DOCX 需要 Agent 使用 LibreOffice Writer 转换为 PDF。仅做转换时可留空 `AI_ENDPOINT`、`AI_MODEL` 和 `AI_API_KEY`，不调用模型。发布前核对字体和分页。

### Agent 运行时

Server 与 Agent 需要同时升级到使用 `/internal/v2` 的构建。切换前停止提交并排空旧 AI 任务，确认没有处于「AI 阅卷中」的答卷。新版 Worker 支持试卷导入、自动阅卷、课程文档转换、AI 课件制作和 AI 出题。现有试卷、成绩和已发布课件继续按原业务路径访问。

Agent 从构建内的 `skills/` 读取受信任的技能。私有部署若提供自己的技能目录，可配置 Agent 的 `AGENT_SKILLS_DIR` 并只读挂载相应目录。该目录由运维维护。

试卷导入需要带有 `paper-import` 技能的 Worker 和支持工具调用的模型。自定义技能目录需保留该技能。粘贴文本和简单 DOCX 使用文本识别，PDF 和复杂 DOCX 会把页面图片一并提交给模型，请确认模型支持图片且允许处理相应资料。导入后在组织管理端校对题目、插图、答案及分值，再确认发布。试卷导入无需开启脚本执行。

AI 出题需要含 `question-generate` 技能和资料快照能力的配套 Worker，使用支持工具调用和图片的模型。上传的 PDF、DOCX、TXT、图片，以及选中的课程章节会按出题要求提交给已配置的模型。资料和草稿按出题记录的 30 天保留期清理。无需启用浏览器试学或脚本执行。

AI 课件制作需要独立的 SCORM 播放域名、包含 `courseware` 技能和离线浏览器的配套 Agent 镜像，以及支持图片和工具调用的模型。课件试学不依赖 OpenSandbox。浏览器检查程序随镜像构建，修改检查程序后需重新构建，单独挂载技能目录不会替换它。浏览器不可用时保留可编辑草稿，通过试学后才能导出。macOS 源码开发可在主仓库根目录执行 `docker build --target browser -t learnify-browser:local -f agent/Dockerfile .` 准备隔离试学镜像。

可选的插图服务通过 Agent 的 `AI_IMAGE_ENDPOINT`、`AI_IMAGE_MODEL` 和 `AI_IMAGE_API_KEY` 配置。仅在允许发送插图描述给该服务时启用。留空仍可使用参考图片、SVG 和页面绘图。

脚本默认关闭。需要执行技能脚本时，按下方说明选择本机 Profile 或已部署的独立服务。两种方式都默认只开放获授权的预置脚本。动态 Python 还需在 Agent 配置 `AGENT_DYNAMIC_PYTHON=true`，且由 Server 明确指定对应任务类型。

### OpenSandbox

| 启动方式 | 服务 |
| --- | --- |
| 默认 | Server、Web |
| `--profile agent` | 增加普通 Agent，可连接外部 OpenSandbox |
| `--profile opensandbox` | 增加 OpenSandbox 和已连接它的 `sandbox-agent`，无需再启用 `agent` |

**本机 Profile 仅适用于受控的 Linux Docker 主机。** 只有 OpenSandbox 挂载 `/var/run/docker.sock`，它有权管理整台主机的容器。不要在有其他租户的主机上启用。生产环境需要独立隔离主机时，使用下方的外部服务方式。

1. 在 Docker Engine 中安装并注册 gVisor 的 `runsc`，用 `docker info --format '{{json .Runtimes}}'` 确认。缺少该运行时会拒绝启动。Docker Desktop 不适用。
2. 在 `app.env` 中配置 `AGENT_TOKEN`、`AI_ENDPOINT`、`AI_MODEL` 及模型服务需要的 `AI_API_KEY`。在 `.env` 中单独设置 `AGENT_SANDBOX_KEY`，用 `openssl rand -hex 32` 生成，不复用 Agent 令牌。两个文件均设为权限 600。本机 Profile 固定连接 `http://opensandbox:8080`。
3. 在部署目录准备镜像并启动。已有普通 Agent 时先排空任务并执行 `docker compose stop agent`。使用 AppArmor 时沿用[启动服务](#启动服务)中的覆盖文件。

```sh
docker pull opensandbox/execd:release-1.3.0
docker build -t learnify-sandbox-python:1 ./opensandbox
docker compose --profile opensandbox config --quiet
docker compose --profile opensandbox up -d --wait --wait-timeout 150
docker compose --profile opensandbox logs --tail=80 opensandbox sandbox-agent
```

OpenSandbox 启动时检查运行时、execd 和 Python 镜像。自建镜像可在 `.env` 指定 `AGENT_SANDBOX_IMAGE`，提前拉取并锁定版本，保留 [runner.py](docker/opensandbox/runner.py) 入口。离线部署还需准备 `opensandbox/server:release-1.3.1`。Agent 启动前自动执行 `-check`，验证 Server 鉴权、文件传输、UID/GID 65534 执行、套接字禁用及 JSON 回传。检查日志中的 `agent environment checked` 和 `worker capabilities`，再核对 Worker 心跳。自检不调用模型。

控制 API 只监听内部网桥。Agent 直连 execd，临时端口仅绑定 `sandbox-control` 网桥的私有 IPv4 网关。任务容器使用独立的 `sandbox-jobs` 网桥，关闭容器互通和地址伪装，执行入口通过 seccomp 拒绝创建套接字。部署时还需通过宿主机防火墙禁止任务网段主动出站，并限制对临时端口的访问。上线前验证网络策略，确认任务结束后临时容器已回收。自检失败时检查运行时、镜像、网桥地址和防火墙，不要改用公网端口。

停用时先排空脚本任务，执行 `docker compose --profile opensandbox stop sandbox-agent opensandbox`。按需用 `docker compose --profile agent up -d` 恢复普通 Agent。整套停止用 `docker compose --profile opensandbox down`。

**已有独立服务** 时，保留 `agent` Profile，在 `app.env` 设置 `AGENT_SANDBOX_URL`、`AGENT_SANDBOX_KEY`、`AGENT_SANDBOX_IMAGE`。服务端需配置 gVisor、拒绝出站并准备同一执行镜像，Agent 须能访问 API 和返回的 execd 地址。按[启动服务](#启动服务)执行自检。注意共享的 `app.env` 也会注入 Server。

### 并发与用量

`AGENT_NAME` 和 `AGENT_CONCURRENCY` 配在 Agent，所有 `AI_AGENT_*` 限额配在 Server。

| 环境变量 | 默认值 | 含义 |
| --- | ---: | --- |
| `AGENT_NAME` | 主机名 | 实例展示名。每次进程启动分配独立 UUID |
| `AGENT_CONCURRENCY` | 1 | 单个 Agent 进程的执行槽位，增加时同步调整内存和临时盘 |
| `AI_AGENT_MAX_CONCURRENT` | 1 | 同一组织跨实例可同时运行的任务数 |
| `AI_AGENT_MAX_EXAM_CALLS` | 5000 | 单场考试模型调用上限，含解题、复核、评分与重试。达到上限后未能自动评阅的题转人工 |
| `AI_AGENT_MAX_MINUTES` | 45 | 单次执行时限，单位为分钟 |
| `AI_AGENT_MAX_MODEL_CALLS` | 240 | 每项任务累计模型请求次数，包含重试 |
| `AI_AGENT_MAX_TOOL_CALLS` | 360 | 每项任务累计工具调用次数 |
| `AI_AGENT_MAX_TOKENS` | 1500000 | 按模型返回的输入和输出用量累计，达到阈值停止后续调用 |
| `AI_AGENT_MAX_PAGES` | 200 | 全部资料页或文本片段总数，单份视觉文档最多 200 页 |
| `AI_AGENT_WORKSPACE_MIB` | 128 | 单个工作空间自有文件的总配额，单位为 MiB |

### 调度与排障

- `ai_worker` 每 15 秒上报，60 秒无心跳不再参与可用性判断。检查 `status`、`agents`、`capabilities`、`running_count`、`capacity` 和最近心跳。离线记录保留 7 天。正在执行的任务每 30 秒续租，有效期 180 秒。
- `text` 支持粘贴和简单 Word，`pdf` 需要 Poppler，`docx` 还需要 Writer。所有资料必须由同一个匹配类型和版本的实例处理。能力不全的实例以 `degraded` 状态运行，每分钟复检。若工具运行时失效，任务交还并重新自检。忙碌时正常排队，没有合适实例时拒绝新提交和重试。原任务保留，服务恢复后在有效期内自动继续。
- 用 `ai_task_run.worker_id` 关联执行实例。模型自检仅校验配置，凭据和模型调用可用合成 JSON 的 Skill 验证。

试卷导入的校对稿和原件保留 30 天，保存草稿会续期。按 `paper_import.ai_task_id` 查看执行耗时与用量，按 `ai_workspace.status`、`cleanup_at` 和 `failures` 排查清理积压。

## SCORM 课件

默认关闭。启用前为播放器准备独立的 HTTPS 主机名和证书，在部署环境中设置 `SCORM_PLAYER_ORIGIN=https://player.example.net`，并用 `openssl rand -base64 32` 生成一次独立密钥，作为 `SCORM_TOKEN_KEY` 注入所有 Server 实例，再重建 Server 容器。启用播放域名时缺少密钥或格式不正确会导致启动失败。地址只包含协议和主机（可含端口）。与主站只区分路径或端口无法隔离 Cookie。建议使用独立注册域，确保业务 Cookie 不会发送到播放器。关闭后已有课件无法播放，请先处理在学课程。

| 环境变量 | 默认值 | 用途 |
| --- | --- | --- |
| `SCORM_PLAYER_ORIGIN` | 空 | 播放器源，留空隐藏新增入口并关闭课件接口 |
| `SCORM_TOKEN_KEY` | 空 | 32 字节随机密钥的标准 Base64 编码。关闭功能时无需设置，不要提交到版本库 |
| `SCORM_MAX_UPLOAD_MB` | 500 | 单个 ZIP 的 MiB 上限 |
| `SCORM_MAX_EXTRACT_MB` | 2048 | 单包解压后的 MiB 上限 |
| `SCORM_MAX_FILES` | 10000 | 单包文件数量上限 |
| `SCORM_WORKERS` | 2 | 每个 Server 的解析并发数 |

播放器域名的 Nginx 示例（按实际证书和 Server 端口修改）如下。不要在这个域名代理 Web 或业务 API。播放地址含临时凭据，在网关和监控中关闭路径记录和缓存。存储桶及解压目录保持私有。

```nginx
server {
    listen 443 ssl;
    server_name player.example.net;
    ssl_certificate /etc/nginx/player/fullchain.pem;
    ssl_certificate_key /etc/nginx/player/privkey.pem;
    location /play/ {
        access_log off;
        # CSP 响应头会多次引用包含加密凭证的资源路径。
        proxy_buffer_size 32k;
        proxy_buffers 8 16k;
        proxy_set_header Host $http_host;
        proxy_set_header Cookie "";
        proxy_set_header Authorization "";
        proxy_pass http://127.0.0.1:8080;
    }
    location / { return 404; }
}
```

在主站为上传路径 `/api/v1/org/training/course-scorm-packages` 放宽请求体限制，默认配置下可设 `client_max_body_size 501m`，给 multipart 边界留出空间。主站代理应保留 Origin，若设置 CSP，需允许 iframe 加载播放器域名。为并发解包预留临时磁盘空间。

多实例部署需使用一致的 `APP_ENV`、播放器域名和密钥，共享数据库及课件存储（同一对象存储或共享挂载目录）。启动、资源读取和进度保存可落到不同实例，无需会话粘性。播放凭证使用 AES-256-GCM 加密，有效期 4 小时。密钥与域名保持不变时，实例重启不影响凭证。过期后重新打开章节即可从最后成功保存的位置继续。

已签发的资源链接无法单独撤销，保存进度时仍校验登录身份和学习权限。更换密钥会使旧凭证失效，请同步更新所有实例并通知学员重新打开章节。

仅导入可信的 SCORM 1.2 或 2004 包，ZIP 根目录须包含 `imsmanifest.xml`。各课件共享播放器源。发布前验证完成状态、成绩上报和断点续学。成绩由课件脚本上报，不宜作为高风险考试的唯一凭据。

### 组织管理员邮件激活（可选）

在 Server 的环境变量中配置下列参数。本地使用 `server/config/.env`，Compose 可在仅供 Server 使用的环境文件中设置。请勿将密码和密钥放入公开仓库。未配置时仍可选择「设置初始密码」。

```dotenv
PUBLIC_WEB_URL=https://learnify-app.huabei.pro
SMTP_HOST=smtp.purelymail.com
SMTP_PORT=465
SMTP_USERNAME=support@huabei.pro
SMTP_PASSWORD=
SMTP_FROM=support@huabei.pro
SMTP_FROM_NAME=青禾学院
MAIL_ENCRYPTION_KEY=
```

- SMTP 固定使用隐式 TLS 和密码认证。填写邮箱应用专用密码，允许 Server 访问发信服务器的 TCP 465 端口。
- `PUBLIC_WEB_URL` 填写用户访问 Web 的 HTTPS 源地址，不含路径。开发环境可使用 `http://localhost:3000`。邮件链接在 72 小时内有效，人工重新发送会作废旧链接。直接开通试用时从创建当天起算，免费组织申请试用时从审核通过当天起算。
- 官方云端可设置 `CLOUD_REGISTRATION=true` 开放 `/register` 和组织管理员的套餐申请，默认关闭。开启前配置以上 SMTP、邮件密钥和访问地址，官网 `APP_URL` 指向该 Web 地址。验证码有效期 10 分钟，完成验证后 15 分钟内创建组织。注册只开通免费版。
- 平台管理员在「组织管理」筛选「待处理申请」，进入「服务与权益」审核试用或处理咨询。购买、续费和扩容均需线下确认，再由运营调整原组织权益。标记已跟进不会变更套餐。
- 每个环境用 `openssl rand -base64 32` 生成一次 `MAIL_ENCRYPTION_KEY`，同一环境所有实例共用并持久保存。待发送链接以密文存储，投递结束后清除。更换密钥前先排空队列，否则旧任务需要重新签发。
- 注册验证码同步发送，失败后由用户重新发送。账号激活邮件可在平台「邮件记录」中查看 SMTP 处理结果。临时错误分别在 1、5、15、60 分钟后重试。已发送表示 SMTP 已接受邮件，收件结果以实际邮箱为准。

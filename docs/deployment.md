# Learnify 开发与部署

只想体验产品，请使用[本机演示](../README.md#本机体验)。以下步骤适合开发人员和自行部署的团队。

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

   仅在尚无平台管理员时使用初始化配置创建首个账号。之后可在「平台管理员」中修改用户名和登录邮箱，重启不会重建旧账号。平台管理员使用邮箱登录。密码至少 8 位，并包含字母和数字。

3. 如已检出 Agent，在 `server/config/.env` 和 `agent/config/.env` 中设置相同的随机 `AGENT_TOKEN`。只在 Agent 端填写模型配置，具体见下方 [Agent 配置](#agent-配置)。没有 Agent 源码可跳过此步。
4. 运行 `task doctor` 检查工具、Web 依赖、环境变量与本地 `.env`，按提示补齐缺项。此命令不解析 YAML，不连接数据库、Server 或模型服务。Go 格式化工具的安装命令见[下文](#go-代码格式化)。
5. 运行 `task dev`。Server 健康检查通过后，脚本会启动 Web，并在存在 `agent/go.mod` 时从源码运行 Agent。此过程无需 Docker，也不会下载 Agent 镜像。Agent 退出后 Server 与 Web 继续运行。按 Ctrl+C 停止本次启动的服务。
6. 服务启动后，按下方步骤创建第一个组织。

### 常用任务

在仓库根目录运行 `task` 查看全部命令。以下聚合任务自动跳过未检出的 Agent。

| 任务 | 用途 |
| --- | --- |
| `task setup` | 下载 Go 依赖，按锁文件安装 Web 工作区依赖 |
| `task gen` | 生成 ORM 查询代码、枚举和权限目录 |
| `task fmt` | 格式化 Go 与 Web 源码，会修改文件 |
| `task check` | 运行 Go 格式检查、go vet、TypeScript、ESLint 和 Prettier 检查，不修复源码 |
| `task test` | 测试 Server、shared 和本地 Agent |
| `task build` | 将 Go 二进制写入 `dist/`，将 Web 生产构建写入 `web/.next/` |
| `task clean` | 删除上述构建产物、Web 依赖及生成的 PDF.js 资源，保留配置、业务数据和共享依赖缓存 |

需要断点调试时，使用 IDE 启动目标进程，在其他终端按需运行 `task dev:server`、`task dev:web` 或 `task dev:agent`，避免重复启动同一进程。Go 进程的工作目录分别为 `server/` 和 `agent/`，入口分别为 `./cmd/server` 和 `./cmd/agent`。修改 Go 源码后需重启相应进程。

联合启动时，脚本根据 Server 的 `SERVER_PORT`（默认 8080）设置本地服务地址。单独启动时如修改了端口，请相应设置 Web 的 `LEARNIFY_API_ORIGIN` 和 Agent 的 `LEARNIFY_SERVER_URL`。Server 就绪后，可单独运行 `task check:agent` 检查鉴权和文档工具，无需启动常驻 Agent。该命令不包含在 `task check` 中。

### 创建第一个组织

在主站的 `/admin/login` 使用初始化的平台管理员邮箱和密码登录。进入「组织管理 → 创建组织」，填写组织信息以及首位管理员账号。初始密码只在本次操作中展示，请通过可信渠道交付。组织管理员在 `/login` 登录，修改初始密码后重新进入 `/dashboard`。平台与组织登录状态独立，可在同一个浏览器中同时使用。

生产环境使用 HTTPS。反向代理保持原始 Host，把 `/admin` 和 `/admin/*`（包括 `/admin/api/*`）交给 Web，禁止公网访问原始平台 API 和内部接口。可按管理网络同时限制平台页面和接口。Web 只转发允许的平台路由，使用独立 HttpOnly Cookie。示例见 [Caddy 配置](../deploy/docker/Caddyfile.example)。本地开发可通过 `http://localhost:3000/admin/login` 访问。

升级时同步更新 Server 和 Web。系统新增平台操作日志、会话入口和首次改密标记。旧会话没有入口信息，升级后须重新登录。历史账号不会自动触发改密。新组织的管理员和重置密码的组织用户需要修改密码后才能使用业务接口。停用组织会撤销组织入口会话，重新启用不会恢复旧会话。

![组织管理](images/platform-organizations.png)

也可以在受信网络内通过 Server API 创建组织。下面的脚本在本机调用默认端口，创建一个组织及其首位管理员。先确保是目标实例，账号邮箱互不重复，密码至少 8 位并包含字母和数字。脚本需要 Python 3，密码在终端交互输入。

```sh
python3 - <<'PYTHON'
import getpass, json, urllib.request

def post(path, data, token=None):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request("http://127.0.0.1:8080/api/v1/admin/" + path,
                                 json.dumps(data).encode(), headers)
    with urllib.request.urlopen(req, timeout=15) as response:
        return json.load(response)["data"]

token = post("auth/login", {
    "email": "platform@example.com", "password": getpass.getpass("平台密码 "),
})["accessToken"]
try:
    org = post("organizations", {
        "code": "training", "name": "培训中心",
        "admin": {"username": "manager", "displayName": "培训管理员",
                  "email": "manager@example.com",
                  "password": getpass.getpass("新组织管理员密码 ")},
    }, token)
    print("已创建", org["name"])
finally:
    post("auth/logout", {}, token)
PYTHON
```

请替换示例邮箱、组织名称和编码。编码只用小写字母、数字、下划线和短横线。创建成功后用组织管理员邮箱进入 [管理后台](http://localhost:3000/dashboard)，在人员管理中添加学员。普通学员从 [学员端](http://localhost:3000/learn) 进入。平台管理 API 应限制在可信管理网络。

### 使用预构建镜像

三个镜像都支持 Linux AMD64 和 ARM64。使用 [Compose 示例](../deploy/docker/compose.yaml)部署时，Server 和 Web 共用 `LEARNIFY_VERSION`，也可用 `SERVER_IMAGE` 和 `WEB_IMAGE` 指定完整地址或固定摘要。可选的 Agent 通过 `AGENT_IMAGE` 单独选版。线上部署应固定经验证的版本或摘要，升级前备份数据库和附件。

| 镜像 | 用途 |
| --- | --- |
| `ghcr.io/huabeitech/learnify-server` | Go 业务服务，默认监听宿主机回环地址 8080 端口 |
| `ghcr.io/huabeitech/learnify-web` | Next.js 服务，默认监听宿主机回环地址 3000 端口 |
| `ghcr.io/huabeitech/learnify-agent` | 可选的文档转换和 AI 任务执行器，无需入站端口 |

Server 和 Web 的 [Images 工作流](https://github.com/huabeitech/learnify/actions/workflows/images.yml)会在 `main` 更新后发布 `edge` 和 `sha-<12 位提交号>`。仅修改 Markdown、`docs/`、部署 YAML 或演示启动脚本时跳过发布。PR 只验证。手动运行时可选择 server、web 或 all，默认只验证，在 `main` 勾选 publish 才会推送。单独验证 Web 时也会构建测试所需的 Server。Agent 由独立工作流发布，版本和提交号与主仓库分开。

维护者推送形如 `v1.2.3` 的版本标签后，工作流发布 `1.2.3` 并按版本顺序维护 `1.2`、`1` 和 `latest`。预发布版本如 `v1.2.3-rc.1` 不更新稳定别名。已发布的精确版本不可覆盖。构建过程中产生的 `build-<运行编号>-<架构>` 是单架构中间标签。自动化仅发布镜像，不更新任何已部署环境。

### Agent 配置

官方 Agent 是可选的闭源服务。镜像可从 GHCR 匿名拉取，允许免费自部署和商用。不开启它也能管理题库、导入 Excel、开展练习和考试、阅读图文及 PDF。AI 试卷导入与课程 DOCX 转换需要运行 Agent。镜像使用许可见镜像内的 `/app/LICENSE.txt`。

[部署示例](../deploy/docker/compose.yaml)使用 `ghcr.io/huabeitech/learnify-agent:sha-7df615ed51bf`。镜像包含 Linux AMD64 和 ARM64 两种架构。使用 `openssl rand -hex 32` 生成随机 `AGENT_TOKEN`，Server 和 Agent 必须配置相同的值。模型密钥仅注入 Agent。将下列配置填入部署环境文件，勿提交到仓库：

```dotenv
AGENT_IMAGE=ghcr.io/huabeitech/learnify-agent:sha-7df615ed51bf
AGENT_TOKEN=
AI_ENDPOINT=
AI_MODEL=
AI_API_KEY=
```

| 环境变量 | 用途 |
| --- | --- |
| `LEARNIFY_SERVER_URL` | Agent 访问 Server 的地址。Compose 已配置为 `http://server:8080`，跨主机时使用可信的 HTTPS 地址 |
| `AI_ENDPOINT` | OpenAI 兼容服务的 Base URL，例如 `https://example.com/compatible-mode/v1` |
| `AI_MODEL` | 请求使用的模型名称 |
| `AI_API_KEY` | 服务密钥，免鉴权的接口可留空 |
| `AI_TIMEOUT_SECONDS` | 单次请求超时秒数，默认 90 |

离线部署时，在与目标机器架构一致的联网机器上拉取镜像并用 `docker image save` 导出，传输到目标机器后执行 `docker image load`。在部署环境文件中将 `AGENT_IMAGE` 设为已加载的镜像名，跳过下方 pull 步骤。Server、Web、数据库镜像及模型服务也需要预先准备。

### 课程文档预览

课程的「文档」章节接受 PDF、DOCX，单个原件上限 10 MiB。PDF 可直接阅读。DOCX 上传后由 Agent 在本地调用 LibreOffice Writer 转为 PDF，输出文件上限 32 MiB。转换期间可以保存草稿，预览就绪后才能发布。任务截止时间为上传或重试后 30 分钟。管理端可以下载原件，已加入课程的学员只能读取发布版本的 PDF。定时任务会清理上传已满 24 小时且未被草稿或正式章节引用的文件。

仅做文档转换时，按下方「独立部署与升级」启动 Server 和 Agent，可以同时留空 `AI_ENDPOINT`、`AI_MODEL` 和 `AI_API_KEY`，此时 Agent 只领取文档转换任务。课程转换不调用模型。字体替换可能影响分页和表格排版，发布前可在后台核对预览。

### SCORM 课件（可选）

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

在组织后台课程编辑中添加 SCORM 章节，上传根目录包含 `imsmanifest.xml` 的 ZIP。支持 SCORM 1.2 和 2004 基础运行时，多个学习单元按清单顺序展示。复杂编排和依赖外部网络的资源不在支持范围内。各课件共享播放器源，只导入可信来源的包。预览不会写入学习记录。发布前确认每个单元均能上报所选的完成或通过状态，单纯达到学习时长不会完成章节。需要考试合格时选择「课件考核通过」。续学位置取决于课件主动保存的信息。成绩由课件脚本上报，不宜作为高风险考试的唯一凭据。

#### AI 生成课件

启用 SCORM 后，同时升级 Server、Web 和支持 `courseware.generate` v5 和 `browser` 能力的 Agent。结构化课件由内置播放器在隔离的 iframe 中渲染，反向代理需保留播放器的 Content-Security-Policy 响应头。Agent 复用文本模型，需支持 JSON 输出，流式回复使用 Chat Completions 接口。PDF 提取需要 Poppler，DOCX 还需要 LibreOffice。无可用 Agent 时仍可上传 ZIP。

升级前先等待在途的旧版生成任务结束。Agent 启动时用内置示例做双端试学，环境不满足时不领取课件任务。通过 `agent -check` 检查鉴权、文档转换和浏览器，确认能力列表包含 `browser`。Linux 镜像内置 Chromium 和 Playwright，沿用部署文件的非特权用户、资源限制和命名空间配置。每次验证创建离线环境，仅挂载只读浏览器文件系统和临时目录。不要传入 Docker 套接字、额外挂载宿主目录或使用特权模式。

升级前备份数据库和附件存储。制作台只接受第 4 版结构化源稿，不转换旧版源稿。需要保留的旧作品请提前导出 ZIP。升级不会自动删除历史数据，已使用的课件包、已发布课程和学习记录仍可使用。

可选配置 Agent 的 `AI_IMAGE_ENDPOINT`（接口根地址，含版本路径）、`AI_IMAGE_MODEL` 和 `AI_IMAGE_API_KEY`。画图服务会收到画面描述和风格，需支持 `POST /images/generations`，在 `data[].b64_json` 返回 PNG 或 JPEG。无服务或缺图时按无图版式呈现，其余课件功能可正常使用。

对话和版本按组织、创建人保存。模型可收到当前课件、资料文字、截图、文档插图页、引用、最近十轮对话和两种宽度下各页的截图。上传图片及图文资料需使用支持视觉输入的模型。资料按需保存在任务检查点，使用的图片嵌入课件包。请按组织数据要求选择模型和存储权限。详见[课件制作说明](AI生成课件.md)。

### 试卷 AI 导入

在组织后台「考试管理 → 试卷导入」一次提交同一份试卷的题面、答案和解析。上传时不用指定文件角色。支持最多 10 个 DOCX 或 PDF，每个不超过 10 MiB，合计不超过 50 MiB，可另贴一段文本。后台处理结束后由创建人校对、保存、预览和发布。发布会同时写入题库和试卷，考试须另行创建。

#### 运行多模态 Agent

所有试卷导入都由 Agent 执行。业务记录与 AI 任务一一关联，原件按上传顺序登记。扫描版和文字版 PDF 使用相同的页面读取工具。Excel 题库导入独立运行。

1. 在 Server 配置 PostgreSQL 和 Storage。单机可用持久化的 Local 目录，多个 Server 实例须访问同一份文件，可使用 OSS。服务启动时按现有模型初始化任务、工作空间和题图记录。**切换默认存储后要保留原来的配置、目录或 Bucket**，已登记对象仍按原驱动及对象键读取和删除。已发布素材可继续使用原物理位置，不能按工作空间路径批量过期。
2. 在 Agent 配置 `AI_ENDPOINT`、`AI_MODEL`、`AI_API_KEY`。模型需支持 OpenAI 兼容的多轮工具调用、图片输入和 JSON 对象响应。Agent 会将原文、页图和裁图发送给所选服务，请提前确认资料允许交给该服务处理。请先用允许发送的样卷验证所选服务，实际导入会产生模型用量。
3. 官方镜像内置 Poppler、LibreOffice Writer、bubblewrap、prlimit 和字体。宿主机需要支持非特权用户命名空间。额外的中文和数学字体需按使用许可安装。
4. 按下方命令先启动 Server，再执行 Agent 自检，验证内部 API、鉴权、模型配置、临时目录和 PDF、Word 渲染。自检不调用模型、不注册实例、不领取任务。通过后再启动 Agent。为每个执行槽位预留可写的私有临时目录，当前按 256 MiB 巡检临时文件总量。Linux 转换子进程的地址空间上限为 2 GiB，单文件 64 MiB，单次转换超时 35 秒。上线前用实际样卷测量服务内存、磁盘和模型开销。
5. 从「导入记录」检查已读页数、已保存题数、原件和待核对项。失败后重试会复用已提交的批次。遇到部分材料无法读取时，负责人可选择重试或明确忽略失败材料后继续。

`AGENT_NAME` 和 `AGENT_CONCURRENCY` 配在 Agent，所有 `AI_AGENT_*` 限额配在 Server。

| 环境变量 | 默认值 | 含义 |
| --- | ---: | --- |
| `AGENT_NAME` | 主机名 | 实例展示名。每次进程启动分配独立 UUID |
| `AGENT_CONCURRENCY` | 1 | 单个 Agent 进程的执行槽位，增加时同步调整内存和临时盘 |
| `AI_AGENT_MAX_CONCURRENT` | 1 | 同一组织跨实例可同时运行的任务数 |
| `AI_AGENT_MAX_MINUTES` | 45 | 单次执行时限，单位为分钟 |
| `AI_AGENT_MAX_MODEL_CALLS` | 240 | 每项任务累计模型请求次数，包含重试 |
| `AI_AGENT_MAX_TOOL_CALLS` | 360 | 每项任务累计工具调用次数 |
| `AI_AGENT_MAX_TOKENS` | 1500000 | 按模型返回的输入和输出用量累计，达到阈值停止后续调用 |
| `AI_AGENT_MAX_PAGES` | 200 | 全部资料页或文本片段总数，单份视觉文档最多 200 页 |
| `AI_AGENT_WORKSPACE_MIB` | 128 | 单个工作空间自有文件的总配额，单位为 MiB |

#### 独立部署与升级

Server 独占 PostgreSQL 与附件存储，负责授权、任务调度、用量记录、草稿、发布和清理。Agent 主动向 `LEARNIFY_SERVER_URL` 请求任务，使用任务租约下载原件、上传素材和提交检查点。Agent 只需访问 Server 和模型服务，无需数据库、对象存储凭据、附件卷或入站端口。公网反向代理只转发 `/api/`，将 `/internal/v1/` 限制在可信网络，跨主机传输使用 HTTPS。

Compose 默认启动 Server 和 Web，跳过 Agent。即使未启用 Agent 也需生成随机的 `AGENT_TOKEN`，可省略模型配置。需要 Agent 时，在 Server 就绪后显式指定 `agent` 服务或启用 `--profile agent`。每个 Agent 可独立增减实例。停机时预留 30 秒，Agent 先停止领取，等待 10 秒后取消仍在执行的请求，尝试交还任务。异常退出由后续实例等租约过期后接管。已确认的进度和结果保存在 Server。请求超时后按相同操作标识重发，避免重复提交或重复计费。

[Compose 示例](../deploy/docker/compose.yaml) 使用外部 PostgreSQL。部署环境文件中填写容器可访问的 `DB_DSN`、管理员、存储、`AGENT_TOKEN` 和模型配置。Compose 按服务注入变量，只有 Server 挂载附件卷。命令在仓库根目录执行。

如果 Docker 宿主机启用了 AppArmor（例如 Ubuntu 24.04），请先在宿主机执行 `sudo apparmor_parser -r deploy/docker/learnify-agent.apparmor`，为文档转换加载[专用规则](../deploy/docker/learnify-agent.apparmor)。随后在下方涉及 Agent 的每条命令中，紧跟 `-f deploy/docker/compose.yaml` 加上 `-f deploy/docker/compose.apparmor.yaml`。宿主机重启后需重新加载该规则，或将其安装到系统的 AppArmor 配置目录以便随系统加载。

```sh
docker compose --env-file /path/to/deploy.env -f deploy/docker/compose.yaml up -d server web
# 仅在需要 Agent 时继续。先确认 /api/v1/system/health 正常。
docker compose --env-file /path/to/deploy.env -f deploy/docker/compose.yaml pull agent
docker compose --env-file /path/to/deploy.env -f deploy/docker/compose.yaml run --rm --no-deps agent -check
docker compose --env-file /path/to/deploy.env -f deploy/docker/compose.yaml up -d agent
```

Agent 镜像随附转换工具、中文和数学字体。示例使用非 root 用户、只读根文件系统、独立 tmpfs 和专用 [seccomp 规则](../deploy/docker/agent-seccomp.json)，允许 Bubblewrap 在非特权用户命名空间内创建隔离挂载。宿主机仍须支持非特权用户命名空间。更换宿主架构、内核或基础镜像后复跑自检和实际样卷。不要用特权容器或取消隔离解决自检失败。

#### 调度与排障

- `ai_worker` 每 15 秒上报，60 秒无心跳不再参与可用性判断。检查 `status`、`agents`、`capabilities`、`running_count`、`capacity` 和最近心跳。离线记录保留 7 天。正在执行的任务每 30 秒续租，有效期 180 秒。
- `text` 支持粘贴和简单 Word，`pdf` 需要 Poppler，`docx` 还需要 Writer。所有资料必须由同一个匹配类型和版本的实例处理。能力不全的实例以 `degraded` 状态运行，每分钟复检。若工具运行时失效，任务交还并重新自检。忙碌时正常排队，没有合适实例时拒绝新提交和重试。原任务保留，服务恢复后在有效期内自动继续。
- 用 `ai_task_run.worker_id` 关联执行实例。模型自检仅校验配置，凭据、限流及多模态能力需用专用样卷验证。

原件由导入记录持有。校对稿和原件保留 30 天，保存草稿会续期。发布时仅接管实际引用的图像，提交成功后通知清理器回收其余临时对象。清理器启动时及每 5 分钟扫描到期记录，失败时保留对象位置并退避重试。未完成登记的输入会在一小时后进入兜底清理。排障时可按 `paper_import.ai_task_id` 查看 `ai_task_run` 的耗时、调用次数和用量，按 `ai_workspace.status`、`cleanup_at` 和 `failures` 检查积压。

若要复验并发上传及多实例互斥，可对专用 PostgreSQL 测试库设置 `LEARNIFY_AGENT_TEST_DSN`，运行 `go test -race -count=1 ./server/internal/services/aitask ./server/internal/http/handler/agent`。并发测试会创建独立的随机 schema，结束时删除该 schema。未指定测试库时跳过这项测试。

## 管理流程

首次启动只初始化平台管理员和全局权限目录。平台管理员调用创建组织接口时，系统才创建组织、首位组织管理员和组织内置的 `admin` 角色。随后，组织管理员登录工作台，在「人员管理」新增用户，在「权限管理」创建角色并勾选权限，再回到用户列表分配角色。普通用户固定属于一个组织。平台管理员可选绑定一个组织，通过组织入口按该组织角色授权。

组织用户可用用户名或绑定邮箱配合密码登录，邮箱选填。登录时去掉账号首尾空白，按原大小写精确匹配。若用户名与另一位用户的邮箱相同，优先匹配用户名，邮箱所属用户请使用自己的用户名。忘记密码时请联系组织管理员重置。密码以 bcrypt 哈希保存，会话只保存 token 哈希，登录尝试写入 `login_credential_log`。

## 第三方登录

服务端包含企业微信、钉钉、飞书对接逻辑。当前 Web 登录页面支持用户名或邮箱加密码登录，第三方账号登录需完成前端接入和具体应用的联调后再启用。

服务端预留 `AUTH_EXTERNAL_LOGIN_ORIGIN`（部署的 HTTPS 源地址）、`AUTH_EXTERNAL_LOGIN_KEY`（32 字节随机密钥的 Base64 表示，可用 `openssl rand -base64 32` 生成）。所有 API 实例需共用同一密钥。备份数据库时也应妥善备份密钥。回调路径为 `/api/v1/org/auth/external/callback`。

## 维护题库与试卷

负责人可按知识点维护题目，手动录入或批量导入，再选题组卷并导出 PDF。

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

## 数据库初始化与验证

服务启动时通过 GORM `AutoMigrate` 同步表结构，补齐内置权限，执行已注册的版本化迁移，再按配置初始化平台管理员。多个实例通过 PostgreSQL 事务锁串行执行初始化。迁移框架保留执行历史，跳过成功版本，失败步骤回滚并在下次启动时重试。已有管理员的密码不会被启动配置覆盖。

- 变更模型后运行 `task gen:orm`。变更枚举或权限目录后运行 `task gen:enums`。
- 后端检查运行 `task check:go` 和 `task test`。
- Web 使用 Next.js。运行时将 `LEARNIFY_API_ORIGIN` 设为 Web 进程可访问的 Go 服务源地址，默认 `http://127.0.0.1:8080`。执行 `task build:web` 构建，再用 `pnpm --dir web start` 启动。在构建时需要访问 Google Fonts。修改代理目标后重启 Web 容器或进程即可。
- 独立部署示例包含 Server、Web 与可选的 Agent。请另行部署数据库、TLS 入口与备份。Next.js 会代理 `/api/v1/`，对外入口应限制 `/api/v1/admin/`，不要把内部 Agent 接口暴露给浏览器。上线前用独立环境验证权限、附件读写、备份恢复和升级流程。

开发约定见[技术规范](技术规范.md)。

## Go 代码格式化

首次使用时安装格式化工具，并确保 Go 的二进制安装目录已加入 `PATH`。

```bash
go install github.com/segmentio/golines@v0.13.0
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2
```

在仓库根目录运行 `task fmt:go` 应用格式，提交前运行 `task check:go` 检查差异。行宽目标为 100 列，导入由 `goimports` 整理，生成文件跳过格式化。安装 VS Code Go 扩展后，手动保存 Go 文件会自动格式化并整理导入。

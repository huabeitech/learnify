# Learnify 开发规范

## 平台职责划分

| 入口 | 访问对象 | 职责 |
| --- | --- | --- |
| `/` | 公开访问 | 跳转至组织账号登录页 `/login`。 |
| `/learn` | 已登录的组织学员 | 学习课程、完成练习和考试，查看个人学习记录与维护账户。 |
| `/dashboard` | 拥有相应权限的组织管理人员 | 管理组织成员、权限、培训内容、考试和统计。 |
| `/admin` | 平台管理人员 | 管理组织与平台级数据，使用独立的平台管理员身份。服务端入口为 `/api/v1/admin`。 |

[官网](https://learnify.huabei.pro/) 由 learnify-website 独立部署。学员端和组织管理端由同一个 Next.js 应用提供。学员端和组织管理端共用组织账号体系，服务端按接口校验组织身份和管理权限。平台管理员通过 `/admin/login` 使用邮箱登录，Web 通过 `/admin/api/` 调用平台服务。平台运营入口保持独立，并从官网导航中省略。

匿名用户访问学员页面或组织管理页面时，统一进入 `/login`。登录成功后返回本应用内原本要访问的页面。普通学员访问管理工作台时收到权限提示并返回学员端。

原先位于根目录下的 `/courses`、`/practice`、`/exams`、`/user` 及其子路由跳转到 `/learn` 下的对应地址，保留查询参数。组织业务 API 继续使用 `/api/v1/org`。

## 领域术语

- `Organization` 统一称为「组织」，是业务数据和权限的隔离边界。界面、接口提示、操作日志、导入导出、代码注释和文档均使用这一称呼。描述多租户架构和隔离机制时可使用「租户」。
- 平台管理员在「组织管理」中创建组织。组织管理员在组织管理端管理组织成员、部门和角色。学员使用组织账号登录学员端。
- `Department` 称为「部门」，是组织内部的层级节点。部门树可称为「组织架构」。名称、筛选项和表头按实际字段区分「组织名称」和「部门名称」。

## 服务端结构

根目录 `go.work` 只加载 `server` 和 `shared`。跨进程请求和响应定义在 `shared/agentapi`，试卷输入与批次定义在 `shared/paperimport`。通用题型、答案、试题正文 Schema 和公式规则统一放在 `shared/question`。共享模块仅放协议和纯规则。

Agent 为独立的出站 Worker，通过内部 HTTP 接口领取任务。Agent 只读取自己的配置，禁止访问数据库、对象存储和 Server 附件目录。Server 不导入 Agent，双方约定的接口变更应考虑镜像版本兼容。

本地如有独立的 `agent/go.mod`，`task setup`、`task dev`、`task test`、`task fmt`、`task check` 和 `task build` 会自动包含它。Agent 使用自己的工作区，包含当前模块与 `../shared`。单独检查请用 `go -C agent test ./...` 和 `go -C agent vet ./...`。不要将它加入根目录的 `go.work`。不要在公开仓库提交其源代码或子模块引用。

HTTP 服务使用 Gin，持久化使用 GORM 和 GORM Gen，数据库优先选用 PostgreSQL。服务端代码放在 `server/` 下，按以下职责组织。

| 目录（相对 `server/`） | 职责 |
| --- | --- |
| `cmd/server` | HTTP 服务入口，负责初始化数据库、业务调度及持久化资源清理 |
| `internal/http/handler/agent` | 内部 HTTP 路由和任务注册，独立服务身份鉴权，与三端用户入口隔离 |
| `internal/services/aitask` | 任务、租约、执行回执、预算和工作空间。业务模块提供授权、任务输入、批次保存与状态同步 |
| `cmd/gormgen` | 生成 GORM Gen 查询代码 |
| `internal/bootstrap` | 启动时同步 GORM 表结构、补齐内置权限、执行已注册的迁移并初始化平台管理员 |
| `internal/config` | 加载配置并提供进程内读取入口 |
| `internal/http` | Gin 路由、中间件、参数解析和响应处理 |
| `internal/pkg/dto` | API 请求、响应及跨层传输对象 |
| `internal/pkg/httpx` | HTTP 路径参数、JSON 响应写入、状态码转换、业务码和错误 |
| `internal/pkg/httpx/params` | 请求体解析、查询参数校验、列表筛选和分页参数读取 |
| `internal/services` | 业务规则和数据操作，每个持久化实体的服务放在独立文件中 |
| `internal/renders` | 将 service 返回的模型装配为响应 DTO，包括关联查询和展示字段转换 |
| `internal/model` | GORM 模型和迁移模型注册表 |
| `internal/repositories` | GORM Gen 生成的类型安全查询对象 |
| `internal/migration` | 注册、执行版本化迁移并记录执行结果 |

Handler 解析参数后调用 service，涉及关联数据或展示字段时交给 renders 装配。数据库访问由对应业务包负责，handler 不直接访问数据库。HTTP 响应使用 DTO，避免直接序列化 GORM 模型。

请求作用域通过参数传给 service、renders 和后台任务。使用包级默认 service 实例时，不得把当前请求的状态写入实例。需要后台任务时，Cron 注册放在 `internal/scheduler`，入队、分发和消费放在服务内的 `internal/task`。

## 配置加载

- 本地配置统一放在 `server/config/.env`。默认值由 `internal/config` 提供，运行服务时可通过 `-config` 指定 YAML 文件，示例见 `server/config/config.example.yaml`。Git 忽略本地的 `server/config/.env` 和 `server/config/config.yaml`。
- 加载当前工作目录和配置文件所在目录中的 `.env`，支持通过 `ENV_FILE` 指定文件。环境变量优先于 YAML，变量名使用无项目前缀的大写下划线形式，例如 `SERVER_PORT`、`DB_DSN`。
- 入口完成 `config.Load` 后调用一次 `config.SetCurrent(&cfg)`。业务包通过 `config.Current()` 读取配置。初始化前调用会触发 panic，运行期间不修改配置。
- 新增配置项时，同步更新配置结构体、默认值、环境变量映射和 `config.example.yaml`，并为关键加载行为补充单元测试。若需初始化管理员，密码由部署方配置，不提供固定默认值。

## 数据模型、迁移与查询

1. 表名使用单数，如 `user`。Go 字段名应按 GORM 默认命名策略直接对应数据库列，如 `CreatedAt` 对应 `created_at`。不要用 `gorm:"column:..."` 掩盖命名差异。
2. 所有持久化模型都注册到 `internal/model/models.go` 的 `Models` 列表。项目上线前，表结构变更直接修改 GORM 模型，由 `AutoMigrate` 建表并同步其支持的变更。需要额外调整表结构或数据时，直接在本地开发库处理。**只有需求方明确要求时，才编写版本化 migration。**
3. 模型字段或表结构变更后，先重新生成 `internal/repositories` 下的 `*.gen.go`，再调整业务调用。生成文件禁止手工编辑。
4. 增删改查使用 `repositories.Use(db)` 返回的查询对象。条件、排序和聚合使用类型安全的字段表达式；更新使用 `UpdateSimple`，创建和批量插入使用 `Create`、`CreateInBatches`。
5. 只有 GORM Gen 难以可靠表达的查询才使用手写 SQL，例如窗口函数或数据库专有函数。将手写部分限制在必要范围内，就近注释原因并绑定输入参数。
6. 评审时重点检查 `Where("`、`Order("`、`Joins("`、`Model(&`、`Updates(map[` 等写法，能用生成字段表达的改用 GORM Gen。
7. 模型有 `ID` 时将其放在首位，复合主键的字段集中放在开头。其后按组织归属、业务关联、业务内容和状态等组织相关字段，创建、更新、删除等审计字段放在末尾。新增字段放入对应业务组，调整顺序时核对联合索引列顺序。
8. 每个模型字段都在声明行尾使用中文单行注释，放在类型或结构体标签之后，例如 `Name string // 组织名称`。注释直接说明字段含义，省略字段名。时长等数值注明单位，特殊取值说明其含义。使用 `gofmt` 统一对齐。

### 表间关联

- 本约定对所有开发者和 AI 编码助手生效。数据库表之间只保存关联 ID，不创建数据库外键约束。模型及迁移均不得生成外键，也不得依赖数据库的级联更新或删除。
- 业务服务在写入关联时校验目标记录存在、属于同一组织，并满足对应业务规则。一次操作涉及多张表时，事务覆盖必要的校验与写入；存在并发删除或状态变更时，采用相应的锁或原子条件保证一致性。
- 删除或停用记录时，由业务服务按业务规则检查引用并处理相关记录。仍按查询和数据规则设置主键、唯一约束和索引。

## 文件存储

- Local 和 OSS 共用 `internal/storage` 生成的 ObjectKey，格式为 `环境/模块/用途/组织ID/YYYY/MM/UUID.扩展名`。用户头像为全局资源，省略组织 ID。
- 共享 Bucket 时为每个部署设置 `APP_ENV`。默认 development，development/dev 写入 `dev/`，test/testing 写入 `test/`，production/prod 写入 `prod/`。未知环境启动失败，读写和删除仅允许当前环境前缀。
- 业务层校验内容并指定用途，组织 ID 取自服务端组织上下文。头像用 `user/avatar`，课程封面和课件用 `course/cover`、`course/material`，试题和试卷导入用 `question/import`、`paper/import`。新增用途时在 storage 包登记允许的扩展名。
- 数据库保存存储类型和完整 ObjectKey，原始文件名仅作附件元数据。访问 URL 使用业务标识，读取前校验权限和归属。课程封面由课程和未发布的修改分别保存，不登记为附件。

## 公开资源

服务端提供的免鉴权资源统一注册在 `/api/v1/assets/` 下，例如试题展示样式 `/api/v1/assets/question-view.css`。

## JSON API

- 所有成功和错误响应均包含 `code`、`message`、`data`。成功业务码为 `0`，无数据时显式返回 `"data": null`。
- HTTP 状态码表达协议语义，业务码使用 `httpx` 包中的常量。创建成功返回 HTTP 201。
- 所有响应字段（含嵌套对象）均使用显式 `json` 标签，字段名采用 `camelCase`。
- 普通成功响应使用 `httpx.WriteJSON`，需要指定状态码时使用 `httpx.WriteHTTPStatusJSON`。业务错误通过 `httpx.NewError` 或 `httpx.NewErrorData` 返回，由 Gin 路由的统一错误处理逻辑写入响应。
- `*httpx.CodeError` 已实现 `error` 接口。可预期的业务失败在发生处直接返回带业务码的错误，handler 原样返回。统一错误入口识别被包装的 `CodeError`，兜底处理数据库记录不存在和唯一约束冲突；未知异常统一记录请求上下文并返回通用 500 提示。
- 请求体使用 `params.ReadBody`，要求单个 JSON 值的接口使用 `params.ReadJSON`，该方法不限制请求体大小。路径 ID 使用 `httpx.GetPathUint64` 或 `httpx.GetPathUUID`。
- 接口测试覆盖正常请求及适用的参数错误、未登录、无权限、资源不存在场景，同时检查 HTTP 状态和响应体格式。

### 列表分页

列表 API 统一使用服务端页码分页。后端由 `params.NewQueryParams(c).Page()` 读取 `dto.PageQuery`，使用 `dto.PageResult[T]` 返回结果，前端使用共享的 `PageQuery`、`PageResult<T>` 和 `pageURL`。

- GET 请求通过 `page` 和 `pageSize` 指定页码和每页条数。省略时分别默认 1 和 10，`pageSize` 允许 1–100。空字符串、非整数、零、负值和超出允许范围的值返回 HTTP 400、业务码 `40000`。已有的 `/api/v1/admin/organizations` 在省略 `pageSize` 时保留 20 条的兼容默认值。
- 业务筛选条件通过独立的查询参数传递，例如 `keyword`。需要类型转换的过滤项由 handler 通过 `params.Filter` 显式声明并校验，再将类型化参数传给 service，由 service 用 GORM Gen 字段表达式构造查询。服务端先应用组织范围、权限和业务筛选，再统计总数和取页。排序必须稳定，排序值可能重复时用唯一 ID 作为次级排序。数据库列表优先在查询层执行分页，关联数据只装配当前页。
- 成功响应的 `data` 统一为 `{ "items": [], "total": 0 }`。`items` 是当前页记录，空页返回空数组。`total` 是满足相同查询条件的总记录数。请求的页码超过最后一页时，返回空数组和实际总数。
- 页面使用服务端返回的 `total`，并根据当前页码和每页条数发起请求。搜索、筛选或每页条数变化时回到第 1 页。删除或数据变化导致当前页超出范围时，请求最后一个有效页。界面须处理加载、空结果和错误重试。
- 已完整取得的导入预览、单次导入的行结果可使用前端本地分页。目录树、用于计算完整选择集合的引用数据和全量导出按各自用途提供数据。

## Web 客户端

界面设计、组件选型和设计稿评审遵循[DESIGN.md](DESIGN.md)。当前 `web/` 的管理页面按下面的 Next.js 约定开发。

### 当前 Next.js 管理页面

- `web/app/` 定义路由，`/dashboard` 是当前组织管理工作区，登录入口为 `/login`。使用 React、TypeScript、Tailwind CSS 和本地 shadcn/Base UI 组件。需要状态、事件或浏览器 API 的组件声明 `"use client"`。
- 业务表单、权限判断和资源操作放在 `web/features/<功能>/`。跨页面组件放在 `web/components/`，通用 Hook 放在 `web/hooks/`。页面通过 `web/api/client.ts` 的 `request` 调用组织接口，请求层负责认证、会话失效和响应解包。
- 新建常规分页表格优先使用 [DataGrid](web/components/data-grid/data-grid.tsx)，配置稳定的行键和列，通过 `filters`、`actions` 提供筛选和操作。既有列表可继续使用 [DashboardListPage](web/components/dashboard/list/dashboard-list-page.tsx)，其中 `renderContent` 支持自定义内容。自定义布局可直接使用 [useDashboardPagedList](web/hooks/use-dashboard-paged-list.ts) 和 [ListPagination](web/components/list-pagination.tsx)。公共组件通过参数接受业务文案和回调。
- 点击搜索才生效的表单区分输入值和已提交条件。刷新保留当前条件，搜索和每页条数变化回到首页。加载失败在列表位置提供重试，空态区分没有记录和没有匹配结果。
- 需要搜索的选择框复用 OptionCombobox。编辑、详情和选择器等业务弹窗复用 ProjectDialog，长正文在弹窗内滚动。提交期间防止重复操作，服务端确认成功后关闭，失败时保留输入。删除或移出操作的确认文案写明对象及后果。
- 修改公共组件后运行 `pnpm typecheck` 和 `pnpm lint`。在实际页面或测试页面验证桌面和窄屏布局、键盘操作和焦点。涉及数据的改动覆盖加载、有数据、无匹配、失败重试和成功刷新。

### 组织账号登录

学员端和组织管理端共用 `/login`。通过 `POST /api/v1/org/auth/login` 提交 `account` 和 `password`。先在可进入组织端的用户范围内精确匹配用户名，未找到时再匹配邮箱。用户被停用、组织停用或密码错误时不切换身份重试。原有 `email` 字段只匹配邮箱，不能与 `account` 同时提交。平台管理员在 `/admin/login` 仅使用邮箱登录。平台页面位于 `web/app/admin`，使用 `web/features/admin/api.ts` 请求 `/admin/api/`。由 Web 服务端持有平台 API 的代理逻辑，原始 `/api/v1/admin` 仅对受信网络开放。登录会话按平台、组织入口校验。登录请求不附带已有会话，凭据错误不清除已有会话。

### 消息对话框

- 学员端和组织管理端统一从 [@/components/dialog](web/components/dialog/index.ts) 导入。需要用户阅读的提示用 `await dialog.alert("提示正文")`。普通成功反馈用 Toast，页面内错误用 Alert。
- 确认操作用 `await dialog.confirm({ title, content, confirmText })`，取消和 Escape 返回 `false`。正文必填，说明对象、后果或下一步。危险操作使用 `type: "danger"`。
- 接口操作传入 `loadingText` 和异步 `onConfirm`。回调完成后关闭，抛错时保留对话框并显示可重试的错误。回调内不要吞掉错误或再次等待全局对话框。
- 在业务弹窗内做二次确认，或需要倒计时、第三个操作、表单校验时，将 `MessageDialog` 按条件挂载在当前页面或父弹窗内，由调用方控制关闭。开考时在点击事件中预先打开窗口。刷新或关闭浏览器的离开提醒继续通过 `beforeunload` 处理。

### 表单验证

当前 Next.js 客户端新增或重构有保存、登录等提交动作的业务表单时，统一采用 React Hook Form 管理表单状态，通过 `@hookform/resolvers/zod` 接入 Zod，复用本地 shadcn 的 `FieldGroup`、`Field`、`FieldLabel` 和 `FieldError`。普通列表筛选沿用现有查询约定。

- **规则归属**。表单 schema 与功能代码放在 `web/features/<功能>/`。创建和编辑共用相同的字段规则，按提交动作补充差异。暂存按草稿要求校验，发布按发布要求校验。服务端独立验证输入、权限和业务状态，唯一性等依赖数据库的规则以写入结果为准。
- **验证时机**。首次提交时检查所有适用字段，按页面顺序聚焦第一处错误。普通字段提交后随修改复验。试题选项等需要连续编辑的字段组在编辑时清除该组旧错误，下次保存时检查完整性。切换题型或条件分支后，只校验和提交当前适用的字段。
- **控件接入**。原生输入使用 `register`，受控选择器、组合框和富文本编辑器使用 `Controller` 对接值、变更、失焦及可聚焦元素。使用稳定的字段标识关联标签、控件和错误。无效时在 Field 设置 `data-invalid`，在实际交互控件设置 `aria-invalid`，通过 `aria-describedby` 关联当前说明和错误。
- **错误反馈**。每个字段优先展示一条可执行的中文提示，如“请输入知识点名称”。跨字段规则把错误放在用户可修正的字段或字段组。服务端返回可识别的字段错误时映射至对应字段；网络异常、权限变化及无法定位到字段的业务错误显示在表单级反馈区。保留输入，允许修正或重试，提交期间防止重复请求。
- **验收**。覆盖空值、规则边界、条件字段切换、失败后修正和再次提交。键盘提交后应能直接修改首个错误字段；弹窗内应滚动到错误位置，读屏可从控件获取错误文字；服务端失败后保留输入，成功后再关闭弹窗。

参考 [shadcn 表单指南](https://ui.shadcn.com/docs/forms/react-hook-form) 和 [Field 组件](https://ui.shadcn.com/docs/components/base/field)。

### 学员端 UI 规范

- 课程学习阅读页 `/learn/courses/learning/:id?read=1` 使用独立的 `CourseReaderLayout`（header、章节栏、正文及 TOC），不套用 `PortalLayout`。课程动态详情路由位于 `web/app/(workspace)/learn/(protected)/courses/[scope]/[id]/page.tsx`，按阅读参数选择独立学习框架或门户详情框架；沿用上层登录校验与共享账户菜单。课程列表仍使用门户布局。
- 学员端门户共用 `web/features/portal/layout.tsx` 的 `PortalLayout`，与 `/dashboard` 工作区分开。学员首页、课程、练习和考试共用 `web/app/(workspace)/learn/(protected)/(learner-lists)/` 布局。入口集中维护在 `navigation.ts`，桌面左栏和窄屏抽屉复用 `PortalNavigation`。
- 使用 **shadcn/ui + Tailwind CSS**，基础交互组件复用 `web/components/ui/`。新增组件沿用 `web/components.json` 的配置。图标使用 Lucide。
- 页头高 56px，页头、主内容区和页脚统一使用 `container mx-auto px-3 md:px-4`。学习导航在 1280px 起占左栏 220px，栏间距 10px，更窄时使用左侧 Sheet。课程范围、分类、搜索保留在主内容区，记录页复用原有地址和查询参数。
- 学员端、Dashboard 和 Admin 的配色与默认圆角集中在 `web/app/theme.css`。两个管理端共用[管理端工作区](DESIGN.md#管理端工作区)样式。学员端沿用 bbs-go 蓝色主色和淡色渐变，圆角上限为 `rounded-md`（8px）。门户布局样式在 `web/features/portal/portal.css`，学习导航默认透明、悬停弱灰，通过 `aria-current` 标识当前页并应用 `nav-selected-bg` 浅蓝背景和 `nav-selected-text` 蓝色文字。各端复用 `AccountThemeMenu` 和根级 ThemeProvider，共享 `learnify-theme` 偏好，页面和浮层支持浅色、深色和跟随系统。
- 只初始化框架的页面留空，避免示例数据、说明性占位文字和空侧栏。登录入口复用 `/login?redirect=...`，保留来源路径、查询参数和锚点；成功后只回跳到站内已允许的页面。未指定回跳地址或地址无效时，有后台权限的用户进入 `/dashboard`，其余用户进入 `/learn`。已登录用户访问登录页遵循相同规则。前台与 dashboard 共用根布局的 `AccountProvider`、同一 access token 和 `/auth/me` 用户资料。登录、退出和跨标签页的 token 变更同步更新用户状态；资料更新沿用 `profileUpdatedEvent`。业务根路径 `/` 跳转到 `/login`，学员端和 dashboard 要求登录。前台账户菜单显示头像、姓名，个人中心进入学员端 `/learn/user` 独立首页（dashboard 仍使用 `/dashboard/profile`）；退出成功后受保护页面回到带来源的登录页。

### 管理端考试记录

- `/dashboard/exams/records` 使用共享 DataGrid，每次开考一行，按开考时间和记录 ID 倒序分页。本组织具有 `exam:results` 或 `exam:grade` 权限的人员可查看列表和答卷详情。暂存评分及完成阅卷需要 `exam:grade` 权限，服务端用阅卷修订号检查并发修改。支持学员姓名或账号、考试名称、作答状态、待阅卷、通过结果和开考日期范围组合查询，姓名和部门取发布名单快照。
- 开考日期按浏览器本地日期选取，接口 `GET /api/v1/org/training/exam-records` 接收带时区的 `from`（包含）和 `until`（不包含）。作答中的记录展示已保存进度，已交卷记录可逐题查看答案与得分。
- [正式考试防作弊](GUIDE.md#正式考试防作弊)支持按作答编号、交卷方式和复核状态筛选。切屏明细与窗口接管历史仅在交卷后对 `exam:results` 开放。复核意见另需 `exam:integrity`，使用独立修订号防止重复提交，禁止自审。应考名单内的人员在整场截止前不能从管理端查看答卷内容、阅卷或复核。
- 原始离开与接管记录在整场截止 90 天后分批清理，待复核和需跟进的答卷延后至完成。保留汇总、交卷方式和复核意见。复核不影响评分、最高分和可用考次。

### 学员端考试

- 学员练习和考试列表使用 `group=active|other` 分别请求两组数据，两组各自按页码分页。处于开放时段的考试、可继续作答的进行中练习按截止时间升序排列。点击「加载更多」时追加同组下一页，并保留已有条目。
- 学员从门户 `/exams` 和 `/exams/:id` 查看考试。正式作答和交卷回执使用独立路由 `/exams/:id/attempt`，由应用根布局提供登录状态和主题，页面省略门户顶栏和页脚。学员端使用独立的 `/api/v1/org/exams` 学员接口。列表按当前组织、发布时的本人名单和考试启用状态筛选。待开放考试可查看详情，已结束考试可查询本人成绩。管理接口继续沿用 `/api/v1/org/training/exams` 和原有权限。
- 开始考试和继续考试共用独立作答窗口。开始考试在确认时预先打开窗口，服务端开考成功后载入答卷。继续考试直接打开已有答卷。作答期间关闭窗口或刷新时，由浏览器显示离开确认。交卷后或考试到期时移除确认，离开页面仍继续计时。
- 正式开考生成个人卷，重复开考请求沿用原次数。作答页面复用练习的答题工作区和移动端答题卡，逐题自动保存，支持改选答案。服务端按修订号保护已保存答案。个人有效截止取单次时限和整场截止的较早值，倒计时使用服务端返回的时间，后台定时结算到期答卷。整场截止且本次答卷完成评分后，学员可查看成绩。作答接口仅提供作答所需的题面及本人答案。
- 新发布考试冻结防作弊规则，原有已发布考试保持原规则。指定卷可打乱题序，按规则抽题保留分组。仅明确允许的单选和多选题可打乱选项，个人卷保存最终顺序，评分使用选项 ID。水印使用名单脱敏姓名和作答编号。
- 新发布考试的作答窗口通过 `POST /api/v1/org/exams/:id/attempts/:attemptId/window` 打开、确认接管、检查状态和提交离开记录。取卷与写入使用 `X-Exam-Window` 校验当前窗口。窗口变更、保存和结算共用作答记录行锁，接管沿用已保存进度、原截止时间及累计次数。
- 切屏检测默认关闭。启用后按页面隐藏至恢复的完整区间计次，默认满 5 秒、累计第 3 次提醒并标记待复核。强制交卷只结算已保存答案。重复上报按事件 ID 去重，缺失返回或异常时长不计次。个人时限优先，已结算的交卷方式和成绩不因迟到事件改变。

### 学员端个人中心与个人资料

- 首页实现位于 `web/features/portal/user-center/home.tsx`，提供我的课程、练习记录、考试记录和个人资料入口。

- 用户信息卡片不显示边框。左侧导航将个人资料与账号设置合并为“个人资料”；进入后在右侧顶部通过 Tab 切换个人资料和账号设置，保留原有路由、未保存提醒及提交期间的切换限制。
- `/learn/user` 为个人中心独立首页，左侧导航依次为“首页”“练习记录”“考试记录”“个人资料”。共用 `web/features/portal/user-center/page.tsx` 的左右布局：左侧依次显示用户信息卡片（头像、姓名、组织，组织名称前使用 Lucide Building2 图标，不展示登录账号）与功能导航，右侧显示当前页面。768–1279px 时在内容上方显示横排用户卡片和四列导航，低于 768px 时隐藏用户卡片并显示单行文字导航。
- 练习记录 `/learn/user/practice-records` 通过 `GET /api/v1/org/practice-records` 查询当前学员已开始的练习，按当前轮次最近作答倒序，无作答时按开始时间排序。支持 `keyword`、`status`（`active`、`completed`、`stopped`）和服务端分页。完成的练习即使已截止仍归入已完成。考试记录 `/learn/user/exam-records` 通过 `GET /api/v1/org/exam-records` 查询本人可见考试的每次开考记录，按开考时间倒序分页，支持名称与考试中、已交卷、已自动交卷、切屏强制交卷筛选。待阅答卷显示阅卷状态，成绩沿用学员端考试公布规则，继续考试在新窗口打开。达到个人截止且等待结算的答卷仅出现在全部状态中，显示考试已截止和等待自动交卷。结算后才进入已自动交卷筛选。原错题本和试题收藏地址跳转到个人中心首页。点击顶部头像或昵称，或选择账户菜单中的“个人中心”，均进入 `/learn/user`。所有个人中心页面沿用共享登录校验及来源回跳。

- `/learn/user/profile` 为个人资料，`/learn/user/profile/account` 为账号设置；两页共用门户 Header/Footer 与共享登录状态，未登录时转入带原地址的登录页。实现放在 `web/features/portal/profile/`，不复用 dashboard 页面或工作区。
- 页面参考 bbs-go 的 ProfileShell：宽屏左栏 260px、栏间距 10px，右侧白色表单卡片；侧栏复用个人中心的用户卡片与导航。沿用整个门户的响应式容器宽度。
- 登录账号只读，保存时使用原账号值。姓名必填（最多 64 字符），邮箱选填但需符合邮箱格式，手机号最多 32 字符；通过 `PUT /auth/profile` 保存。头像复用 `uploadAvatar`，支持 JPG/PNG/WebP，限制 8 MB，居中裁剪为 256px PNG 后提交 `PUT /auth/avatar`。
- 账号设置提供当前密码、新密码与确认密码，通过 `PUT /auth/password` 提交。密码规则复用共享校验；成功后清除共享会话，重新登录后返回当前账号设置页。
- 表单复用 React Hook Form / Zod 的 `ValidatedForm` 与 `ValidatedField`，保存失败保留输入，提交期间防止重复操作。头像或资料更新后发送 `profileUpdatedEvent`，刷新前台和 dashboard 的共享资料。操作结果通过 Toast 提示。

### 学员端与管理后台切换

- 两端用户下拉菜单通过 `target="_blank"` 在新标签页打开目标端：学员端按权限显示“进入管理后台”（`/dashboard`），后台提供“返回学员端”（`/learn`）。两端共用登录状态与主题偏好。
- `canAccessDashboard` 复用 `dashboardPages` 的权限配置：组织管理员或有任一后台业务页面权限的用户可以进入。入口显示、菜单过滤与直接 URL 访问使用同源权限规则，不另建权限清单。
- DashboardAccountProvider 等待用户资料加载成功后才挂载业务页面。未登录回登录页并保留来源；无后台权限回学员端并提示；有后台权限但无当前页权限回后台首页并提示。资料读取失败显示重试，不当作无权限。具体管理接口继续由服务端独立鉴权。
- 双向入口使用链接并设置 `rel="noopener noreferrer"`；当前页面及未保存的编辑保持原样，不触发离开确认。

## 格式化与生成命令

修改 Go 文件后运行 `task fmt:go`。Go 源码使用制表符缩进，先用 `golines` 按 100 列目标行宽换行，再用 `gofmt` 和 `goimports` 统一格式和导入。生成文件由生成器维护，格式化和检查都会跳过。

| 命令 | 用途 |
| --- | --- |
| `task fmt:go` | 执行项目统一的 Go 格式化 |
| `task check:go` | 执行 go vet，检查 Go 格式、换行和导入 |
| `task gen:orm` | 模型字段或表结构变更后重新生成查询代码 |
| `task gen:enums` | 将 Go 枚举和权限目录同步到前端 |
| `task fmt:web` | 使用 Prettier 格式化 Web 源码 |
| `task check:web` | 检查 Web 类型、ESLint 规则和格式 |

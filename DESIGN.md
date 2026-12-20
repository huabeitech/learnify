---
name: Learnify
colors:
  primary: "oklch(0.488 0.243 264.376)"
  web:
    primary: "oklch(0.488 0.243 264.376)"
    surface: "#FFFFFF"
    foreground: "oklch(0.145 0 0)"
    muted-foreground: "oklch(0.556 0 0)"
    accent: "oklch(0.97 0 0)"
    border: "oklch(0.922 0 0)"
    ring: "oklch(0.708 0 0)"
    destructive: "oklch(0.577 0.245 27.325)"
    success: "#17664D"
    answer-incorrect: "#A9263B"
    answer-feedback: "#F3F6FA"
    answer-feedback-foreground: "#535D6F"
  management:
    light-primary: "oklch(0.488 0.243 264.376)"
    dark-primary: "oklch(0.424 0.199 265.638)"
    light-layout: "linear-gradient(136deg, #edf0ff99, #e7f6fa99), #fff"
    light-surface: "#FFFFFF"
    light-accent-surface: "color-mix(in srgb, var(--sidebar-primary) 11%, var(--background))"
    light-accent-text: "oklch(0.546 0.245 262.881)"
    dark-layout: "linear-gradient(136deg, #181818, #121212)"
    dark-surface: "oklch(0.145 0 0)"
    dark-accent-surface: "color-mix(in srgb, var(--sidebar-primary) 24%, var(--background))"
    dark-accent-text: "oklch(0.623 0.214 259.815)"
typography:
  web-page-title:
    fontSize: 24px
    lineHeight: 32px
    fontWeight: 600
  web-section-title:
    fontSize: 18px
    lineHeight: 28px
    fontWeight: 600
  web-button-label:
    fontSize: 14px
    lineHeight: 20px
    fontWeight: 500
  web-reading:
    fontSize: 16px
    lineHeight: 24px
    fontWeight: 400
  web-ui:
    fontSize: 14px
    lineHeight: 20px
    fontWeight: 400
  management-ui:
    fontSize: 14px
    lineHeight: 22px
    fontWeight: 400
rounded:
  web-navigation: 8px
  web-control: 8px
  management-control: 8px
  management-large: 8px
spacing:
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 20px
  2xl: 24px
  3xl: 32px
components:
  web-button-default:
    backgroundColor: "{colors.web.primary}"
    textColor: "#FFFFFF"
    typography: "{typography.web-button-label}"
    rounded: "{rounded.web-control}"
    height: 32px
  web-button-outline:
    backgroundColor: "{colors.web.surface}"
    textColor: "{colors.web.foreground}"
    typography: "{typography.web-button-label}"
    rounded: "{rounded.web-control}"
    height: 32px
  management-control-default:
    typography: "{typography.management-ui}"
    rounded: "{rounded.management-control}"
    height: 32px
---

# Learnify 界面设计规范

## Overview

Learnify 面向单位培训。学员需要快速找到任务、读懂内容并继续操作。单位管理人员需要高效筛选、编辑和核对数据。平台人员需要清楚识别租户和服务状态。官网、学员端和管理端共享品牌、图标和状态表达，各自使用独立的布局。平台运营沿用内部工作区。

| 平台 | 入口与用户 | 界面组织 |
| --- | --- | --- |
| 产品官网 | `/`，公开访问 | 品牌顶栏、产品介绍、功能与场景，提供学员端和管理端入口。 |
| 学员端 | `/learn`，单位内学习人员 | 登录后进入轻量门户，首页、课程、练习和考试沿用学员端导航及内容布局。 |
| 单位管理端 | `/dashboard`，单位管理员与培训负责人 | Next.js 工作台，复用现有菜单、页签、筛选和表格。 |
| 平台运营 | 内部入口，平台管理人员 | 独立的身份和权限范围。 |

功能归属、身份和权限按[平台职责划分](docs/平台职责划分.md)确认。工程实现按[技术规范](docs/技术规范.md)执行。业务功能以对应需求和当前路由为准。

## Colors

- 学员端和当前 Next.js dashboard 共用 [theme.css](web/app/theme.css)，由该文件集中定义 Learnify 的颜色与主题变量。主色采用蓝色：浅色 `oklch(0.488 0.243 264.376)`，深色 `oklch(0.424 0.199 265.638)`；中性色、边框、焦点、错误色和图表色使用统一的语义变量。品牌 Logo 作为图形资产单独保留。
- 学员端和 dashboard 共用主题设置，均支持浅色、深色和跟随系统；账户菜单复用 `AccountThemeMenu`，通过根级 ThemeProvider 保存偏好，页面和浮层一起切换。学员端沿用渐变背景和浅蓝选中菜单。单位管理端在 `.dashboard-shell` 内使用中性背景（浅色 #f5f6f8，深色 #111316），一级菜单和侧栏选中项使用浅蓝底和蓝色文字，各页签使用独立细边框，当前页签使用浅蓝底和蓝色文字，分类使用中性底色。管理端按钮、输入框和选择框使用 6px 圆角，内容容器保留 8px。统计和快捷入口采用中性图标，颜色用于操作、进度和提醒。
- 按钮、输入框和选中态使用语义变量，不在页面写固定绿色。主按钮用 `primary` / `primary-foreground`，悬停沿用组件透明度变体；个人中心导航使用 `nav-selected-bg` / `nav-selected-text` 表达选中态。新增状态按成功、提醒、错误和信息语义使用，并辅以文字或图标。
- 新增或修改界面时检查实际背景上的文本对比度，普通文字至少 4.5:1，大字至少 3:1；保留键盘焦点环和禁用反馈。

- 练习提交后用成功色标出正确选项、`answer-incorrect` 标出误选项，并配文字标签。作答结果和解析在同一个浅底区块中呈现，使用 `answer-feedback` 底色与 `answer-feedback-foreground` 正文色。

## Typography

- web 沿用系统无衬线字体。页面标题 24/32px、600，区块标题 18/28px、600，长文与题干 16/24px。表单说明、反馈与列表正文 14/20px，导航和次要按钮用 500 字重，主按钮用 650 字重。12/16px 留给次要附注。
- console 与 admin 沿用主题字体栈和组件字号。中文依赖系统可用的苹方、微软雅黑等回退字体。管理端基础字号为 14px，默认行高约 22px。日期、百分比和成绩在同一表列使用一致格式。
- 标题和状态允许换行。表格确需省略时，提供能用键盘或触控查看完整内容的入口。

## Layout

web 使用 [PortalLayout](web/features/portal/layout.tsx) 提供页头、主内容和页脚，学习列表共用左侧导航。

### 学员端门户

学员端使用 56px 吸顶页头，左侧品牌高 32px，右侧为账户菜单。学习导航分为首页、课程、练习、考试和分隔线下的练习记录、考试记录。选中项使用共享的浅蓝背景和蓝色文字，通过 `aria-current` 标识。导航项高至少 44px。

主内容沿用淡色渐变背景、白色卡片和 8px 圆角。首页直接展示重点任务，练习和考试直接展示分组清单。首页、课程、练习和考试的页面标题仅供读屏，保留区块标题。两类记录直接展示页面标题。课程使用「全部课程」「我的课程」页签，全部课程支持分类和搜索，窄屏筛选控件放在页签下方。页头、主内容区和页脚统一使用 Tailwind `container mx-auto px-3 md:px-4`。

两端账户下拉菜单宽 224px、浮层内边距 4px；菜单项上下内边距 6px、左右 8px，前置图标与文字间距 16px，退出项前有分隔线。

| 视口宽度 | 左右内边距 | 门户行为 |
| --- | --- | --- |
| < 768px | 12px | 左侧菜单按钮打开学习导航抽屉，品牌与账户同行，触控入口至少 44px。 |
| 768–1279px | 16px | 导航收进左侧抽屉，主内容占满容器。 |
| ≥ 1280px | 16px | 容器随 Tailwind 断点变化：1280–1535px 时宽 1280px，≥1536px 时宽 1536px；学习导航左栏 220px，栏间距 10px，右侧主内容自适应。 |

容器在 <640px 时为视口全宽，640–767px 时宽 640px，768–1023px 时宽 768px，1024–1279px 时宽 1024px。各端点宽度包含左右内边距。

练习及考试列表在视口低于 768px 时，任务标题、状态和进度按行排列，操作入口紧随对应条目。长标题可换行，行高随内容增高。

练习及考试清单使用蓝白分组列表。练习及考试清单在桌面和手机端均使用统一的门户页头和内容容器。从考试清单在浏览器新标签页打开详情，详情标题与内容左侧对齐。同组还有下一页时，列表末尾显示「加载更多」。请求失败可原地重试。

练习作答、正式考试和交卷回执使用独立页面。练习模式选择与作答页的顶栏、主内容和底部操作条沿用门户容器宽度。宽屏题目在左、答题卡在右，正式考试的倒计时和交卷位于顶栏。窄屏的倒计时位于题目前，底部操作条提供答题卡和交卷。练习题选中答案后由学员提交，正式考试按题自动保存。

### 课程学习

课程学习页使用独立的 header、left、main 框架。`/learn/courses/learning/:id?read=1` 独立于门户布局，共用学员登录状态。顶部固定 64px，左侧依次显示 Logo、系统名称及课程名称，右侧显示头像、昵称并复用学员端账户菜单。学习页省略门户业务导航、渐变背景和页脚。

宽度 ≥ 1024px 时左侧为 320px 的课程章节栏，显示章节列表，固定在顶栏下方；长目录使用 ScrollArea 独立滚动。章节栏与正文的分界处提供收起、展开按钮。切换时侧栏平滑滑动，正文随之调整宽度。开启减少动态效果时直接切换。main 内按正文、本章 TOC 组织内容，图文章节主区域最大 1184px，正文栏含内边距最大 832px，≥ 1280px 时 TOC 在正文右侧占 208px。正文使用 16px 字号与 1.8 倍行高。PDF 与 DOCX 统一使用 PDF 阅读器，占满章节栏右侧的可用宽度。桌面可收起缩略图，窄屏通过抽屉查看缩略图。全屏阅读时隐藏课程导航，窄屏次要操作收进「更多阅读工具」。

低于 1024px 时章节收进顶栏的左侧 Sheet；低于 768px 时品牌与账户在首行，目录按钮和课程名在第二行，顶栏共 112px。低于 1280px 时本章 TOC 在正文前通过 Collapsible 展开。TOC 支持点击定位和滚动选中态，定位时避开固定顶栏。桌面 TOC 使用固定可用高度，标题不收缩，目录独立滚动；目录溢出时，仅在鼠标悬停、焦点进入或手动滚动目录时显示 4px 滑块。正文滚动时，当前项移出可见范围才自动跟随，此动作不触发滑块显示。“回到顶部”使用右下角 44px 系统主色实心圆形悬浮按钮，页面滚动超过 160px 后显示，回到顶部后隐藏；显隐采用 150ms 淡化与轻微位移，开启减少动态效果时直接切换。TOC 底部为悬浮按钮留出空间。阅读页首次打开第一章，再次进入时恢复上次成功打开的章节。图文从章首开始，文档恢复已保存的页码和页内位置。更换文档后从第一页开始，原章节已删除时回到第一章。学员通过左栏或手机目录切换章节。沿用共享主题和 8px 圆角。

首页和「我的课程」优先展示最近打开过正文的课程，其余课程按报名时间倒序排列。课程人数按报名统计。管理端[学习记录](docs/images/course-enrollments.png)分别展示报名时间、最近打开章节和最近打开时间。没有打开记录时显示「暂无记录」，原章节已删除时保留时间并显示「章节已删除」。

### 管理端工作区

单位管理端复用 [DashboardNavigation](web/components/nav-main.tsx) 和 [TabWorkspace](web/components/dashboard/tab-workspace.tsx)。主内容区的四周内边距统一由页签内容容器提供，视口宽度 ≥ 768px 时为 16px，低于 768px 时为 12px。业务页面直接在这个范围内排版，卡片和表格内部间距按组件规范设置。页级操作放标题区，筛选与对应列表相邻，行内操作对应单条记录。窄屏允许操作区和筛选换行，宽表在容器内滚动。打开详情或切换页签后，返回时保留用户已经建立的查询上下文。

- 三端业务页面默认省略面包屑导航。页面位置通过顶部导航、侧栏选中态或页签表达。
- Console 和 Admin 共用全局滚动条样式，采用细滚动条、透明轨道和随主题变化的滑块，系统强制配色下沿用原生样式。需要可拖动的自绘滚动条时，复用管理端 ScrollArea 组件。

### 消息对话框

学员端和 dashboard 的消息确认使用 [MessageDialog](web/components/dialog/message-dialog.tsx)。默认宽 420px，较长正文可用 480px。桌面内边距 24px，低于 640px 时内边距 20px、两侧至少留 16px，按钮触控高度至少 44px。

左侧放 24px 的 Lucide 状态图标。右侧标题 16/24px、600，正文 14/22px，间距 8px。操作区与正文间隔 24px，和正文共用背景。取消和主操作靠右，第三个放弃操作在桌面靠左、窄屏单独占一行。危险操作用红色实心按钮，确认框优先聚焦取消。遮罩、警告图标和危险操作色统一使用 theme.css 的 `--message-*` 变量。

### 个人中心

个人中心（包含个人资料与账号设置）采用左右布局：桌面左侧 260px，依次为用户信息卡片与白色导航，右侧是白色主内容卡片，两侧间隔 10px。768–1279px 时横排用户卡片与四列导航在内容上方。低于 768px 时隐藏用户卡片，个人中心入口以至少 44px 高的单行文字导航呈现。选中导航使用共享的 `nav-selected-*`。表单区外边距 16px、字段间距 24px，保存按钮右对齐；手机输入和按钮至少 44px。主要保存按钮使用共享主题的 `primary` 和 `primary-foreground`。

### 学员首页

首页直接展示「学习安排」和「我的课程」，复用 `LearnerSection`，不放插画横幅。1024px 起按 3:2 分栏，间距 10px，窄屏上下排列。仅有一个区块时占满内容宽度。两者均为空时显示简洁空状态，两个区块分别处理加载失败与重试。

学习安排最多展示四项，接口返回的进行中考试与练习优先，同一优先级保留接口顺序。首项突出状态、时间、标题和操作，其他行用类型标签区分考试与练习。窄屏标题占满整行，时间或进度与操作并排。超出四项时按未展示的类型提供全部考试或全部练习入口。课程最多展示三门，保留封面、名称、章节数和查看全部入口，没有已报名课程时展示开放课程。

### 学员端列表与记录

课程、练习、考试、练习记录和考试记录共用 `LearnerSection`。内容卡片使用 `bg-card`、8px 圆角、1px `learner-border` 边框。标题栏底部分隔线贯穿卡片，标题栏和正文左右内边距在 768px 起为 24px，窄屏为 16px。桌面标题栏高 56px，标题 18px、600 字重，左侧带 3×16px 蓝色竖线。课程以带选中下划线的页签替代标题，省略竖线。

课程和两类记录共用 `LearnerFilters`，搜索在前，分类或状态选择器在后。桌面筛选区靠右，控件高 36px。低于 768px 时标题或页签高 48px，字号 16px，筛选区移至下方，控件和主要操作高 44px。低于 375px 时搜索与筛选上下排列。

两类记录使用同一日期分组列表。练习按本轮最近作答时间（尚未作答时按开始时间）、考试按开考时间倒序分组。日期用浅底小标题。1024px 起依次对齐时间、名称与状态、进度或成绩、操作。窄屏时间放在标题右侧，进度或成绩与操作另起一行。名称可换行，保留轮次或考试次数。超过一页时显示分页，省略固定行图标、顶部记录总数和管理端表格工具。

继续任务用实心主按钮，进入任务用浅蓝底蓝字，查看历史用中性次要按钮。进行中、等待、成功和失败分别用蓝、橙、绿、红色并配文字。交卷状态和成绩分别展示，按公布规则显示分数与通过情况。等待自动交卷时不提供继续入口。

## Elevation & Depth

门户使用留白和 1px 分隔线组织内容。下拉菜单沿用本地组件的边框与 `shadow-md`。管理端通过布局背景、内容容器和细边框区分区域。业务卡片和表格外框采用细边框的平面样式。浮层沿用所属组件库的层级。

## Shapes

学员端和 dashboard 的圆角最大为 `rounded-md`（8px），由 [theme.css](web/app/theme.css) 的 `--radius: 0.5rem` 定义。Tailwind 圆角档位集中在 [globals.css](web/app/globals.css)。

| 元素 | Tailwind 类 | 圆角 |
| --- | --- | --- |
| 微型标记 | `rounded-xs` | 2px |
| 菜单项、选择器选项、页签内的关闭按钮 | `rounded-sm` | 6px |
| 控件、导航、列表外框、卡片、弹窗及其他浮层 | `rounded-md` | 8px |

组合控件两端沿用独立控件的圆角，连接处使用直角。头像、开关和状态标记的 CSS 圆角也以 `rounded-md` 为上限。紧凑控件的尺寸沿用组件变体。

## Motion & Micro-interaction

- 使用组件已有的悬停、按下和聚焦反馈。新增过渡应服务于状态变化，并尊重 `prefers-reduced-motion`。
- 将聚焦状态纳入验收。弹窗打开时将焦点移入，模态期间限制 Tab 范围，支持 Escape 关闭，并在关闭后回到触发点或相邻逻辑位置。
- 手机上的导航、账户入口和主要提交操作使用至少 44×44px 的可点击区域。关键操作同时支持触控与键盘。
- 异步提交显示具体动作，如“正在保存…”，同时防止重复提交。失败后恢复操作并保留输入。列表、任务和记录应设计加载、空数据、出错及重试状态。

## Voice & Content Strategy

三端页面、区块、卡片和弹窗默认只放必要标题。禁止添加装饰性副标题、宣传口号、欢迎语和重复标题、按钮或业务内容的描述。界面层次通过排版、留白、颜色和组件状态呈现。保留完成任务所需的字段说明、操作后果和状态反馈。

按钮采用明确的动作词，如“开始练习”“确认交卷”“发布试卷”。字段保留可见标签，错误就近说明原因和改法。只有操作限制、后果或下一步需要解释时才添加提示。

区分业务状态与请求结果。“已交卷”表达提交进度，“已通过”按成绩公布规则显示。状态以用户能理解的名词或动作表达，图标和颜色作为辅助。

## Components

| 场景 | web | console / admin |
| --- | --- | --- |
| 按钮 | 使用本地 `Button`。默认用于主要操作，`outline` 用于次要操作，`ghost` 用于账号等轻量入口。高度为 24 / 28 / 32 / 36px，主要触控入口按需扩大。 | 复用 Ant Design Button，尺寸跟随主题，常规控件高 32px。 |
| 表单 | 使用本地 `Input`、`FieldLabel` 和门户表单布局。基础输入框高 32px，门户表单至少 40px，手机输入文字 16px，自 768px 起用 14px。 | 使用 Ant Design Form、全局填充式（filled）输入控件及原生校验反馈。编辑与创建复用字段和校验规则，暂存输入在错误后保留。 |
| 导航与浮层 | 使用 `PortalHeader`，当前页保留 `aria-current="page"`。账户区按共享会话显示登录入口或头像、姓名；账户菜单复用本地 `DropdownMenu`，包含个人资料和退出登录，浮层跟随共享主题。 | 复用 Ant Design Pro 菜单与工作区、Ant Design Modal 或 Drawer。 |
| 业务列表 | 按内容组织为简洁列表，显示当前状态、时间与下一步。 | 管理端常规数据列表统一使用 Ant Design Table 或 ProTable 的 small 尺寸。表头和单元格内边距由组件控制，内容按需换行，宽表在容器内横向滚动。 |
| 图标 | 使用 Lucide，普通按钮常用 16px 图标。仅图标按钮提供可访问名称，纯装饰图标对辅助技术隐藏。 | 同左。 |

[门户基础组件](web/components/ui) · [shadcn 配置](web/components.json)

## Do's and Don'ts

- 学习端让任务和阅读内容主导页面。待设计的内容区域留空，避免示例卡片、宣传横幅和重复标题。
- 复用所属端的组件库和现有变体。管理端的颜色、圆角、间距和交互状态优先在共享主题、布局 token 或公共样式中调整。新增语义值时集中维护并同步更新本文。
- 设计稿注明平台、主题、组件及变体。自定义布局注明宽度、间距和断点。评审批量操作、表单和异步流程时覆盖正常、聚焦、禁用、加载、空、失败及恢复。
- 学习端检查 320px、640px、768px、1024px 和 1440px 的换行、溢出与触控。管理端检查桌面和窄屏工作区，以及浅色、深色下的可读性。三个平台均检查键盘操作与文本对比度。

## 设计稿

- 设计稿请使用 Sketch 绘制。内部设计稿存放在 `docs/docs/design`，公开源码包不包含该目录。

# Learnify Web

从仓库根目录安装依赖并启动开发服务器。

```sh
pnpm --dir web install --frozen-lockfile
pnpm --dir web dev
```

在 `web/` 目录使用 `pnpm dlx shadcn@latest add <组件名>` 添加组件。配置见 [components.json](components.json)。

访问 `http://localhost:3000/login` 登录。租户接口默认转发至 `http://127.0.0.1:8080`，可通过环境变量 `LEARNIFY_API_ORIGIN` 配置 API 服务地址。

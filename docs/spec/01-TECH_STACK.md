# 技术栈与约束

## 核心技术

### 后端技术栈

- **语言**: Go 1.24.4
- **Web 框架**: Gin
- **ORM**: GORM (v1.31+)
- **数据库**: MySQL 8.0
- **依赖注入**: Google Wire（必须生成 `wire_gen.go`，禁止手写）
- **日志**: 自定义 logx 包（封装 Logrus，**禁止直接暴露或使用 `*logrus.Logger` 类型**）
  - 必须使用 `logx.Logger` 接口
  - 禁止直接使用 `logrus.Info/Error` 等
  - 必须使用 `logx.G(ctx)` 获取日志实例
- **配置**: Viper（只读 YAML）
- **命令行**: Cobra

### 前端技术栈

#### 管理后台 (web/admin)
- **框架**: React 18+ with TypeScript
- **构建工具**: Vite
- **UI 框架**: shadcn/ui + Tailwind CSS
- **编辑器**: Milkdown (Markdown 编辑器，支持实时预览)
- **路由**: React Router v6
- **状态管理**: React Query + Zustand
- **HTTP 客户端**: Axios
- **表单验证**: React Hook Form
- **图标**: Lucide Icons

#### 客户端 (web/client)
- **框架**: React 18+ with TypeScript
- **构建工具**: Vite
- **UI 框架**: Tailwind CSS
- **编辑器**: Milkdown (Markdown 渲染，只读模式)
- **路由**: React Router v6
- **状态管理**: React Query + Zustand
- **HTTP 客户端**: Axios
- **SEO**: React Helmet (meta 标签管理)
- **图标**: Lucide Icons

## 严格约束

### 后端约束

1. **禁止任何全局变量**（包括 `global.DB`、`global.Log` 等），所有依赖通过 Wire 注入
2. **禁止直接调用 `logrus.xx`**，必须使用 `logx.G(ctx)`
3. **禁止 panic**，所有错误必须返回 error
4. **禁止在 Handler 中调用 Repository**，必须通过 Service 层
5. **禁止在 Repository 中调用外部服务**，外部调用必须在 Service 层
6. **禁止手写 `wire_gen.go`**，必须通过 `go generate` 生成
7. **禁止暴露 `*logrus.Logger` 类型**，必须使用 `logx.Logger` 接口
8. **模块化组织**，业务代码必须按模块组织在 `internal/modules/{module}/`

### 前端约束

1. **使用 TypeScript**，禁止使用 `any` 类型（除非必要）
2. **使用函数组件和 Hooks**，禁止使用类组件
3. **API 请求使用 React Query**，统一管理服务器状态
4. **路由使用 React Router v6**
5. **样式使用 Tailwind CSS**，尽量避免自定义 CSS
6. **组件库使用 shadcn/ui**（管理后台）
7. **图标使用 Lucide Icons**
8. **代码格式化使用 ESLint + Prettier**

## 运行与生成命令

### 后端命令

```bash
# 1. 安装依赖
go mod tidy

# 2. 生成 wire 依赖注入
go generate ./...
# 或
go run -mod=mod github.com/google/wire/cmd/wire ./internal/app

# 3. 数据库迁移
go run . auto-migrate      # 自动迁移（开发环境）
go run . create-root       # 创建管理员账号

# 4. 运行服务器
go run . server

# 或先编译再运行
go build -o app .
./app server
```

### 前端命令

```bash
# 安装 pnpm（如果未安装）
npm install -g pnpm

# 管理后台
cd web/admin
pnpm install               # 安装依赖
pnpm run dev               # 开发模式（http://localhost:5173）
pnpm run build             # 生产构建
pnpm run lint              # 代码检查
pnpm run preview           # 预览构建结果

# 客户端
cd web/client
pnpm install               # 安装依赖
pnpm run dev               # 开发模式（http://localhost:3000）
pnpm run build             # 生产构建
pnpm run lint              # 代码检查
pnpm run test              # 运行测试
pnpm run preview           # 预览构建结果
```

### 完整开发流程

```bash
# 终端 1：后端服务器
go run . server

# 终端 2：管理后台（可选）
cd web/admin && pnpm run dev

# 终端 3：客户端（可选）
cd web/client && pnpm run dev
```

### 生产部署

```bash
# 1. 构建前端
cd web/admin && pnpm run build && cd ../..
cd web/client && pnpm run build && cd ../..

# 2. 编译后端（前端静态文件会被嵌入）
go build -o app .

# 3. 运行
./app server
```

**注意**：
- 前端构建后的文件会被嵌入到 Go 二进制文件中
- 双端口部署：Frontend 服务 `http://127.0.0.1:8080`（Client SPA + 公开 API），Backend 服务 `http://127.0.0.1:8081`（Admin SPA + 管理 API）
- Frontend `:8080` 不含授权中间件，Backend `:8081` 包含完整授权链路

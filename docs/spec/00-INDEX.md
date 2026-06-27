# Go API 项目开发指南 - 目录

本文档用于指导 AI 助手和开发者创建新的 Go API 项目或为现有项目添加新功能，严格遵循项目架构和编码规范。

## 文档索引

### 基础规范

1. **[技术栈与约束](01-TECH_STACK.md)**
   - 核心技术栈
   - 严格约束
   - 运行命令

2. **[项目结构](02-PROJECT_STRUCTURE.md)**
   - 目录结构
   - 各目录职责
   - 模块化设计原则

3. **[三层架构规范](03-ARCHITECTURE.md)**
   - 架构图（双端口服务器）
   - 各层职责与约束
   - 依赖规则
   - Context 传递规则

### 专项规范

4. **[基础设施管理规范](04-EXTERNAL_MANAGEMENT.md)**
   - Infra 层设计
   - 实现规范
   - 使用方式
   - 扩展指南

5. **[命名规范](05-NAMING_CONVENTIONS.md)**
   - 文件命名
   - 接口命名
   - 实现命名
   - 数据库与 JSON
   - ID 格式化规范
   - 状态枚举规范

6. **[错误处理规范](06-ERROR_HANDLING.md)**
   - 错误码定义
   - 错误包装
   - 各层错误处理
   - 统一响应格式

7. **[日志记录规范](07-LOGGING.md)**
   - 严格禁止事项
   - 正确使用方式
   - 各层日志使用
   - 日志级别与字段规范

8. **[Wire 依赖注入配置](08-WIRE_DEPENDENCY_INJECTION.md)**
   - Wire 提供者集合（ServerProviderSet / ScriptProviderSet）
   - Wire 主配置（internal/app/wire.go）
   - 注入顺序
   - 构造函数规范
   - 常见错误

9. **[事务管理规范](12-TRANSACTION.md)**
   - 事务管理器设计思路
   - 核心 API 说明
   - 使用场景与示例代码
   - 最佳实践与注意事项
   - 常见错误模式

10. **[BUS 总线规范](13-BUS.md)**
    - `pkg/bus` 与 `api/{module}/v1` 聚合的职责划分
    - `Aspect[D]` 统一切面点接口
    - 字段命名与 Wire 扩展方式

11. **[国际化（i18n）规范](14-I18N.md)**
    - i18n 架构与核心设计
    - 翻译文件规范（locale/$LANG.yaml）
    - Accept-Language 中间件
    - 错误响应 i18n 集成
    - Handler 层调用规范

12. **[应用生命周期规范](15-LIFECYCLE.md)**
    - `Runner` / `App` 接口与 `Bootstrap` / `Run` / `Shutdown` 约定
    - HTTP 监听放在 `App.Run`；`http.Server` 由 `Bootstrap` 构建
    - 模块可选钩子 `ModuleBootstrapper` / `ModuleShutdowner`（事件订阅等副作用的落地点）
    - `Server` 作为组合 Runner；`cmd` 层统一 `signal.NotifyContext` 触发优雅关闭
    - 脚本类 App（AppScript / MigrateApp / CleanupApp / StoreMigrateApp）的 Runner 签名

### 开发指南

13. **[开发流程](09-DEVELOPMENT_WORKFLOW.md)**
    - 添加新功能模块完整流程
    - 快速检查清单

14. **[代码示例](10-CODE_EXAMPLES.md)**
    - Model 示例
    - Repository 示例
    - Service 示例
    - Handler 示例

15. **[项目重构指南](11-REFACTOR.md)**
    - 重构前准备
    - 分阶段重构步骤
    - 常见场景迁移
    - 验证清单
    - 常见问题解答

## 快速开始

### 新项目初始化

1. 查看 [技术栈与约束](01-TECH_STACK.md)
2. 创建 [项目结构](02-PROJECT_STRUCTURE.md)
3. 理解 [三层架构](03-ARCHITECTURE.md)
4. 配置 [Wire 依赖注入](08-WIRE_DEPENDENCY_INJECTION.md)

### 添加新功能

1. 按照 [开发流程](09-DEVELOPMENT_WORKFLOW.md) 逐步实现
2. 参考 [代码示例](10-CODE_EXAMPLES.md)
3. 遵循 [命名规范](05-NAMING_CONVENTIONS.md)
4. 实现 [错误处理](06-ERROR_HANDLING.md)
5. 添加 [日志记录](07-LOGGING.md)

## 关键约束总结

按以上规范严格执行：

- **禁止任何层级越界** - Handler 不能调用 Repository
- **禁止任何全局变量** - 所有依赖通过 Wire 注入
- **禁止构造函数副作用** - `NewXxx` 只组装依赖；事件订阅、goroutine、`http.Server` 放到 `Module.Bootstrap` / `App.Bootstrap`
- **禁止非规范日志调用** - 必须使用 `logx.G(ctx).WithField()`
- **禁止暴露 `*logrus.Logger` 类型** - 必须使用 `logx.Logger` 接口
- **模块化组织** - 业务代码按模块组织在 `internal/modules/{module}/`；前后台路由差异大时拆成 `frontend/` + `backend/` 子包
- **API 层位于 `api/{module}/v1/`** - 包含 Handler、Service 接口、DTO（types.go / service.go / handler.go 模式）
- **应用装配层位于 `internal/app/`** - 实现 `App` / `Runner` 接口，双端口服务器由 `Server` 组合
- **基础设施层位于 `internal/infra/`** - 统一管理数据库等基础设施
- **错误使用类型化接口** - 使用 `errorx.NewXxx()` 创建错误
- **DTO 仅使用 `json`/`form`/`validate` 标签** - 不使用 `binding` 标签
- **cmd 层统一通过 `signal.NotifyContext` 传入 ctx** - 所有 `Runner.Run(ctx)` 在 ctx 取消时自行了结

## 模块文档

业务模块的详细设计文档位于 `docs/` 目录：

- [Upload 模块](../UPLOAD_MODULE.md) - 文件上传架构、存储驱动抽象
- [分片上传详细设计](../CHUNK_UPLOAD.md) - S3 Multipart Upload 实现细节
- [Local Storage 设计](../LOCAL_STORAGE_DESIGN.md) - 本地存储驱动实现

## 其他文档

- `README.md` - 项目介绍和快速开始
- `QUICKSTART.md` - 快速启动指南

## 开发检查清单

开发完成后，请确认：

- [ ] 所有接口不使用 `I` 前缀
- [ ] 所有依赖通过 Wire 注入，无全局变量
- [ ] 日志使用 `logx.G(ctx).WithField()`
- [ ] Handler 不调用 Repository
- [ ] Repository 不调用外部服务
- [ ] 所有错误都返回 error，无 panic
- [ ] Wire 代码已生成（`go generate ./...`）
- [ ] 代码编译通过（`go build ./...`）
- [ ] SQL 脚本已更新
- [ ] 配置已更新（如需要）

---

**严格按照以上规范执行，禁止任何层级越界、禁止任何全局变量、禁止任何非 `WithContext.WithField` 形式的日志调用。**

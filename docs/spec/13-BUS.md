# BUS 总线规范（`pkg/bus` 与模块内聚合）

本文约定**领域数据总线**的分层、接口语义、切面点规范，以及与 Wire 的配合方式；不绑定某一业务模块。

## 1. 分层与职责

| 位置 | 包路径 | 职责 |
|------|--------|------|
| 通用总线 | `clomery/pkg/bus` | 与业务无关的泛型抽象：`Aspect[D]`、`Filter[D]`、`Hook[D]`、`EventBus[D]` 及线程安全实现。 |
| 模块聚合 | `clomery/api/{module}/v1`（或 `internal/modules/{module}`） | 将具体 DTO 类型固定到 `Aspect`，聚合为 `{Module}Bus` 结构体，导出 `New{Module}Bus()` 供 Wire 注入。 |

**原则**

- `pkg/bus` **不得**依赖 `internal/`、`api/` 等业务包。
- 注册逻辑（`AddFilter`、`AddHook`、`Subscribe`）放在**模块装配处**（如 `NewModule`），不得在 Service 内注册。

## 2. 接口定义（`pkg/bus`）

### 2.1 Aspect（切面点标准接口）

**切面点必须使用 `Aspect[D]`**，禁止在 Bus 结构体上单独拆为三个字段。

```go
type Aspect[D any] interface {
    AddFilter(f func(ctx context.Context, data D) D)
    AddHook(h func(ctx context.Context, data D) error)
    Subscribe(h func(ctx context.Context, data D))
    Apply(ctx context.Context, data D) (D, error)
}
```

- **AddFilter**：注册同步变换函数，按注册顺序依次执行。
- **AddHook**：注册同步校验函数，首个非 nil error 立即短路。
- **Subscribe**：注册异步事件订阅者。
- **Apply**：固定按 **Filter → Hook → Event** 顺序执行；Hook 返回 error 时立即短路，Event 不触发。

### 2.2 底层组件（内部实现，不在 Bus 结构体上直接暴露）

`Aspect` 内部由以下三个组件组合实现，不应在切面点上单独使用：

| 接口 | 语义 | 方法 |
|------|------|------|
| `Filter[D]` | 同步流水线变换 | `Add(f)` / `Process(ctx, data) D` |
| `Hook[D]` | 同步校验，首错短路 | `Register(h)` / `Run(ctx, data) error` |
| `EventBus[D]` | 异步广播，fire-and-forget | `Subscribe(h)` / `Publish(ctx, data)` / `Unsubscribe(h)` |

这三个接口**仅供 `Aspect` 内部组合使用**，或在确实只需其中一种语义（无需三合一切面）的极少数场景中单独使用。

## 3. `pkg/bus` 文件划分

```
pkg/bus/
├── aspect.go   — Aspect[D]、NewAspect[D]
├── filter.go   — Filter[D]、NewFilter[D]
├── hook.go     — Hook[D]、NewHook[D]
└── event.go    — EventBus[D]、NewEventBus[D]
```

所有实现必须线程安全：注册方法与执行方法可并发；执行用户逻辑前对链/订阅者列表做快照拷贝，不持锁调用业务代码。

## 4. 模块内 Bus 结构体

### 4.1 命名规范

- **结构体名**：`{Module}Bus`，如 `ArticleBus`。
- **字段名**：与切面点关联的 DTO 类型同名，即 `{DtoTypeName}`（去掉包路径后的类型名）。
- **构造函数**：`New{Module}Bus() *{Module}Bus`，由 Wire 注入为单例。

### 4.2 标准结构

```go
// api/article/v1/bus.go
package v1

import "clomery/pkg/bus"

type ArticleBus struct {
    GetArticleDetailResp bus.Aspect[*GetArticleDetailResp]
    // 新增切面点只需在此添加一行：
    // CreateArticleResp bus.Aspect[*CreateArticleResp]
}

func NewArticleBus() *ArticleBus {
    return &ArticleBus{
        GetArticleDetailResp: bus.NewAspect[*GetArticleDetailResp](),
    }
}
```

每个切面点**一个字段**，禁止拆为 `{T}Filter`、`{T}Hook`、`{T}Event` 三字段。

### 4.3 Import 别名

Bus 结构体定义文件中 import `pkg/bus` 时，若包名与当前包冲突，使用别名 `pbus`：

```go
import pbus "clomery/pkg/bus"

type ArticleBus struct {
    GetArticleDetailResp pbus.Aspect[*GetArticleDetailResp]
}
```

## 5. 切面点使用规范

### 5.1 Service 内执行（Apply）

在 Service 构造返回值前调用 `Apply`，**固定一行**：

```go
resp, err = s.bus.GetArticleDetailResp.Apply(ctx, resp)
if err != nil {
    return nil, err
}
return resp, nil
```

禁止在 Service 内手动拆为 `Process` + `Run` + `Publish` 三步。

### 5.2 模块装配处注册

注册操作**必须**在模块的 `NewModule`（或专用装配函数）中完成，不得在 Service 或 Handler 内注册：

```go
// internal/modules/article/provider.go
func NewModule(detail *v1.ArticleBus, ...) *Module {
    detail.GetArticleDetailResp.AddFilter(func(ctx context.Context, data *v1.GetArticleDetailResp) *v1.GetArticleDetailResp {
        // 数据变换
        return data
    })
    detail.GetArticleDetailResp.AddHook(func(ctx context.Context, data *v1.GetArticleDetailResp) error {
        // 校验，返回 error 中断请求
        return nil
    })
    detail.GetArticleDetailResp.Subscribe(func(ctx context.Context, data *v1.GetArticleDetailResp) {
        // 异步副作用
    })
    return &Module{...}
}
```

### 5.3 新增切面点完整步骤

1. 在 `{Module}Bus` 添加一个字段：`SomeResp bus.Aspect[*SomeResp]`
2. 在 `New{Module}Bus()` 初始化：`SomeResp: bus.NewAspect[*SomeResp]()`
3. 在 Service 的返回路径调用：`resp, err = s.bus.SomeResp.Apply(ctx, resp)`
4. 在 `NewModule` 注册所需的 Filter / Hook / Subscribe

## 6. Wire 配置

```go
// internal/modules/article/provider.go
var ProviderSet = wire.NewSet(
    v1.NewArticleBus,          // Bus 单例
    service.NewAPIService,     // 注入 *ArticleBus
    service.NewAdminAPIService,
    NewModule,                 // 装配注册逻辑
)
```

- `New{Module}Bus` 加入模块 `wire.NewSet`，由 Wire 保证全模块共用同一实例。
- 修改后执行 `go generate ./...` 与 `go build ./...`。

## 7. 禁止事项

- **禁止**在 Bus 结构体上将同一切面点拆为 `{T}Filter`、`{T}Hook`、`{T}Event` 三个字段。
- **禁止**在 Service 内手动调用 `Process` / `Run` / `Publish` 替代 `Apply`。
- **禁止**在 `api/{module}/v1` 定义依赖 `pkg/bus` 的全局变量（Bus 实例必须通过 Wire 注入）。
- **禁止**在 `pkg/bus` 内引入业务包。
- **禁止**在 Service 或 Handler 内注册 Filter / Hook / Subscribe（注册只属于装配层）。
- Filter **不承载** error 协议；需要中断请求时用 `AddHook`。
- Event 订阅者访问共享状态时自行保证并发安全。

## 8. 对比旧模式

| 维度 | 旧模式（已废弃） | 本规范 |
|------|-----------------|--------|
| 切面点字段数 | 3 个（Filter + Hook + Event） | 1 个（Aspect） |
| Service 调用行数 | 3 行（Process + Run + Publish） | 1 行（Apply） |
| 执行顺序 | 调用方自定义，易乱序 | Apply 固化 Filter→Hook→Event |
| 注册方法 | 三个字段各自调用不同方法 | 统一从同一字段调用 AddFilter/AddHook/Subscribe |

---

**维护**：本文与 `clomery/pkg/bus` 实现及各模块 `{Module}Bus` 定义保持同步。新增模块或切面点以 §5.3 为准。

-- clomery 测试数据初始化脚本
-- 包含 6 分类、15 标签、27 篇文章
-- 执行前确保已运行 auto-migrate

SET NAMES utf8mb4;

-- ========================
-- 分类
-- ========================
INSERT INTO categories (id, name, slug, description, sort, created_at, updated_at) VALUES
(1,  '技术',   'tech',       'Go、Rust、数据库、系统设计等技术文章', 1, '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(2,  '生活',   'life',       '日常随感与生活记录',                   2, '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(3,  '随笔',   'essay',      '思考与感悟',                           3, '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(4,  '工具',   'tools',      '效率工具与开发环境配置',               4, '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(5,  '读书',   'reading',    '书评与读书笔记',                       5, '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(6,  '开源',   'opensource', '开源项目与社区贡献',                   6, '2024-01-01 00:00:00', '2024-01-01 00:00:00');

-- ========================
-- 标签
-- ========================
INSERT INTO tags (id, name, slug, description, created_at, updated_at) VALUES
(1,  'Go',       'go',           'Go 语言相关',          '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(2,  'Rust',     'rust',         'Rust 语言相关',        '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(3,  'Python',   'python',       'Python 语言相关',      '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(4,  'JavaScript','javascript',  'JavaScript 相关',      '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(5,  'TypeScript','typescript',  'TypeScript 相关',      '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(6,  'Docker',   'docker',       '容器化相关',           '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(7,  'Linux',    'linux',        'Linux 系统相关',       '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(8,  'MySQL',    'mysql',        '数据库相关',           '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(9,  'Redis',    'redis',        '缓存相关',             '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(10, '博客',    'blog',          '博客搭建与写作',       '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(11, '读书笔记','reading-notes', '书评与摘录',           '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(12, '工具推荐','tool-tips',     '效率工具推荐',         '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(13, '架构设计','architecture',  '系统与软件架构',       '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(14, '性能优化','performance',   '性能调优实践',         '2024-01-01 00:00:00', '2024-01-01 00:00:00'),
(15, '开源项目','oss-project',   '开源项目介绍',         '2024-01-01 00:00:00', '2024-01-01 00:00:00');

-- ========================
-- 文章
-- ========================
INSERT INTO posts (id, title, slug, content, summary, image, author, status, pinned, lang, password, password_hint, view_count, category_id, published_at, created_at, updated_at) VALUES

-- 1. 置顶：博客搭建全记录
(1, '用 Astro + Go 搭建这个博客的全过程', 'building-this-blog',
'# 用 Astro + Go 搭建这个博客的全过程

折腾了大半个月，终于把博客迁移到了全新的技术栈：**Astro SSR + Go 后端**。这篇文章记录整个过程，包括踩过的坑和最终的架构决策。

## 为什么要重新搭建

原来的静态博客方案（Hugo）已经用了三年，虽然稳定，但有几个痛点：

- 内容管理完全依赖本地文件，不方便在多设备写作
- 无法实现动态功能，如浏览量统计、密码保护文章
- 部署流程繁琐，每次改配置都要重新 build

## 技术选型

经过调研，最终选择：

| 层次 | 技术 |
|------|------|
| 前端框架 | Astro 6（SSR 模式）|
| UI 主题 | Firefly（基于 Fuwari 二次开发）|
| 后端 | Go + Gin + GORM |
| 数据库 | MySQL 8 |
| 部署 | 单进程：Go 服务 + QuickJS SSR 引擎 |

## 核心架构

```
clomery (Go 单进程)
  ├── :8080 — 前台
  │     ├── /api/*  → Go REST API
  │     └── /*      → Astro SSR（QuickJS 池）
  └── :8081 — 管理端
```

## 最大的挑战

最难的部分是让 Astro 在 QuickJS 里正确运行 markdown 渲染管道——KaTeX、Mermaid、PlantUML 这些插件每个都有自己的问题。最终通过 `createMarkdownProcessor` 创建单例渲染器解决了性能问题。

## 结语

现在每篇文章的 SSR 渲染约 400ms，对于个人博客完全可以接受。后续计划加入全文搜索和评论系统。',
'记录从 Hugo 静态博客迁移到 Astro SSR + Go 后端的全过程，包括技术选型、架构设计和踩坑经历。',
'', 'dxkite', 'published', 1, 'zh_CN', '', '', 2341, 10, '2026-06-01 10:00:00', '2026-06-01 09:00:00', '2026-06-01 10:00:00'),

-- 2. Go 并发
(2, 'Go 并发编程：goroutine 与 channel 实战', 'go-concurrency-goroutine-channel',
'# Go 并发编程：goroutine 与 channel 实战

Go 的并发模型基于 CSP（通信顺序进程），口号是：**不要通过共享内存来通信，要通过通信来共享内存**。

## goroutine 基础

goroutine 是 Go 运行时管理的轻量级线程，启动成本极低（初始栈约 2KB）。

```go
func main() {
    go func() {
        fmt.Println("hello from goroutine")
    }()
    time.Sleep(time.Millisecond) // 等待 goroutine 完成
}
```

## channel 通信

```go
func producer(ch chan<- int) {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)
}

func main() {
    ch := make(chan int, 5)
    go producer(ch)
    for v := range ch {
        fmt.Println(v)
    }
}
```

## select 多路复用

```go
func fanIn(ch1, ch2 <-chan string) <-chan string {
    out := make(chan string)
    go func() {
        for {
            select {
            case v := <-ch1:
                out <- v
            case v := <-ch2:
                out <- v
            }
        }
    }()
    return out
}
```

## 常见并发模式

1. **Worker Pool**：控制并发数量，避免资源耗尽
2. **Pipeline**：多阶段数据处理，每阶段一个 goroutine
3. **Fan-out / Fan-in**：并行处理后汇总结果

## 注意事项

- 永远不要从两个 goroutine 同时读写同一个变量（除非用 `sync` 包）
- channel 关闭后仍可读取剩余数据
- 避免 goroutine 泄漏：确保 goroutine 有退出路径',
'深入讲解 Go 并发编程核心概念：goroutine、channel、select，以及 Worker Pool、Pipeline 等常用并发模式。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1876, 1, '2026-05-20 14:00:00', '2026-05-20 13:00:00', '2026-05-20 14:00:00'),

-- 3. Rust 所有权
(3, 'Rust 所有权系统：从困惑到顿悟', 'rust-ownership-deep-dive',
'# Rust 所有权系统：从困惑到顿悟

每个学 Rust 的人都会经历同一段旅程：被借用检查器折磨 → 开始理解为什么 → 真香。

## 三条规则

1. 每个值有且只有一个所有者
2. 当所有者离开作用域，值被丢弃
3. 同一时刻，要么有一个可变引用，要么有任意多个不可变引用

```rust
fn main() {
    let s1 = String::from("hello");
    let s2 = s1; // s1 被移动，不再有效
    // println!("{}", s1); // 编译错误！
    println!("{}", s2); // OK
}
```

## 借用（Borrowing）

```rust
fn calculate_length(s: &String) -> usize {
    s.len()
} // s 离开作用域，但不 drop（它只是引用）

fn main() {
    let s1 = String::from("hello");
    let len = calculate_length(&s1);
    println!("The length of '{}' is {}.", s1, len);
}
```

## 生命周期

```rust
fn longest<''a>(x: &''a str, y: &''a str) -> &''a str {
    if x.len() > y.len() { x } else { y }
}
```

生命周期标注告诉编译器：返回值的生命周期至少和两个参数中较短的那个一样长。

## 实用建议

- 先写能跑的代码，再优化所有权
- `clone()` 不是坏事，先 clone 后优化
- 多读编译器错误信息，它们比你想的更有帮助',
'Rust 所有权、借用、生命周期三大核心概念的直观解释，从困惑到顿悟的学习路径。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1243, 1, '2026-05-10 09:00:00', '2026-05-10 08:00:00', '2026-05-10 09:00:00'),

-- 4. Docker
(4, 'Docker 容器化部署最佳实践', 'docker-deployment-best-practices',
'# Docker 容器化部署最佳实践

容器化已经成为现代应用部署的标准方式。这篇文章整理了我在生产环境中积累的 Docker 最佳实践。

## 精简镜像

```dockerfile
# 多阶段构建
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server ./cmd

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]
```

## 健康检查

```yaml
services:
  app:
    image: myapp:latest
    healthcheck:
      test: ["CMD", "wget", "-q", "-O", "-", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
```

## 资源限制

```yaml
deploy:
  resources:
    limits:
      cpus: "0.50"
      memory: 512M
    reservations:
      memory: 128M
```

## 日志管理

使用结构化日志 + 集中收集，不要让日志堆满磁盘：

```yaml
logging:
  driver: "json-file"
  options:
    max-size: "10m"
    max-file: "3"
```',
'整理生产环境中 Docker 容器化部署的最佳实践，包括多阶段构建、健康检查、资源限制和日志管理。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 987, 1, '2026-04-28 11:00:00', '2026-04-28 10:00:00', '2026-04-28 11:00:00'),

-- 5. MySQL 索引
(5, 'MySQL 索引优化：从原理到实战', 'mysql-index-optimization',
'# MySQL 索引优化：从原理到实战

索引是数据库性能优化的基础，理解 B+ 树原理才能用好索引。

## B+ 树结构

MySQL InnoDB 使用 B+ 树作为索引结构：
- 所有数据存储在叶子节点
- 叶子节点通过链表相连，支持范围查询
- 树高通常为 3-4 层，可存储千万级数据

## 索引失效场景

```sql
-- 1. 函数操作导致失效
SELECT * FROM users WHERE YEAR(created_at) = 2024; -- ❌
SELECT * FROM users WHERE created_at >= ''2024-01-01''; -- ✅

-- 2. 隐式类型转换
SELECT * FROM users WHERE phone = 13800138000; -- ❌ phone 是 varchar
SELECT * FROM users WHERE phone = ''13800138000''; -- ✅

-- 3. 最左前缀原则
-- 联合索引 (a, b, c)
SELECT * FROM t WHERE b = 1; -- ❌ 跳过 a
SELECT * FROM t WHERE a = 1 AND c = 1; -- ⚠️ 只用到 a 的索引
```

## EXPLAIN 分析

```sql
EXPLAIN SELECT * FROM orders
WHERE user_id = 100 AND status = ''paid''
ORDER BY created_at DESC
LIMIT 10;
```

关注：`type`（ref > range > index > ALL），`rows`，`Extra` 中的 `Using filesort`。

## 覆盖索引

```sql
-- 创建覆盖索引，避免回表
CREATE INDEX idx_user_status_time
ON orders(user_id, status, created_at);

-- 查询只需要这三列时，直接从索引读取
SELECT user_id, status, created_at FROM orders WHERE user_id = 100;
```',
'从 B+ 树原理出发，讲解 MySQL 索引失效场景、EXPLAIN 分析方法和覆盖索引优化技巧。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1654, 1, '2026-04-15 10:00:00', '2026-04-15 09:00:00', '2026-04-15 10:00:00'),

-- 6. Redis 缓存
(6, 'Redis 缓存设计模式与实践', 'redis-cache-design-patterns',
'# Redis 缓存设计模式与实践

Redis 不只是缓存，但作为缓存使用时有些模式需要特别注意。

## Cache-Aside（旁路缓存）

最常用的模式：

```go
func GetUser(ctx context.Context, userID int64) (*User, error) {
    key := fmt.Sprintf("user:%d", userID)

    // 1. 先查缓存
    val, err := rdb.Get(ctx, key).Result()
    if err == nil {
        var user User
        json.Unmarshal([]byte(val), &user)
        return &user, nil
    }

    // 2. 缓存 miss，查数据库
    user, err := db.GetUser(ctx, userID)
    if err != nil {
        return nil, err
    }

    // 3. 写入缓存
    data, _ := json.Marshal(user)
    rdb.Set(ctx, key, data, 30*time.Minute)

    return user, nil
}
```

## 缓存穿透防护

```go
// 缓存空值（防止频繁打穿数据库）
if user == nil {
    rdb.Set(ctx, key, "null", 5*time.Minute)
    return nil, ErrNotFound
}
```

## 缓存雪崩防护

```go
// 过期时间加随机抖动，避免同时过期
expiry := 30*time.Minute + time.Duration(rand.Intn(300))*time.Second
rdb.Set(ctx, key, data, expiry)
```

## 热点 Key 处理

热点 Key 可以通过本地缓存（sync.Map）做二级缓存，减轻 Redis 压力：

```go
var localCache sync.Map

func GetHotData(key string) interface{} {
    if v, ok := localCache.Load(key); ok {
        return v
    }
    // 从 Redis 获取并存入本地缓存...
}
```',
'Redis 缓存常用设计模式：Cache-Aside、缓存穿透防护、缓存雪崩防护和热点 Key 处理方案。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1123, 1, '2026-04-05 15:00:00', '2026-04-05 14:00:00', '2026-04-05 15:00:00'),

-- 7. TypeScript 高级类型
(7, 'TypeScript 高级类型体操实战', 'typescript-advanced-types',
'# TypeScript 高级类型体操实战

TypeScript 的类型系统图灵完备，可以实现很多令人惊叹的类型推导。

## 条件类型

```typescript
type IsString<T> = T extends string ? true : false;

type A = IsString<string>; // true
type B = IsString<number>; // false
```

## 映射类型

```typescript
type Readonly<T> = {
  readonly [P in keyof T]: T[P];
};

type Optional<T> = {
  [P in keyof T]?: T[P];
};

// 深度 Readonly
type DeepReadonly<T> = {
  readonly [P in keyof T]: T[P] extends object ? DeepReadonly<T[P]> : T[P];
};
```

## infer 关键字

```typescript
// 获取函数返回类型
type ReturnType<T> = T extends (...args: any[]) => infer R ? R : never;

// 获取 Promise 内层类型
type Awaited<T> = T extends Promise<infer U> ? Awaited<U> : T;

// 获取数组元素类型
type ElementType<T> = T extends (infer E)[] ? E : never;
```

## 模板字面量类型

```typescript
type EventName = `on${Capitalize<string>}`;
type Getter<T extends string> = `get${Capitalize<T>}`;
type Setter<T extends string> = `set${Capitalize<T>}`;

type UserGetter = Getter<"name" | "age">; // "getName" | "getAge"
```

## 实用工具类型

```typescript
// 选取部分属性为必填
type RequireFields<T, K extends keyof T> = Omit<T, K> & Required<Pick<T, K>>;

// 将联合类型转为交叉类型
type UnionToIntersection<U> =
  (U extends any ? (k: U) => void : never) extends (k: infer I) => void ? I : never;
```',
'深入 TypeScript 高级类型系统：条件类型、映射类型、infer 关键字和模板字面量类型的实战用法。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 892, 1, '2026-03-25 10:00:00', '2026-03-25 09:00:00', '2026-03-25 10:00:00'),

-- 8. Go 微服务
(8, 'Go 微服务架构实践：从单体到分布式', 'go-microservice-architecture',
'# Go 微服务架构实践：从单体到分布式

微服务不是银弹，但对于团队规模和业务复杂度到一定程度的系统，拆分是必要的。

## 什么时候应该拆分

- 团队规模超过 10 人，不同团队负责不同业务域
- 不同模块有显著不同的扩展需求
- 部署周期过长，小改动影响整个系统

## 服务通信

### gRPC（推荐用于内部服务）

```protobuf
syntax = "proto3";

service UserService {
  rpc GetUser(GetUserRequest) returns (User);
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
}

message User {
  int64 id = 1;
  string name = 2;
  string email = 3;
}
```

```go
// 客户端调用
conn, _ := grpc.Dial("user-service:50051", grpc.WithInsecure())
client := pb.NewUserServiceClient(conn)
user, _ := client.GetUser(ctx, &pb.GetUserRequest{Id: 123})
```

## 服务发现

```go
// 使用 consul 注册服务
registration := &consulapi.AgentServiceRegistration{
    ID:      "user-service-1",
    Name:    "user-service",
    Port:    8080,
    Check: &consulapi.AgentServiceCheck{
        HTTP:     "http://localhost:8080/health",
        Interval: "10s",
        Timeout:  "5s",
    },
}
```

## 分布式追踪

```go
// 使用 OpenTelemetry
tracer := otel.Tracer("user-service")
ctx, span := tracer.Start(ctx, "GetUser")
defer span.End()

span.SetAttributes(attribute.Int64("user.id", userID))
```',
'从单体应用逐步演进到微服务架构的实践经验，包括拆分时机、gRPC 通信、服务发现和分布式追踪。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 743, 1, '2026-03-15 14:00:00', '2026-03-15 13:00:00', '2026-03-15 14:00:00'),

-- 9. Linux 调优
(9, 'Linux 系统性能调优实战', 'linux-performance-tuning',
'# Linux 系统性能调优实战

服务器性能问题排查是一门艺术，需要系统性地分析。

## 性能分析工具箱

```bash
# CPU 使用率
top -bn1 | grep "Cpu(s)"
mpstat -P ALL 1

# 内存
free -h
vmstat 1 5

# I/O
iostat -x 1 5
iotop -o

# 网络
ss -s          # socket 统计
netstat -antp  # 连接详情
iftop -i eth0  # 实时流量
```

## TCP 参数调优

```bash
# /etc/sysctl.conf
net.ipv4.tcp_max_syn_backlog = 65535
net.core.somaxconn = 65535
net.ipv4.tcp_fin_timeout = 30
net.ipv4.tcp_keepalive_time = 1200
net.ipv4.ip_local_port_range = 10000 65535

# 使配置生效
sysctl -p
```

## 文件描述符限制

```bash
# /etc/security/limits.conf
* soft nofile 65535
* hard nofile 65535

# 验证
ulimit -n
```

## CPU 亲和性

```bash
# 将进程绑定到特定 CPU 核心
taskset -cp 0,1,2,3 <pid>

# 使用 numactl 控制 NUMA 节点
numactl --cpunodebind=0 --membind=0 ./server
```',
'Linux 服务器性能调优实战：CPU、内存、I/O、网络的分析工具和关键参数配置。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 634, 1, '2026-03-05 10:00:00', '2026-03-05 09:00:00', '2026-03-05 10:00:00'),

-- 10. Python 异步
(10, 'Python asyncio 异步编程完全指南', 'python-asyncio-complete-guide',
'# Python asyncio 异步编程完全指南

asyncio 是 Python 3.4 引入的异步 I/O 框架，在 I/O 密集型场景下能显著提升性能。

## 基础概念

```python
import asyncio

async def hello():
    print("Hello")
    await asyncio.sleep(1)  # 非阻塞等待
    print("World")

asyncio.run(hello())
```

## 并发执行

```python
async def fetch(url: str) -> str:
    async with aiohttp.ClientSession() as session:
        async with session.get(url) as resp:
            return await resp.text()

async def main():
    urls = ["https://api.example.com/1", "https://api.example.com/2"]
    # 并发执行，而不是串行
    results = await asyncio.gather(*[fetch(url) for url in urls])
    return results
```

## 异步上下文管理器

```python
class AsyncDatabase:
    async def __aenter__(self):
        self.conn = await create_connection()
        return self.conn

    async def __aexit__(self, *args):
        await self.conn.close()

async def main():
    async with AsyncDatabase() as db:
        result = await db.query("SELECT * FROM users")
```

## 常见陷阱

```python
# ❌ 错误：在 async 函数中调用阻塞操作
async def bad():
    time.sleep(1)  # 阻塞整个事件循环！

# ✅ 正确：使用 loop.run_in_executor
async def good():
    loop = asyncio.get_event_loop()
    await loop.run_in_executor(None, time.sleep, 1)
```',
'Python asyncio 异步编程从基础到实战：协程、并发执行、异步上下文管理器，以及常见陷阱的规避方法。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 521, 1, '2026-02-25 11:00:00', '2026-02-25 10:00:00', '2026-02-25 11:00:00'),

-- 11. 2025 年度总结
(11, '2025 年度总结：技术与生活', 'annual-summary-2025',
'# 2025 年度总结：技术与生活

又一年过去了。按惯例写个年度总结，记录今年的收获与遗憾。

## 技术成长

今年最大的技术收获是系统学习了 Rust。从一开始被借用检查器折磨，到现在能比较流畅地写实际项目，花了大概三个月时间。

另一个收获是对分布式系统有了更深的理解，读完了《Designing Data-Intensive Applications》，强烈推荐给每个后端工程师。

## 读了哪些书

**技术书：**
- 《Designing Data-Intensive Applications》★★★★★
- 《Rust 程序设计语言》★★★★★
- 《数据库系统内幕》★★★★☆

**非技术书：**
- 《置身事内》——理解中国经济的必读书
- 《万历十五年》——换个视角看历史
- 《穷查理宝典》——思维模型的宝库

## 遗憾的事

- 计划写 52 篇博客，实际只写了 18 篇
- 健身计划执行率不到 40%
- 有几个开源项目 issue 拖了太久没处理

## 2026 计划

1. 把博客迁移完成（已在做了）
2. 每月至少 2 篇有深度的技术文章
3. 为 1-2 个开源项目做出实质性贡献',
'2025 年度总结，记录技术成长、读书清单、遗憾和 2026 年的计划。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1892, 2, '2026-01-05 20:00:00', '2026-01-05 19:00:00', '2026-01-05 20:00:00'),

-- 12. 极简工作流
(12, '极简主义工作流：少即是多', 'minimalist-workflow',
'# 极简主义工作流：少即是多

工具越用越多，效率反而越来越低。今年做了一次大清理，把工具数量砍到原来的 1/3，工作效率反而提升了。

## 我的最小工具集

**写作：** Obsidian（本地 Markdown）
**代码：** Neovim + tmux
**任务管理：** 纸笔 + 每日清单
**浏览器：** Firefox + uBlock Origin

## 为什么少即是多

每个工具都有学习成本和维护成本。当你有 20 个工具时：
- 你需要记住每个工具放什么内容
- 工具之间的同步和迁移是持续的负担
- 切换工具本身就是上下文切换

## 专注的秘诀

真正的极简不是减少工具，而是减少**需要做决定的次数**。

- 固定的工作时间段
- 固定的休息时间
- 不在工作时间看新闻和社交媒体

## 关于 GTD

GTD 对我来说太复杂了。我用的是简化版：

1. 每天早上写出今天最重要的 3 件事
2. 先做最难的那件
3. 晚上复盘',
'从 20+ 工具减到 7 个的极简工作流实践，以及为什么少即是多的思考。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 678, 2, '2025-12-20 09:00:00', '2025-12-20 08:00:00', '2025-12-20 09:00:00'),

-- 13. 开源贡献指南
(13, '如何开始为开源项目做贡献', 'how-to-contribute-to-open-source',
'# 如何开始为开源项目做贡献

很多人想参与开源但不知道从哪里开始。这篇文章整理了实用的入门路径。

## 从使用者到贡献者

最好的切入点是你日常使用的工具。当你遇到 bug 或缺少某个功能时，这就是一个贡献机会。

## 第一个 PR 应该做什么

**适合新手的任务：**
- 修复文档错误或补充说明
- 添加缺失的测试用例
- 修复标记为 `good first issue` 的 bug

**避免作为第一个 PR：**
- 大规模重构
- 未讨论的新功能
- 性能优化（需要 benchmark 数据）

## 贡献流程

```bash
# 1. Fork 仓库并克隆
git clone https://github.com/your-username/project.git
cd project

# 2. 创建功能分支
git checkout -b fix/typo-in-readme

# 3. 修改并提交
git commit -m "fix: correct typo in README"

# 4. 推送并创建 PR
git push origin fix/typo-in-readme
```

## PR 描述模板

```markdown
## 问题
修复了 #123，README 中有拼写错误

## 改动
- 修正 "occured" → "occurred"
- 补充了缺失的代码示例

## 测试
本地验证文档渲染正确
```

## 长期参与

一次性 PR 贡献者很多，但长期贡献者才真正推动项目发展。选择一个你真正使用且有兴趣的项目，持续关注它的 issue 和讨论。',
'从使用者成为开源贡献者的实用指南：选择项目、第一个 PR 做什么、贡献流程和长期参与策略。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 543, 6, '2025-12-10 14:00:00', '2025-12-10 13:00:00', '2025-12-10 14:00:00'),

-- 14. Neovim 配置
(14, 'Neovim 配置全攻略：打造 IDE 级体验', 'neovim-config-complete-guide',
'# Neovim 配置全攻略：打造 IDE 级体验

抛弃 VSCode 切换到 Neovim 三个月后，我的编码速度快了，手腕也不酸了。

## 为什么选择 Neovim

- 启动速度：VSCode 3-5s vs Neovim <100ms
- 资源占用：VSCode 500MB+ vs Neovim 30MB
- 键位：Vim 键位减少手离开键盘的次数
- 可定制性：每一行配置你都知道它做什么

## 最小可用配置

```lua
-- init.lua
vim.opt.number = true
vim.opt.relativenumber = true
vim.opt.tabstop = 4
vim.opt.shiftwidth = 4
vim.opt.expandtab = true
vim.opt.termguicolors = true

-- Leader 键
vim.g.mapleader = " "

-- 快捷键
vim.keymap.set("n", "<leader>e", vim.cmd.Ex)
vim.keymap.set("n", "<C-d>", "<C-d>zz")
vim.keymap.set("n", "<C-u>", "<C-u>zz")
```

## 必备插件

```lua
-- lazy.nvim 插件管理
{
    "nvim-treesitter/nvim-treesitter",   -- 语法高亮
    "neovim/nvim-lspconfig",             -- LSP 配置
    "hrsh7th/nvim-cmp",                  -- 自动补全
    "nvim-telescope/telescope.nvim",     -- 模糊搜索
    "lewis6991/gitsigns.nvim",           -- Git 集成
}
```

## LSP 配置（Go 示例）

```lua
require("lspconfig").gopls.setup({
    settings = {
        gopls = {
            gofumpt = true,
            staticcheck = true,
            analyses = { unusedparams = true },
        },
    },
})
```',
'从零开始配置 Neovim：最小可用配置、必备插件选择和 Go/TypeScript LSP 配置，打造 IDE 级开发体验。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1245, 4, '2025-11-25 10:00:00', '2025-11-25 09:00:00', '2025-11-25 10:00:00'),

-- 15. Git 进阶
(15, 'Git 进阶技巧：超越 add commit push', 'git-advanced-tips',
'# Git 进阶技巧：超越 add commit push

大多数人只用 Git 的 5% 功能。掌握这些进阶技巧，让版本控制真正为你服务。

## 交互式暂存

```bash
# 只暂存文件的部分改动
git add -p

# 选择要暂存的 hunk：
# y = 暂存
# n = 跳过
# s = 拆分为更小的 hunk
# e = 手动编辑
```

## 修改提交历史

```bash
# 修改最近一次提交（内容 + 消息）
git commit --amend

# 交互式变基：整理最近 5 次提交
git rebase -i HEAD~5
# pick   = 保留
# reword = 修改提交消息
# squash = 合并到上一个提交
# drop   = 删除
```

## git bisect 二分查找 Bug

```bash
git bisect start
git bisect bad HEAD          # 当前有 bug
git bisect good v1.0.0       # v1.0.0 是好的

# Git 自动切换到中间版本，你验证后标记：
git bisect good   # 或 git bisect bad

# 找到 bug 引入的提交后
git bisect reset
```

## 实用别名

```bash
git config --global alias.lg "log --oneline --graph --decorate --all"
git config --global alias.st "status -sb"
git config --global alias.unstage "reset HEAD --"
git config --global alias.last "log -1 HEAD --stat"
```

## 暂存与恢复

```bash
git stash push -m "WIP: feature-x"
git stash list
git stash pop stash@{1}
```',
'超越 add/commit/push 的 Git 进阶技巧：交互式暂存、修改历史、bisect 调试和实用别名配置。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 876, 4, '2025-11-15 14:00:00', '2025-11-15 13:00:00', '2025-11-15 14:00:00'),

-- 16. DDIA 读后感
(16, '《设计数据密集型应用》读后感', 'ddia-book-review',
'# 《设计数据密集型应用》读后感

这是我读过的最好的技术书之一，没有之一。每个后端工程师都应该读这本书。

## 这本书讲什么

DDIA（Designing Data-Intensive Applications）系统讲述了构建可靠、可扩展、可维护的数据系统所需的知识：

- **第一部分：数据系统基础**——可靠性、可扩展性、可维护性的定义
- **第二部分：分布式数据**——复制、分片、事务、一致性
- **第三部分：派生数据**——批处理、流处理、数据集成

## 最有收获的章节

**第5章：复制**

理解了为什么最终一致性不是"弱一致性"，而是一种明确的工程权衡。读懂了 Raft 和 Paxos 的核心思想（不需要掌握实现细节）。

**第7章：事务**

终于搞清楚了各种隔离级别的实际含义：读已提交 ≠ 可重复读 ≠ 串行化，以及 MySQL 默认的 RR 级别为什么不能防止幻读。

**第11章：流处理**

理解了为什么 Kafka 不只是消息队列，以及事件溯源（Event Sourcing）架构的优势。

## 一句话总结

> 没有银弹。每个数据库、消息队列的设计决策都是权衡。理解这些权衡，才能在正确的场景选择正确的工具。

**评分：** ★★★★★',
'《Designing Data-Intensive Applications》读后感，重点讲复制、事务和流处理三章的核心收获。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 934, 5, '2025-11-05 20:00:00', '2025-11-05 19:00:00', '2025-11-05 20:00:00'),

-- 17. 代码整洁之道
(17, '《代码整洁之道》：这些建议我不全同意', 'clean-code-review',
'# 《代码整洁之道》：这些建议我不全同意

Clean Code 是经典，但并非所有建议都经得起时间考验。写这篇文章分享我的看法。

## 认同的部分

**函数应该短小**：一个函数只做一件事，这条至今仍然正确。当你的函数超过 30 行，几乎总是可以提取出更有语义的子函数。

**有意义的命名**：`d` 不如 `elapsedTimeInDays`，这没什么可争议的。

**注释应该解释为什么，而不是什么**：好的代码本身就是文档，注释用来解释那些代码无法表达的 WHY。

## 不认同的部分

**单一出口原则**：书中建议函数只有一个 return。但在现代语言中，提前 return（Guard Clause）通常让代码更清晰：

```go
// 🙅 书中推荐
func process(user *User) error {
    var err error
    if user != nil {
        if user.Active {
            // 真正的逻辑在这里
        } else {
            err = ErrInactive
        }
    } else {
        err = ErrNilUser
    }
    return err
}

// 👍 提前返回更清晰
func process(user *User) error {
    if user == nil { return ErrNilUser }
    if !user.Active { return ErrInactive }
    // 真正的逻辑在这里
    return nil
}
```

**测试覆盖率**：书中对测试的态度有点过于绝对。100% 覆盖率往往会导致大量无意义的测试，反而增加维护负担。

## 结论

Clean Code 是 2008 年写的书，那时 Go 还没诞生，函数式编程还不流行。把它当作思考框架，而不是规则手册。

**评分：** ★★★★☆',
'《代码整洁之道》读后感，分享认同的理念和持保留意见的建议，以及如何辩证地阅读经典技术书。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 756, 5, '2025-10-25 15:00:00', '2025-10-25 14:00:00', '2025-10-25 15:00:00'),

-- 18. 架构演进
(18, '从 CRUD 到事件驱动：一次架构演进实录', 'crud-to-event-driven-architecture',
'# 从 CRUD 到事件驱动：一次架构演进实录

这是一次真实的架构演进经历。系统从简单的 CRUD 逐步演化为事件驱动架构，记录了每次决策背后的驱动因素。

## 起点：简单的 CRUD

```
[客户端] → [API 服务器] → [MySQL]
```

初期这个架构完全足够。15 个 API，5 张表，每天几百请求。

## 第一次演进：加缓存

QPS 到 5000 后，MySQL 成为瓶颈。加了 Redis 缓存热点数据。

```
[客户端] → [API] → [Redis] ←→ [MySQL]
```

但引入了新问题：缓存一致性。选择了 Cache-Aside 模式，接受短暂的不一致。

## 第二次演进：消息队列解耦

订单创建需要：发邮件、更新库存、通知物流。同步调用导致 P99 延迟飙升。

```
[API] → [Kafka]
         ├→ [邮件服务]
         ├→ [库存服务]
         └→ [物流服务]
```

关键决策：邮件发送失败不应该导致订单创建失败。异步化后 API 延迟从 800ms 降到 50ms。

## 第三次演进：事件溯源

```go
type OrderEvent struct {
    OrderID   string
    EventType string  // "created", "paid", "shipped"
    Payload   []byte
    OccuredAt time.Time
}

// 状态由事件回放得出，而非直接存储
func replayOrder(events []OrderEvent) *Order {
    order := &Order{}
    for _, e := range events {
        order.Apply(e)
    }
    return order
}
```

这次演进让审计日志成为架构的一等公民，而不是事后追加的功能。

## 教训

架构演进要由真实的问题驱动，而不是提前设计一个"完美"的架构。每次演进都有成本，要确保收益大于成本。',
'真实的架构演进记录：从简单 CRUD 到缓存、消息队列再到事件溯源，每次演进背后的驱动因素和权衡。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1034, 1, '2025-10-15 10:00:00', '2025-10-15 09:00:00', '2025-10-15 10:00:00'),

-- 19. 性能压测
(19, '性能压测方法论：如何测出真实的系统极限', 'performance-testing-methodology',
'# 性能压测方法论：如何测出真实的系统极限

压测不只是"跑一下 wrk 看 QPS"，有方法论才能得到有价值的结论。

## 压测目标

在压测前必须明确：
1. 系统的 SLA 是什么？（P99 < 100ms，错误率 < 0.1%）
2. 期望支撑的并发量？
3. 压测模拟的用户行为是否真实？

## 工具选择

```bash
# wrk：简单 HTTP 压测
wrk -t12 -c400 -d30s http://localhost:8080/api/posts

# k6：脚本化压测，更接近真实场景
k6 run script.js

# vegeta：固定 RPS 的压测（更精确）
echo "GET http://localhost:8080/api/posts" | \
  vegeta attack -rate=1000 -duration=60s | \
  vegeta report
```

## k6 脚本示例

```javascript
import http from ''k6/http'';
import { check, sleep } from ''k6'';

export const options = {
  stages: [
    { duration: ''2m'', target: 100 },   // 爬升到 100 VU
    { duration: ''5m'', target: 100 },   // 维持 100 VU
    { duration: ''2m'', target: 200 },   // 爬升到 200 VU
    { duration: ''5m'', target: 200 },   // 维持 200 VU
    { duration: ''2m'', target: 0 },     // 降回 0
  ],
};

export default function() {
  const res = http.get(''http://localhost:8080/api/posts'');
  check(res, { ''status is 200'': (r) => r.status === 200 });
  sleep(1);
}
```

## 关注的指标

- **吞吐量（RPS）**：系统每秒处理的请求数
- **延迟分布**：P50、P95、P99（不要只看平均值）
- **错误率**：超过 0.1% 就需要关注
- **资源使用率**：CPU、内存、连接数

## 常见误区

- 用平均响应时间衡量性能（应该用 P99）
- 压测环境和生产差异太大（数据量、网络、硬件）
- 忽略 GC 压力（Java/Go 应用在压测后期 GC 会明显影响延迟）',
'性能压测方法论：明确目标、选择工具、k6 脚本编写和关键指标分析，以及常见误区规避。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 689, 1, '2025-10-05 14:00:00', '2025-10-05 13:00:00', '2025-10-05 14:00:00'),

-- 20. JS 事件循环
(20, 'JavaScript 事件循环深度解析', 'javascript-event-loop-deep-dive',
'# JavaScript 事件循环深度解析

面试被问到事件循环，背完答案还是说不清楚？因为你没有从底层理解它。

## 为什么需要事件循环

JavaScript 是单线程的，但浏览器需要同时处理网络请求、定时器、用户交互……事件循环就是解决这个矛盾的机制。

## 执行栈与任务队列

```
执行栈（Call Stack）         任务队列（Task Queue）
┌─────────────────┐         ┌────────────────────┐
│  setTimeout CB  │  ←←←   │  setTimeout CB      │
│  fetch CB       │         │  click handler      │
│  main()         │         └────────────────────┘
└─────────────────┘
        ↑
        │ 当栈为空时取任务
```

## 宏任务 vs 微任务

```javascript
console.log(''1'');

setTimeout(() => console.log(''2''), 0);  // 宏任务

Promise.resolve().then(() => console.log(''3''));  // 微任务

console.log(''4'');

// 输出顺序：1 → 4 → 3 → 2
// 微任务（Promise）优先于宏任务（setTimeout）
```

## 深度示例

```javascript
async function async1() {
    console.log(''async1 start'');
    await async2();
    console.log(''async1 end'');  // 微任务
}

async function async2() {
    console.log(''async2'');
}

console.log(''start'');
setTimeout(() => console.log(''timeout''), 0);  // 宏任务
async1();
console.log(''end'');

// 输出：start → async1 start → async2 → end → async1 end → timeout
```

## Node.js 的事件循环

Node.js 的事件循环有 6 个阶段，`setImmediate` vs `setTimeout` 的执行顺序是经典面试题，但实际开发中几乎不重要——重要的是理解 `process.nextTick` 比 Promise 微任务更早执行。',
'从底层理解 JavaScript 事件循环：执行栈、宏任务微任务的执行顺序，以及 async/await 背后的机制。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1123, 1, '2025-09-25 10:00:00', '2025-09-25 09:00:00', '2025-09-25 10:00:00'),

-- 21. 软件开发哲学
(21, '我的软件开发哲学：10 年后的反思', 'software-development-philosophy',
'# 我的软件开发哲学：10 年后的反思

写代码 10 年，改变了很多想法。这篇文章是一次回顾。

## 关于设计

**早期想法：** 应该提前设计好完整的架构再开始编码。
**现在的想法：** 你不可能在写第一行代码之前就设计出完美的架构。好的设计来自迭代，不来自预见。

## 关于复杂性

**早期想法：** 复杂的代码说明开发者很厉害。
**现在的想法：** 能把复杂问题写成简单代码，才是真正的水平。我现在最佩服的代码是那些我能一眼读懂的代码。

## 关于测试

**早期想法：** TDD 太慢了，写功能才是重点。
**现在的想法：** 不可测试的代码往往设计也不好。写测试不是额外工作，是设计过程的一部分。

但我不追求 100% 覆盖率。测试应该测试行为，而不是实现细节。

## 关于技术选型

**早期想法：** 用最新的技术，显示我跟得上时代。
**现在的想法：** 无聊的技术往往是更好的选择。5 年前就稳定的技术，文档、社区、坑都更完善。

## 不变的信条

- 代码是给人读的，顺便让机器执行
- 简单胜于聪明
- 先让它工作，再让它正确，最后让它快',
'写代码 10 年后的软件开发哲学反思：关于设计、复杂性、测试和技术选型的变化与坚守。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 1456, 3, '2025-09-15 20:00:00', '2025-09-15 19:00:00', '2025-09-15 20:00:00'),

-- 22. Go 泛型
(22, 'Go 泛型编程实践：什么时候该用泛型', 'go-generics-when-to-use',
'# Go 泛型编程实践：什么时候该用泛型

Go 1.18 引入泛型，但并不是所有地方都适合用。本文讨论泛型的正确使用场景。

## 泛型适合的场景

### 通用数据结构

```go
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}
```

### 通用算法

```go
func Map[T, U any](slice []T, f func(T) U) []U {
    result := make([]U, len(slice))
    for i, v := range slice {
        result[i] = f(v)
    }
    return result
}

func Filter[T any](slice []T, pred func(T) bool) []T {
    var result []T
    for _, v := range slice {
        if pred(v) {
            result = append(result, v)
        }
    }
    return result
}
```

## 泛型不适合的场景

```go
// ❌ 不要为了泛型而泛型
func PrintAny[T any](v T) {
    fmt.Println(v)
}

// ✅ 直接用 fmt.Println 就够了
fmt.Println(v)
```

## 类型约束

```go
type Number interface {
    int | int32 | int64 | float32 | float64
}

func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}
```

## 经验之谈

- 先写具体类型，当你发现三次以上重复模式，再考虑泛型
- 泛型适合库代码，业务代码里要谨慎
- 类型约束过复杂时，用接口可能更清晰',
'Go 泛型的正确使用场景：通用数据结构、通用算法，以及什么时候不应该用泛型的判断原则。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 678, 1, '2025-09-05 10:00:00', '2025-09-05 09:00:00', '2025-09-05 10:00:00'),

-- 23. Rust 异步
(23, 'Rust 异步运行时：tokio 内部原理剖析', 'rust-async-tokio-internals',
'# Rust 异步运行时：tokio 内部原理剖析

`async/await` 是语法糖，真正的工作是由运行时完成的。理解 tokio 的内部机制，能帮你写出更高效的异步代码。

## Future 的本质

Rust 的 `Future` 是一个状态机：

```rust
// async fn 会被编译器转换为类似这样的结构
enum MyFuture {
    Start,
    WaitingForIO { waker: Waker },
    Done(Result<String, Error>),
}

impl Future for MyFuture {
    type Output = Result<String, Error>;

    fn poll(&mut self, cx: &mut Context<''_>) -> Poll<Self::Output> {
        match self {
            MyFuture::Start => {
                // 开始 I/O 操作，注册 waker
                *self = MyFuture::WaitingForIO { waker: cx.waker().clone() };
                Poll::Pending
            }
            MyFuture::WaitingForIO { waker } => {
                // 检查 I/O 是否完成
                if io_ready() {
                    Poll::Ready(Ok("result".to_string()))
                } else {
                    Poll::Pending
                }
            }
            MyFuture::Done(_) => panic!("polled after completion"),
        }
    }
}
```

## tokio 的调度器

tokio 使用工作窃取（Work Stealing）调度算法：

- 每个工作线程有自己的本地队列
- 空闲线程从其他线程"偷取"任务
- 减少跨线程竞争，提高 CPU 利用率

## 阻塞操作的处理

```rust
// 在 tokio 中运行 CPU 密集或阻塞操作
let result = tokio::task::spawn_blocking(|| {
    // 这里可以做阻塞操作
    std::fs::read_to_string("huge_file.txt")
}).await?;
```

## 实用建议

- `tokio::spawn` 用于独立的并发任务
- `join!` 用于并发等待多个 Future
- `select!` 用于竞争多个 Future（取最先完成的）
- 避免在 async 上下文中做 CPU 密集计算',
'深入 tokio 异步运行时内部原理：Future 状态机、工作窃取调度器和阻塞操作的正确处理方式。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 534, 1, '2025-08-25 10:00:00', '2025-08-25 09:00:00', '2025-08-25 10:00:00'),

-- 24. 独立开发
(24, '独立开发一年：没有想象中那么难，也没有想象中那么容易', 'indie-dev-one-year',
'# 独立开发一年：没有想象中那么难，也没有想象中那么容易

从大公司辞职做独立开发满一年了，写这篇文章记录真实感受。

## 为什么选择独立开发

不是因为钱——初期收入肯定比原来少。主要是：

1. 想做自己真正想做的产品
2. 厌倦了会议和汇报
3. 想验证自己在没有团队的情况下能做什么

## 第一个产品：失败案例

做了三个月的 SaaS 工具，功能完备，设计精美，0 付费用户。

原因很简单：**我在解决一个没人愿意付钱解决的问题。**

教训：先验证需求，再写代码。最好的验证方式是在写代码之前就找到愿意预付费的用户。

## 第二个尝试

改变策略：找到一个我自己有强需求的问题，同时在社区调研是否有人有同样需求。

花了 2 周验证，确认有至少 20 人愿意付钱，才开始开发。

目前每月有稳定的 MRR，不多，但在增长。

## 独立开发的真实状态

**好的方面：**
- 时间完全自主
- 每个决策都是自己的
- 做出来的东西真的被人用很有成就感

**难的方面：**
- 孤独，没有人随时讨论技术问题
- 营销和获客比写代码难多了
- 收入不稳定带来的心理压力

## 给想独立开发的人

- 先存够 12 个月的生活费
- 把想法说出来，听别人的反馈（不是展示）
- 做 10 个小产品，比做 1 个大产品更容易找到感觉',
'独立开发一年的真实记录：失败的第一个产品、改变策略后的转机，以及独立开发的真实状态和建议。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 2134, 2, '2025-08-15 20:00:00', '2025-08-15 19:00:00', '2025-08-15 20:00:00'),

-- 25. 人月神话
(25, '《人月神话》：50 年前的洞见为何至今有效', 'mythical-man-month-review',
'# 《人月神话》：50 年前的洞见为何至今有效

1975 年出版的书，2025 年读来依然句句戳心。

## 核心论点

**人月不可互换。** 往一个延期的项目增加人手，只会让项目更晚完成。

原因：
- 新成员需要培训时间
- 沟通开销随人数平方增长
- 任务有不可并行的部分

## 概念完整性

> 我坚持认为，概念完整性是系统设计中最重要的考量因素。

宁愿有一个功能较少但内部一致的系统，也不要有很多功能但内部矛盾的系统。这解释了为什么委员会设计的语言往往比一个人设计的差。

## 第二系统效应

第一个系统：谦逊，因为你还不确定自己在做什么。
第二个系统：危险，因为你过于自信，会把第一个系统没实现的所有想法都塞进来。

## 没有银弹

> 在未来十年内，没有任何技术或管理上的突破能够让软件开发的生产率提高一个数量级。

这是 1987 年说的话，至今仍然正确。AI 辅助编程让写代码更快，但理解需求、设计系统、调试问题依然是人的工作。

## 评分

★★★★★

每个软件团队的管理者都应该读这本书，每个想理解"为什么软件开发这么难"的程序员也应该读。',
'《人月神话》读后感：人月不可互换、概念完整性、第二系统效应和没有银弹——50 年前的洞见为何至今有效。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 843, 5, '2025-08-05 20:00:00', '2025-08-05 19:00:00', '2025-08-05 20:00:00'),

-- 26. 密码保护测试文章
(26, '私人备忘：服务器配置记录', 'private-server-config',
'# 私人备忘：服务器配置记录

这是一篇密码保护文章，用于测试密码保护功能。

## 服务器信息

此处包含敏感配置信息，已通过密码保护。',
'密码保护测试文章。',
'', 'dxkite', 'published', 0, 'zh_CN', 'test123', '提示：三位数字加字母', 0, NULL, '2025-07-20 10:00:00', '2025-07-20 09:00:00', '2025-07-20 10:00:00'),

-- 27. Go context
(27, 'Go context 包：正确使用与常见误区', 'go-context-best-practices',
'# Go context 包：正确使用与常见误区

`context` 是 Go 标准库中最常用也最容易误用的包之一。

## context 的三个用途

1. **取消信号传递**：父 goroutine 通知子 goroutine 停止
2. **超时控制**：请求必须在指定时间内完成
3. **请求作用域的值传递**：如 traceID、userID

## 正确用法

```go
// 带超时的 HTTP 请求
func fetchWithTimeout(url string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel() // 重要！即使提前完成也要调用 cancel

    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}
```

```go
// 传递请求 ID
type contextKey string
const requestIDKey contextKey = "requestID"

func withRequestID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, requestIDKey, id)
}

func getRequestID(ctx context.Context) string {
    id, _ := ctx.Value(requestIDKey).(string)
    return id
}
```

## 常见误区

```go
// ❌ 不要把 context 存储在结构体中
type Service struct {
    ctx context.Context // 错！
}

// ✅ context 应该作为函数的第一个参数传入
func (s *Service) DoWork(ctx context.Context) error {
    // ...
}
```

```go
// ❌ 不要忽略 cancel
ctx, _ := context.WithTimeout(parent, 5*time.Second) // 忘记调用 cancel，导致泄漏

// ✅ 始终 defer cancel
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()
```

## 检查取消

```go
func longOperation(ctx context.Context) error {
    for i := 0; i < 1000; i++ {
        select {
        case <-ctx.Done():
            return ctx.Err() // context.Canceled 或 context.DeadlineExceeded
        default:
            doWork(i)
        }
    }
    return nil
}
```',
'Go context 包的三个核心用途、正确用法示例，以及最常见的误用场景：存储在结构体、忽略 cancel 函数。',
'', 'dxkite', 'published', 0, 'zh_CN', '', '', 923, 1, '2025-07-15 10:00:00', '2025-07-15 09:00:00', '2025-07-15 10:00:00');

-- ========================
-- 文章-标签关联
-- ========================
INSERT INTO post_tags (post_id, tag_id, created_at) VALUES
-- 1. 搭建博客：博客, 工具推荐
(1, 10, NOW()), (1, 12, NOW()),
-- 2. Go 并发：Go, 架构设计
(2, 1, NOW()), (2, 13, NOW()),
-- 3. Rust 所有权：Rust
(3, 2, NOW()),
-- 4. Docker：Docker
(4, 6, NOW()),
-- 5. MySQL 索引：MySQL, 性能优化
(5, 8, NOW()), (5, 14, NOW()),
-- 6. Redis：Redis, 性能优化
(6, 9, NOW()), (6, 14, NOW()),
-- 7. TypeScript：TypeScript, JavaScript
(7, 5, NOW()), (7, 4, NOW()),
-- 8. Go 微服务：Go, 架构设计
(8, 1, NOW()), (8, 13, NOW()),
-- 9. Linux 调优：Linux, 性能优化
(9, 7, NOW()), (9, 14, NOW()),
-- 10. Python asyncio：Python
(10, 3, NOW()),
-- 11. 年度总结：读书笔记
(11, 11, NOW()),
-- 12. 极简工作流：工具推荐
(12, 12, NOW()),
-- 13. 开源贡献：开源项目
(13, 15, NOW()),
-- 14. Neovim：Linux, 工具推荐
(14, 7, NOW()), (14, 12, NOW()),
-- 15. Git：工具推荐
(15, 12, NOW()),
-- 16. DDIA 读后感：读书笔记, 架构设计
(16, 11, NOW()), (16, 13, NOW()),
-- 17. 代码整洁之道：读书笔记
(17, 11, NOW()),
-- 18. 架构演进：架构设计, 性能优化
(18, 13, NOW()), (18, 14, NOW()),
-- 19. 性能压测：性能优化
(19, 14, NOW()),
-- 20. JS 事件循环：JavaScript, TypeScript
(20, 4, NOW()),
-- 21. 软件开发哲学：（无标签，属随笔）
-- 22. Go 泛型：Go
(22, 1, NOW()),
-- 23. Rust 异步：Rust
(23, 2, NOW()),
-- 24. 独立开发：博客
(24, 10, NOW()),
-- 25. 人月神话：读书笔记
(25, 11, NOW()),
-- 26. 密码文章：（无标签）
-- 27. Go context：Go
(27, 1, NOW());

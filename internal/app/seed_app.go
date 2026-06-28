package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"clomery/internal/infra"
	friendmodel "clomery/internal/modules/friend/model"
	"clomery/internal/modules/post/model"
	sitecfgmodel "clomery/internal/modules/sitecfg/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SeedApp 测试数据填充脚本
type SeedApp struct {
	db *gorm.DB
}

// NewSeedApp 创建 SeedApp
func NewSeedApp(p *infra.Persistence) *SeedApp {
	return &SeedApp{db: p.DB}
}

func mustTime(s string) *time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	if err != nil {
		panic(err)
	}
	return &t
}

func ptr[T any](v T) *T { return &v }

// Run 执行数据填充（幂等：UPSERT）
func (s *SeedApp) Run(ctx context.Context) error {
	if err := s.seedCategories(ctx); err != nil {
		return fmt.Errorf("categories: %w", err)
	}
	if err := s.seedTags(ctx); err != nil {
		return fmt.Errorf("tags: %w", err)
	}
	if err := s.seedPosts(ctx); err != nil {
		return fmt.Errorf("posts: %w", err)
	}
	if err := s.seedPostTags(ctx); err != nil {
		return fmt.Errorf("post_tags: %w", err)
	}
	if err := s.seedConfigs(ctx); err != nil {
		return fmt.Errorf("configs: %w", err)
	}
	if err := s.seedFriends(ctx); err != nil {
		return fmt.Errorf("friends: %w", err)
	}
	return nil
}

func (s *SeedApp) seedConfigs(ctx context.Context) error {
	type entry struct {
		Key   string
		Value any
	}
	entries := []entry{
		{"site", map[string]any{
			"title":      "Clomery Blog",
			"subtitle":   "探索技术与生活",
			"lang":       "zh_CN",
			"themeColor": map[string]any{"hue": 250, "fixed": false},
			"banner": map[string]any{
				"enable": false, "src": "", "position": "center",
				"credit": map[string]any{"enable": false, "text": "", "url": ""},
			},
			"toc":     map[string]any{"enable": true, "depth": 2},
			"favicon": []any{},
		}},
		{"profile", map[string]any{
			"avatar": "/avatar.jpg",
			"name":   "dxkite",
			"bio":    "你现在的知识能给以前的你带来什么改变？",
			"links": []any{
				map[string]any{"name": "GitHub", "url": "https://github.com/dxkite", "icon": "fa6-brands:github"},
			},
		}},
		{"navbar", map[string]any{
			"links": []any{
				map[string]any{"name": "文章", "url": "/", "external": false},
				map[string]any{"name": "归档", "url": "/archive/", "external": false},
				map[string]any{"name": "关于", "url": "/about/", "external": false},
				map[string]any{"name": "友链", "url": "/friends/", "external": false},
				map[string]any{"name": "GitHub", "url": "https://github.com/dxkite", "external": true},
			},
		}},
		{"license", map[string]any{
			"enable": true,
			"name":   "CC BY-NC-SA 4.0",
			"url":    "https://creativecommons.org/licenses/by-nc-sa/4.0/",
		}},
		{"announcement", map[string]any{
			"enable":   true,
			"title":    "公告",
			"content":  "欢迎来到 clomery 博客！基于 Go + Astro 构建的全栈博客系统。",
			"closable": true,
			"link": map[string]any{
				"enable":   false,
				"text":     "了解更多",
				"url":      "/about/",
				"external": false,
			},
		}},
	}
	for _, e := range entries {
		b, err := json.Marshal(e.Value)
		if err != nil {
			return err
		}
		cfg := sitecfgmodel.SiteConfig{Key: e.Key, Value: string(b)}
		if err := s.db.WithContext(ctx).
			Clauses(clause.OnConflict{DoNothing: true}).
			Create(&cfg).Error; err != nil {
			return fmt.Errorf("config %s: %w", e.Key, err)
		}
	}
	// navbar 结构变化时强制更新（如新增友链导航项）
	navbarEntry := entries[2] // navbar
	nb, _ := json.Marshal(navbarEntry.Value)
	if err := s.db.WithContext(ctx).
		Exec("UPDATE site_configs SET `value`=? WHERE `key`='navbar'", string(nb)).Error; err != nil {
		return err
	}
	// announcement 配置强制更新
	announcementEntry := entries[4] // announcement
	ab, _ := json.Marshal(announcementEntry.Value)
	return s.db.WithContext(ctx).
		Exec("UPDATE site_configs SET `value`=? WHERE `key`='announcement'", string(ab)).Error
}

func (s *SeedApp) seedCategories(ctx context.Context) error {
	cats := []model.Category{
		{ID: 1, Name: "技术", Slug: "tech", Description: "Go、Rust、数据库、系统设计等技术文章", Sort: 1},
		{ID: 2, Name: "生活", Slug: "life", Description: "日常随感与生活记录", Sort: 2},
		{ID: 3, Name: "随笔", Slug: "essay", Description: "思考与感悟", Sort: 3},
		{ID: 4, Name: "工具", Slug: "tools", Description: "效率工具与开发环境配置", Sort: 4},
		{ID: 5, Name: "读书", Slug: "reading", Description: "书评与读书笔记", Sort: 5},
		{ID: 6, Name: "开源", Slug: "opensource", Description: "开源项目与社区贡献", Sort: 6},
	}
	return s.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&cats).Error
}

func (s *SeedApp) seedTags(ctx context.Context) error {
	tags := []model.Tag{
		{ID: 1, Name: "Go", Slug: "go", Description: "Go 语言相关"},
		{ID: 2, Name: "Rust", Slug: "rust", Description: "Rust 语言相关"},
		{ID: 3, Name: "Python", Slug: "python", Description: "Python 语言相关"},
		{ID: 4, Name: "JavaScript", Slug: "javascript", Description: "JavaScript 相关"},
		{ID: 5, Name: "TypeScript", Slug: "typescript", Description: "TypeScript 相关"},
		{ID: 6, Name: "Docker", Slug: "docker", Description: "容器化相关"},
		{ID: 7, Name: "Linux", Slug: "linux", Description: "Linux 系统相关"},
		{ID: 8, Name: "MySQL", Slug: "mysql", Description: "数据库相关"},
		{ID: 9, Name: "Redis", Slug: "redis", Description: "缓存相关"},
		{ID: 10, Name: "博客", Slug: "blog", Description: "博客搭建与写作"},
		{ID: 11, Name: "读书笔记", Slug: "reading-notes", Description: "书评与摘录"},
		{ID: 12, Name: "工具推荐", Slug: "tool-tips", Description: "效率工具推荐"},
		{ID: 13, Name: "架构设计", Slug: "architecture", Description: "系统与软件架构"},
		{ID: 14, Name: "性能优化", Slug: "performance", Description: "性能调优实践"},
		{ID: 15, Name: "开源项目", Slug: "oss-project", Description: "开源项目介绍"},
	}
	return s.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&tags).Error
}

func (s *SeedApp) seedPosts(ctx context.Context) error {
	posts := []model.Post{
		{
			ID: 1, Title: "用 Astro + Go 搭建这个博客的全过程", Slug: "building-this-blog",
			Content: `# 用 Astro + Go 搭建这个博客的全过程

折腾了大半个月，终于把博客迁移到了全新的技术栈：**Astro SSR + Go 后端**。这篇文章记录整个过程，包括踩过的坑和最终的架构决策。

## 为什么要重新搭建

原来的静态博客方案（Hugo）已经用了三年，虽然稳定，但有几个痛点：

- 内容管理完全依赖本地文件，不方便在多设备写作
- 无法实现动态功能，如浏览量统计、密码保护文章
- 部署流程繁琐，每次改配置都要重新 build

## 技术选型

| 层次 | 技术 |
|------|------|
| 前端框架 | Astro 6（SSR 模式）|
| 后端 | Go + Gin + GORM |
| 数据库 | MySQL 8 |
| 部署 | 单进程：Go 服务 + QuickJS SSR 引擎 |

## 核心架构

    clomery (Go 单进程)
      ├── :8080 — 前台
      │     ├── /api/*  → Go REST API
      │     └── /*      → Astro SSR（QuickJS 池）
      └── :8081 — 管理端

## 结语

现在每篇文章的 SSR 渲染约 400ms，对于个人博客完全可以接受。后续计划加入全文搜索和评论系统。`,
			Summary: "记录从 Hugo 静态博客迁移到 Astro SSR + Go 后端的全过程，包括技术选型、架构设计和踩坑经历。",
			Author:  "dxkite", Status: "published", Pinned: true, Lang: "zh_CN",
			ViewCount: 2341, CategoryID: ptr[int64](10),
			PublishedAt: mustTime("2026-06-01 10:00:00"),
		},
		{
			ID: 2, Title: "Go 并发编程：goroutine 与 channel 实战", Slug: "go-concurrency-goroutine-channel",
			Content: `# Go 并发编程：goroutine 与 channel 实战

Go 的并发模型基于 CSP（通信顺序进程），口号是：**不要通过共享内存来通信，要通过通信来共享内存**。

## goroutine 基础

goroutine 是 Go 运行时管理的轻量级线程，初始栈约 2KB。

` + "```go" + `
func main() {
    go func() {
        fmt.Println("hello from goroutine")
    }()
    time.Sleep(time.Millisecond)
}
` + "```" + `

## channel 通信

` + "```go" + `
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
` + "```" + `

## select 多路复用

select 语句让一个 goroutine 可以等待多个通信操作，常用于实现超时和取消。

## 常见并发模式

1. **Worker Pool**：控制并发数量，避免资源耗尽
2. **Pipeline**：多阶段数据处理，每阶段一个 goroutine
3. **Fan-out / Fan-in**：并行处理后汇总结果`,
			Summary: "深入讲解 Go 并发编程核心概念：goroutine、channel、select，以及 Worker Pool、Pipeline 等常用并发模式。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1876, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-05-20 14:00:00"),
		},
		{
			ID: 3, Title: "Rust 所有权系统：从困惑到顿悟", Slug: "rust-ownership-deep-dive",
			Content: `# Rust 所有权系统：从困惑到顿悟

每个学 Rust 的人都会经历同一段旅程：被借用检查器折磨 → 开始理解为什么 → 真香。

## 三条规则

1. 每个值有且只有一个所有者
2. 当所有者离开作用域，值被丢弃
3. 同一时刻，要么有一个可变引用，要么有任意多个不可变引用

## 借用（Borrowing）

借用让你可以在不转移所有权的情况下使用值。不可变借用（&T）可以同时存在多个；可变借用（&mut T）在同一作用域内只能存在一个。

## 生命周期

生命周期标注告诉编译器：返回引用的有效期至少和输入引用中最短的那个一样长。这是 Rust 在编译期防止悬垂引用的核心机制。

## 实用建议

- 先写能跑的代码，再优化所有权
- clone() 不是坏事，先 clone 后优化
- 多读编译器错误信息，它们比你想的更有帮助`,
			Summary: "Rust 所有权、借用、生命周期三大核心概念的直观解释，从困惑到顿悟的学习路径。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1243, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-05-10 09:00:00"),
		},
		{
			ID: 4, Title: "Docker 容器化部署最佳实践", Slug: "docker-deployment-best-practices",
			Content: `# Docker 容器化部署最佳实践

容器化已经成为现代应用部署的标准方式。这篇文章整理了我在生产环境中积累的 Docker 最佳实践。

## 精简镜像：多阶段构建

多阶段构建让最终镜像只包含运行时所需的文件，Go 程序可以做到 10MB 以内的镜像。

## 健康检查

为每个服务配置健康检查，让容器编排系统能够自动重启不健康的容器，并在升级时等待新容器就绪后再停止旧容器。

## 资源限制

生产环境必须为容器设置 CPU 和内存限制，防止单个容器耗尽宿主机资源影响其他服务。

## 日志管理

使用结构化日志（JSON 格式）配合集中日志收集系统，设置日志文件大小上限和轮转策略。`,
			Summary: "整理生产环境中 Docker 容器化部署的最佳实践，包括多阶段构建、健康检查、资源限制和日志管理。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 987, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-04-28 11:00:00"),
		},
		{
			ID: 5, Title: "MySQL 索引优化：从原理到实战", Slug: "mysql-index-optimization",
			Content: `# MySQL 索引优化：从原理到实战

索引是数据库性能优化的基础，理解 B+ 树原理才能用好索引。

## B+ 树结构

MySQL InnoDB 使用 B+ 树作为索引结构：所有数据存储在叶子节点，叶子节点通过链表相连支持范围查询，树高通常为 3-4 层可存储千万级数据。

## 索引失效的常见场景

1. **函数操作**：对索引列使用函数（如 YEAR(created_at)）会导致全表扫描
2. **隐式类型转换**：字符串列用数字查询时索引失效
3. **最左前缀原则**：联合索引必须从最左列开始使用

## EXPLAIN 分析

通过 EXPLAIN 分析查询执行计划，重点关注 type 字段（ref > range > index > ALL）和 Extra 中的 Using filesort。

## 覆盖索引

当查询只需要索引中包含的列时，MySQL 可以直接从索引中读取数据而无需回表，大幅提升查询性能。`,
			Summary: "从 B+ 树原理出发，讲解 MySQL 索引失效场景、EXPLAIN 分析方法和覆盖索引优化技巧。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1654, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-04-15 10:00:00"),
		},
		{
			ID: 6, Title: "Redis 缓存设计模式与实践", Slug: "redis-cache-design-patterns",
			Content: `# Redis 缓存设计模式与实践

Redis 不只是缓存，但作为缓存使用时有些模式需要特别注意。

## Cache-Aside（旁路缓存）

最常用的模式：先查缓存，miss 时查数据库，然后写入缓存。读多写少的场景首选。

## 缓存穿透防护

对查询结果为空的 key 也缓存一个空值（TTL 设短一些），防止大量不存在的 key 请求绕过缓存直接打到数据库。

## 缓存雪崩防护

为缓存 key 的过期时间加上随机抖动（如基础 TTL + 0~5 分钟随机值），避免大量 key 同时过期导致数据库瞬间压力激增。

## 热点 Key 处理

热点 Key 可以通过本地缓存（进程内 sync.Map）做二级缓存，减轻 Redis 压力，同时注意本地缓存的一致性处理。`,
			Summary: "Redis 缓存常用设计模式：Cache-Aside、缓存穿透防护、缓存雪崩防护和热点 Key 处理方案。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1123, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-04-05 15:00:00"),
		},
		{
			ID: 7, Title: "TypeScript 高级类型体操实战", Slug: "typescript-advanced-types",
			Content: `# TypeScript 高级类型体操实战

TypeScript 的类型系统图灵完备，可以实现很多令人惊叹的类型推导。

## 条件类型

条件类型让类型可以根据条件分支，配合 infer 关键字可以从复杂类型中提取子类型，例如提取函数返回类型、Promise 内层类型、数组元素类型等。

## 映射类型

映射类型让你可以基于已有类型的键批量创建新类型，实现 Readonly、Optional、Required 等变换，以及深度版本。

## 模板字面量类型

TypeScript 4.1 引入的模板字面量类型让你可以在类型层面操作字符串，生成事件名、getter/setter 方法名等。

## 实用工具类型组合

通过组合 Pick、Omit、Required、Partial 等内置工具类型，可以构建出精确描述业务需求的复杂类型，减少 any 的使用。`,
			Summary: "深入 TypeScript 高级类型系统：条件类型、映射类型、infer 关键字和模板字面量类型的实战用法。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 892, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-03-25 10:00:00"),
		},
		{
			ID: 8, Title: "Go 微服务架构实践：从单体到分布式", Slug: "go-microservice-architecture",
			Content: `# Go 微服务架构实践：从单体到分布式

微服务不是银弹，但对于团队规模和业务复杂度到一定程度的系统，拆分是必要的。

## 什么时候应该拆分

- 团队规模超过 10 人，不同团队负责不同业务域
- 不同模块有显著不同的扩展需求
- 部署周期过长，小改动影响整个系统

## 服务通信

内部服务间推荐使用 gRPC：强类型契约、高性能、支持流式传输。对外 API 仍使用 HTTP/JSON。

## 服务发现

使用 Consul 或 etcd 做服务注册与发现，让服务能够动态地找到对方，而不是硬编码 IP 和端口。

## 分布式追踪

引入 OpenTelemetry 做链路追踪，将一个请求在多个服务间的完整调用链路串联起来，方便排查跨服务问题。`,
			Summary: "从单体应用逐步演进到微服务架构的实践经验，包括拆分时机、gRPC 通信、服务发现和分布式追踪。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 743, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-03-15 14:00:00"),
		},
		{
			ID: 9, Title: "Linux 系统性能调优实战", Slug: "linux-performance-tuning",
			Content: `# Linux 系统性能调优实战

服务器性能问题排查是一门艺术，需要系统性地分析。

## 性能分析工具箱

- **CPU**：top、mpstat、perf
- **内存**：free、vmstat、/proc/meminfo
- **I/O**：iostat、iotop、blktrace
- **网络**：ss、netstat、iftop、tcpdump

## TCP 参数调优

调整 tcp_max_syn_backlog、somaxconn 提升连接队列容量；调整 tcp_fin_timeout、tcp_keepalive_time 优化连接回收；扩大 ip_local_port_range 增加可用端口数量。

## 文件描述符限制

服务器程序需要修改 /etc/security/limits.conf 将 nofile 限制提升到 65535 以上，否则高并发下会出现"Too many open files"错误。

## CPU 亲和性

通过 taskset 将进程绑定到特定 CPU 核心，减少 CPU 缓存失效，提高缓存命中率，适用于对延迟敏感的服务。`,
			Summary: "Linux 服务器性能调优实战：CPU、内存、I/O、网络的分析工具和关键参数配置。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 634, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-03-05 10:00:00"),
		},
		{
			ID: 10, Title: "Python asyncio 异步编程完全指南", Slug: "python-asyncio-complete-guide",
			Content: `# Python asyncio 异步编程完全指南

asyncio 是 Python 3.4 引入的异步 I/O 框架，在 I/O 密集型场景下能显著提升性能。

## 基础概念

async/await 让异步代码看起来像同步代码。await 表达式会在等待 I/O 时让出控制权给事件循环，允许其他协程继续运行。

## 并发执行

asyncio.gather() 可以并发运行多个协程，等待所有结果。相比串行执行，并发执行的总时间约等于最慢的那个任务，而不是所有任务时间之和。

## 常见陷阱

在 async 函数中调用阻塞操作（如 time.sleep、同步文件 I/O）会阻塞整个事件循环。应使用 asyncio.sleep 替代 time.sleep，使用 loop.run_in_executor 在线程池中运行阻塞操作。

## 实际应用场景

asyncio 适合 I/O 密集型任务：HTTP 请求、数据库查询、文件读写。CPU 密集型任务应使用多进程（multiprocessing）而不是协程。`,
			Summary: "Python asyncio 异步编程从基础到实战：协程、并发执行、异步上下文管理器，以及常见陷阱的规避方法。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 521, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2026-02-25 11:00:00"),
		},
		{
			ID: 11, Title: "2025 年度总结：技术与生活", Slug: "annual-summary-2025",
			Content: `# 2025 年度总结：技术与生活

又一年过去了。按惯例写个年度总结，记录今年的收获与遗憾。

## 技术成长

今年最大的技术收获是系统学习了 Rust。从一开始被借用检查器折磨，到现在能比较流畅地写实际项目，花了大概三个月时间。

另一个收获是对分布式系统有了更深的理解，读完了《Designing Data-Intensive Applications》，强烈推荐给每个后端工程师。

## 读了哪些书

**技术书：**
- 《Designing Data-Intensive Applications》★★★★★
- 《Rust 程序设计语言》★★★★★

**非技术书：**
- 《置身事内》——理解中国经济的必读书
- 《穷查理宝典》——思维模型的宝库

## 2026 计划

1. 把博客迁移完成（已在做了）
2. 每月至少 2 篇有深度的技术文章
3. 为 1-2 个开源项目做出实质性贡献`,
			Summary: "2025 年度总结，记录技术成长、读书清单、遗憾和 2026 年的计划。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1892, CategoryID: ptr[int64](2),
			PublishedAt: mustTime("2026-01-05 20:00:00"),
		},
		{
			ID: 12, Title: "极简主义工作流：少即是多", Slug: "minimalist-workflow",
			Content: `# 极简主义工作流：少即是多

工具越用越多，效率反而越来越低。今年做了一次大清理，把工具数量砍到原来的 1/3，工作效率反而提升了。

## 我的最小工具集

写作用 Obsidian（本地 Markdown），代码用 Neovim + tmux，任务管理用纸笔和每日清单，浏览器用 Firefox + uBlock Origin。

## 为什么少即是多

每个工具都有学习成本和维护成本。工具越多，需要记住的上下文越多，切换工具本身就是一种认知负担。

## 专注的秘诀

真正的极简不是减少工具，而是减少**需要做决定的次数**。固定的工作时间、固定的休息时间、不在工作时间浏览社交媒体。`,
			Summary: "从 20+ 工具减到 7 个的极简工作流实践，以及为什么少即是多的思考。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 678, CategoryID: ptr[int64](2),
			PublishedAt: mustTime("2025-12-20 09:00:00"),
		},
		{
			ID: 13, Title: "如何开始为开源项目做贡献", Slug: "how-to-contribute-to-open-source",
			Content: `# 如何开始为开源项目做贡献

很多人想参与开源但不知道从哪里开始。这篇文章整理了实用的入门路径。

## 从使用者到贡献者

最好的切入点是你日常使用的工具。当你遇到 bug 或缺少某个功能时，这就是一个贡献机会。

## 第一个 PR 应该做什么

**适合新手的任务：**
- 修复文档错误或补充说明
- 添加缺失的测试用例
- 修复标记为 good first issue 的 bug

**避免作为第一个 PR：**
- 大规模重构或未讨论的新功能

## 贡献流程

Fork 仓库 → 创建功能分支 → 修改并提交（使用约定式提交格式）→ 推送并创建 PR → 响应 code review。

## 长期参与

一次性贡献者很多，但长期贡献者才真正推动项目发展。选择一个你真正使用且有兴趣的项目，持续关注它的 issue 和讨论。`,
			Summary: "从使用者成为开源贡献者的实用指南：选择项目、第一个 PR 做什么、贡献流程和长期参与策略。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 543, CategoryID: ptr[int64](6),
			PublishedAt: mustTime("2025-12-10 14:00:00"),
		},
		{
			ID: 14, Title: "Neovim 配置全攻略：打造 IDE 级体验", Slug: "neovim-config-complete-guide",
			Content: `# Neovim 配置全攻略：打造 IDE 级体验

抛弃 VSCode 切换到 Neovim 三个月后，我的编码速度快了，手腕也不酸了。

## 为什么选择 Neovim

启动速度：VSCode 3-5s vs Neovim <100ms；资源占用：VSCode 500MB+ vs Neovim 30MB；Vim 键位减少手离开键盘的次数。

## 最小可用配置

从行号、相对行号、Tab 设置、Leader 键开始，再加几条关键 keymap 就能得到一个可用的环境。

## 必备插件

nvim-treesitter 提供语法高亮、nvim-lspconfig 连接语言服务器、nvim-cmp 提供智能补全、telescope.nvim 提供模糊搜索、gitsigns.nvim 提供 Git 集成。

## 核心理念

每一行配置你都应该知道它做什么。不要复制别人的整套配置，从最小配置开始逐步添加你真正需要的东西。`,
			Summary: "从零开始配置 Neovim：最小可用配置、必备插件选择和 Go/TypeScript LSP 配置，打造 IDE 级开发体验。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1245, CategoryID: ptr[int64](4),
			PublishedAt: mustTime("2025-11-25 10:00:00"),
		},
		{
			ID: 15, Title: "Git 进阶技巧：超越 add commit push", Slug: "git-advanced-tips",
			Content: `# Git 进阶技巧：超越 add commit push

大多数人只用 Git 的 5% 功能。掌握这些进阶技巧，让版本控制真正为你服务。

## 交互式暂存

git add -p 让你只暂存文件的部分改动，精确控制每次提交的内容，保持提交历史的原子性。

## 修改提交历史

git commit --amend 修改最近一次提交；git rebase -i 交互式变基可以合并、重排、修改历史提交，让提交历史更清晰。

## git bisect 二分查找 Bug

git bisect 使用二分法自动找出引入 bug 的提交。标记一个好的提交和一个坏的提交，Git 会自动切换到中间版本让你验证，效率极高。

## 实用别名

给常用的长命令创建别名，如 lg 代替带图形的 log 命令，st 代替 status -sb 等。`,
			Summary: "超越 add/commit/push 的 Git 进阶技巧：交互式暂存、修改历史、bisect 调试和实用别名配置。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 876, CategoryID: ptr[int64](4),
			PublishedAt: mustTime("2025-11-15 14:00:00"),
		},
		{
			ID: 16, Title: "《设计数据密集型应用》读后感", Slug: "ddia-book-review",
			Content: `# 《设计数据密集型应用》读后感

这是我读过的最好的技术书之一，没有之一。每个后端工程师都应该读这本书。

## 这本书讲什么

DDIA（Designing Data-Intensive Applications）系统讲述了构建可靠、可扩展、可维护的数据系统所需的知识：数据库内部原理、分布式系统基础、批处理与流处理。

## 最有收获的章节

**第5章：复制** — 理解了为什么最终一致性不是"弱一致性"，而是明确的工程权衡。

**第7章：事务** — 终于搞清楚了各种隔离级别的实际含义，以及 MySQL 默认的 RR 级别为什么不能防止幻读。

**第11章：流处理** — 理解了为什么 Kafka 不只是消息队列，以及事件溯源架构的优势。

## 一句话总结

> 没有银弹。每个数据库、消息队列的设计决策都是权衡。理解这些权衡，才能在正确的场景选择正确的工具。

**评分：** ★★★★★`,
			Summary: "《Designing Data-Intensive Applications》读后感，重点讲复制、事务和流处理三章的核心收获。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 934, CategoryID: ptr[int64](5),
			PublishedAt: mustTime("2025-11-05 20:00:00"),
		},
		{
			ID: 17, Title: "《代码整洁之道》：这些建议我不全同意", Slug: "clean-code-review",
			Content: `# 《代码整洁之道》：这些建议我不全同意

Clean Code 是经典，但并非所有建议都经得起时间考验。

## 认同的部分

函数应该短小、只做一件事；有意义的命名；注释应该解释为什么而不是什么——这些至今仍然正确。

## 不认同的部分

**单一出口原则**：书中建议函数只有一个 return。但提前 return（Guard Clause）通常让代码更清晰——先处理异常情况，主逻辑在最后一层缩进内清晰呈现。

**100% 测试覆盖率**：追求 100% 覆盖率往往导致大量无意义的测试，反而增加维护负担。测试应该测试行为，而不是实现细节。

## 结论

Clean Code 是 2008 年写的书。把它当作思考框架，而不是规则手册。辩证阅读，取其精华。

**评分：** ★★★★☆`,
			Summary: "《代码整洁之道》读后感，分享认同的理念和持保留意见的建议，以及如何辩证地阅读经典技术书。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 756, CategoryID: ptr[int64](5),
			PublishedAt: mustTime("2025-10-25 15:00:00"),
		},
		{
			ID: 18, Title: "从 CRUD 到事件驱动：一次架构演进实录", Slug: "crud-to-event-driven-architecture",
			Content: `# 从 CRUD 到事件驱动：一次架构演进实录

这是一次真实的架构演进经历，记录了每次决策背后的驱动因素。

## 起点：简单的 CRUD

初期单体架构完全足够，15 个 API，5 张表，每天几百请求。

## 第一次演进：加缓存

QPS 到 5000 后，数据库成为瓶颈。加入 Redis 缓存热点数据，选择 Cache-Aside 模式，接受短暂的不一致性换取简单性。

## 第二次演进：消息队列解耦

订单创建需要发邮件、更新库存、通知物流。同步调用导致 P99 延迟飙升。引入消息队列后，邮件发送失败不再影响订单创建，API 延迟从 800ms 降到 50ms。

## 第三次演进：事件溯源

状态由事件回放得出而非直接存储，让审计日志成为架构的一等公民，而不是事后追加的功能。

## 教训

架构演进要由真实问题驱动，而不是提前设计一个"完美"架构。每次演进都有成本，要确保收益大于成本。`,
			Summary: "真实的架构演进记录：从简单 CRUD 到缓存、消息队列再到事件溯源，每次演进背后的驱动因素和权衡。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1034, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-10-15 10:00:00"),
		},
		{
			ID: 19, Title: "性能压测方法论：如何测出真实的系统极限", Slug: "performance-testing-methodology",
			Content: `# 性能压测方法论：如何测出真实的系统极限

压测不只是"跑一下 wrk 看 QPS"，有方法论才能得到有价值的结论。

## 压测目标

在压测前明确：系统的 SLA 是什么（P99 延迟、错误率上限）；期望支撑的并发量；压测模拟的用户行为是否真实。

## 工具选择

- **wrk**：简单快速的 HTTP 压测工具
- **k6**：脚本化压测，支持渐进式加压，更接近真实场景
- **vegeta**：固定 RPS 的压测，结果更精确

## 关注的指标

- **吞吐量（RPS）**：系统每秒处理的请求数
- **延迟分布**：P50、P95、P99（不要只看平均值，平均值会掩盖尾部延迟）
- **错误率**：超过 0.1% 就需要关注
- **资源使用率**：CPU、内存、连接数

## 常见误区

用平均响应时间衡量性能；压测环境和生产差异太大；忽略 GC 压力对延迟分布的影响。`,
			Summary: "性能压测方法论：明确目标、选择工具、关键指标分析，以及常见误区规避。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 689, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-10-05 14:00:00"),
		},
		{
			ID: 20, Title: "JavaScript 事件循环深度解析", Slug: "javascript-event-loop-deep-dive",
			Content: `# JavaScript 事件循环深度解析

面试被问到事件循环，背完答案还是说不清楚？因为你没有从底层理解它。

## 为什么需要事件循环

JavaScript 是单线程的，但需要同时处理网络请求、定时器、用户交互。事件循环是解决这个矛盾的机制：I/O 操作在等待时释放线程，完成后将回调放入任务队列，由事件循环在主线程空闲时取出执行。

## 宏任务 vs 微任务

Promise 的 .then 回调是微任务，setTimeout 是宏任务。每次宏任务执行完后，会清空所有微任务队列，然后再执行下一个宏任务。这就是为什么 Promise 回调总是先于 setTimeout 执行（即使 setTimeout 延迟为 0）。

## async/await 的本质

async/await 是 Promise 的语法糖。await 表达式之后的代码相当于 .then 回调，被放入微任务队列。

## Node.js 的差异

Node.js 的事件循环有多个阶段，process.nextTick 比 Promise 微任务更早执行，setImmediate 在 I/O 阶段之后执行。`,
			Summary: "从底层理解 JavaScript 事件循环：执行栈、宏任务微任务的执行顺序，以及 async/await 背后的机制。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1123, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-09-25 10:00:00"),
		},
		{
			ID: 21, Title: "我的软件开发哲学：10 年后的反思", Slug: "software-development-philosophy",
			Content: `# 我的软件开发哲学：10 年后的反思

写代码 10 年，改变了很多想法。这篇文章是一次回顾。

## 关于设计

**早期想法：** 应该提前设计好完整的架构再开始编码。
**现在的想法：** 你不可能在写第一行代码之前就设计出完美的架构。好的设计来自迭代，不来自预见。

## 关于复杂性

**早期想法：** 复杂的代码说明开发者很厉害。
**现在的想法：** 能把复杂问题写成简单代码，才是真正的水平。

## 关于测试

不追求 100% 覆盖率。测试应该测试行为，而不是实现细节。不可测试的代码往往设计也不好——写测试的过程本身就是在审视设计。

## 关于技术选型

无聊的技术往往是更好的选择。5 年前就稳定的技术，文档、社区、坑都更完善。

## 不变的信条

代码是给人读的，顺便让机器执行。简单胜于聪明。先让它工作，再让它正确，最后让它快。`,
			Summary: "写代码 10 年后的软件开发哲学反思：关于设计、复杂性、测试和技术选型的变化与坚守。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 1456, CategoryID: ptr[int64](3),
			PublishedAt: mustTime("2025-09-15 20:00:00"),
		},
		{
			ID: 22, Title: "Go 泛型编程实践：什么时候该用泛型", Slug: "go-generics-when-to-use",
			Content: `# Go 泛型编程实践：什么时候该用泛型

Go 1.18 引入泛型，但并不是所有地方都适合用。本文讨论泛型的正确使用场景。

## 泛型适合的场景

**通用数据结构**：Stack、Queue、链表——这些结构的逻辑与元素类型无关，泛型可以避免为每种类型重复实现。

**通用算法**：Map、Filter、Reduce——函数式风格的集合操作，用泛型实现后可以作用于任意类型的切片。

**类型约束**：当你需要对多种数值类型实现同一个算法（如 Sum），用类型约束比 interface{} + 类型断言更安全。

## 泛型不适合的场景

不要为了泛型而泛型。如果用 fmt.Println 就能解决，不需要写泛型的 PrintAny 函数。

## 经验之谈

先写具体类型，当你发现三次以上重复模式，再考虑泛型。泛型适合库代码，业务代码里要谨慎。`,
			Summary: "Go 泛型的正确使用场景：通用数据结构、通用算法，以及什么时候不应该用泛型的判断原则。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 678, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-09-05 10:00:00"),
		},
		{
			ID: 23, Title: "Rust 异步运行时：tokio 内部原理剖析", Slug: "rust-async-tokio-internals",
			Content: `# Rust 异步运行时：tokio 内部原理剖析

async/await 是语法糖，真正的工作是由运行时完成的。理解 tokio 的内部机制，能帮你写出更高效的异步代码。

## Future 的本质

Rust 的 Future 是一个状态机。async fn 被编译器转换为实现了 Future trait 的枚举，每次 poll 推进状态机。当 I/O 未就绪时返回 Pending，并注册 Waker；就绪时由运行时调用 wake() 通知调度器重新 poll。

## tokio 的调度器

tokio 使用工作窃取（Work Stealing）调度算法：每个工作线程有自己的本地队列，空闲线程从其他线程窃取任务。这减少了跨线程竞争，提高了 CPU 利用率。

## 阻塞操作的处理

在 tokio 中运行 CPU 密集或阻塞操作，必须使用 tokio::task::spawn_blocking 将其放到专用线程池中，避免阻塞 async 运行时的工作线程。

## 实用建议

tokio::spawn 用于独立的并发任务；join! 用于并发等待多个 Future；select! 用于竞争多个 Future（取最先完成的）。`,
			Summary: "深入 tokio 异步运行时内部原理：Future 状态机、工作窃取调度器和阻塞操作的正确处理方式。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 534, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-08-25 10:00:00"),
		},
		{
			ID: 24, Title: "独立开发一年：没有想象中那么难，也没有想象中那么容易", Slug: "indie-dev-one-year",
			Content: `# 独立开发一年：没有想象中那么难，也没有想象中那么容易

从大公司辞职做独立开发满一年了，写这篇文章记录真实感受。

## 为什么选择独立开发

不是因为钱——初期收入肯定比原来少。主要是想做自己真正想做的产品，厌倦了会议和汇报，想验证自己在没有团队的情况下能做什么。

## 第一个产品：失败案例

做了三个月的 SaaS 工具，功能完备，设计精美，0 付费用户。原因很简单：我在解决一个没人愿意付钱解决的问题。

教训：先验证需求，再写代码。最好的验证方式是在写代码之前就找到愿意预付费的用户。

## 独立开发的真实状态

**好的方面：** 时间完全自主、每个决策都是自己的、做出来的东西真的被人用很有成就感。

**难的方面：** 孤独没有人随时讨论问题、营销和获客比写代码难多了、收入不稳定带来的心理压力。

## 给想独立开发的人

先存够 12 个月的生活费；做 10 个小产品比做 1 个大产品更容易找到感觉。`,
			Summary: "独立开发一年的真实记录：失败的第一个产品、改变策略后的转机，以及独立开发的真实状态和建议。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 2134, CategoryID: ptr[int64](2),
			PublishedAt: mustTime("2025-08-15 20:00:00"),
		},
		{
			ID: 25, Title: "《人月神话》：50 年前的洞见为何至今有效", Slug: "mythical-man-month-review",
			Content: `# 《人月神话》：50 年前的洞见为何至今有效

1975 年出版的书，2025 年读来依然句句戳心。

## 核心论点：人月不可互换

往一个延期的项目增加人手，只会让项目更晚完成。原因：新成员需要培训时间，沟通开销随人数平方增长，任务有不可并行的部分。

## 概念完整性

宁愿有一个功能较少但内部一致的系统，也不要有很多功能但内部矛盾的系统。这解释了为什么委员会设计的语言往往比一个人设计的差。

## 第二系统效应

第一个系统谦逊，因为你还不确定自己在做什么。第二个系统危险，因为你过于自信，会把第一个系统没实现的所有想法都塞进来。

## 没有银弹

这是 1987 年说的话，至今仍然正确。AI 辅助编程让写代码更快，但理解需求、设计系统、调试问题依然是人的工作。

**评分：** ★★★★★`,
			Summary: "《人月神话》读后感：人月不可互换、概念完整性、第二系统效应和没有银弹——50 年前的洞见为何至今有效。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 843, CategoryID: ptr[int64](5),
			PublishedAt: mustTime("2025-08-05 20:00:00"),
		},
		{
			ID: 26, Title: "私人备忘：服务器配置记录", Slug: "private-server-config",
			Content: `# 私人备忘：服务器配置记录

这是一篇密码保护文章，用于测试密码保护功能。内容已加密，需要密码才能查看。`,
			Summary: "密码保护测试文章。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			Password:     "test123",
			PasswordHint: "提示：三位数字加字母",
			ViewCount:    0, CategoryID: nil,
			PublishedAt: mustTime("2025-07-20 10:00:00"),
		},
		{
			ID: 27, Title: "Go context 包：正确使用与常见误区", Slug: "go-context-best-practices",
			Content: `# Go context 包：正确使用与常见误区

context 是 Go 标准库中最常用也最容易误用的包之一。

## context 的三个用途

1. **取消信号传递**：父 goroutine 通知子 goroutine 停止
2. **超时控制**：请求必须在指定时间内完成
3. **请求作用域的值传递**：如 traceID、userID

## 正确用法

创建带超时的 context，并使用 defer cancel() 确保资源释放。使用自定义类型作为 context key，避免与其他包的 key 冲突。

## 常见误区

**不要把 context 存储在结构体中**：context 应该在函数调用链中显式传递，作为第一个参数。

**始终调用 cancel 函数**：即使提前完成也要调用，否则会导致 context 资源泄漏。

**定期检查 ctx.Done()**：长时间运行的操作应该在循环中检查 context 是否已取消，以便及时退出。`,
			Summary: "Go context 包的三个核心用途、正确用法示例，以及最常见的误用场景：存储在结构体、忽略 cancel 函数。",
			Author:  "dxkite", Status: "published", Lang: "zh_CN",
			ViewCount: 923, CategoryID: ptr[int64](1),
			PublishedAt: mustTime("2025-07-15 10:00:00"),
		},
	}

	return s.db.WithContext(ctx).
		Clauses(clause.OnConflict{UpdateAll: true}).
		Create(&posts).Error
}

func (s *SeedApp) seedPostTags(ctx context.Context) error {
	postTags := []model.PostTag{
		// 1. 搭建博客：博客, 工具推荐
		{PostID: 1, TagID: 10}, {PostID: 1, TagID: 12},
		// 2. Go 并发：Go, 架构设计
		{PostID: 2, TagID: 1}, {PostID: 2, TagID: 13},
		// 3. Rust 所有权：Rust
		{PostID: 3, TagID: 2},
		// 4. Docker：Docker
		{PostID: 4, TagID: 6},
		// 5. MySQL 索引：MySQL, 性能优化
		{PostID: 5, TagID: 8}, {PostID: 5, TagID: 14},
		// 6. Redis：Redis, 性能优化
		{PostID: 6, TagID: 9}, {PostID: 6, TagID: 14},
		// 7. TypeScript：TypeScript, JavaScript
		{PostID: 7, TagID: 5}, {PostID: 7, TagID: 4},
		// 8. Go 微服务：Go, 架构设计
		{PostID: 8, TagID: 1}, {PostID: 8, TagID: 13},
		// 9. Linux 调优：Linux, 性能优化
		{PostID: 9, TagID: 7}, {PostID: 9, TagID: 14},
		// 10. Python asyncio：Python
		{PostID: 10, TagID: 3},
		// 11. 年度总结：读书笔记
		{PostID: 11, TagID: 11},
		// 12. 极简工作流：工具推荐
		{PostID: 12, TagID: 12},
		// 13. 开源贡献：开源项目
		{PostID: 13, TagID: 15},
		// 14. Neovim：Linux, 工具推荐
		{PostID: 14, TagID: 7}, {PostID: 14, TagID: 12},
		// 15. Git：工具推荐
		{PostID: 15, TagID: 12},
		// 16. DDIA：读书笔记, 架构设计
		{PostID: 16, TagID: 11}, {PostID: 16, TagID: 13},
		// 17. 代码整洁之道：读书笔记
		{PostID: 17, TagID: 11},
		// 18. 架构演进：架构设计, 性能优化
		{PostID: 18, TagID: 13}, {PostID: 18, TagID: 14},
		// 19. 性能压测：性能优化
		{PostID: 19, TagID: 14},
		// 20. JS 事件循环：JavaScript
		{PostID: 20, TagID: 4},
		// 21. 软件开发哲学：（无标签）
		// 22. Go 泛型：Go
		{PostID: 22, TagID: 1},
		// 23. Rust 异步：Rust
		{PostID: 23, TagID: 2},
		// 24. 独立开发：博客
		{PostID: 24, TagID: 10},
		// 25. 人月神话：读书笔记
		{PostID: 25, TagID: 11},
		// 26. 密码文章：（无标签）
		// 27. Go context：Go
		{PostID: 27, TagID: 1},
	}

	// post_tags 有联合唯一索引，用 INSERT IGNORE 跳过已存在的关联
	return s.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&postTags).Error
}

func (s *SeedApp) seedFriends(ctx context.Context) error {
	links := []friendmodel.FriendLink{
		{ID: 1, Title: "dxkite's Blog",
			ImgURL:  "https://avatars.githubusercontent.com/u/15960765?v=4",
			Desc:    "Go + Astro 全栈博客作者，clomery 项目创始人",
			SiteURL: "https://github.com/dxkite",
			Tags:    `["Go","Astro","开源"]`, Weight: 100, Enabled: true},
		{ID: 2, Title: "Fuwari Theme",
			ImgURL:  "https://avatars.githubusercontent.com/u/154977956?v=4",
			Desc:    "一个基于 Astro 构建的静态博客主题",
			SiteURL: "https://github.com/saicaca/fuwari",
			Tags:    `["Astro","博客","主题"]`, Weight: 90, Enabled: true},
		{ID: 3, Title: "Go 语言中文网",
			ImgURL:  "https://studygolang.com/favicon.ico",
			Desc:    "Go 语言中文社区，Gopher 聚集地",
			SiteURL: "https://studygolang.com",
			Tags:    `["Go","社区"]`, Weight: 80, Enabled: true},
		{ID: 4, Title: "阮一峰的网络日志",
			ImgURL:  "https://www.ruanyifeng.com/favicon.ico",
			Desc:    "技术与科普文章，每周五更新",
			SiteURL: "https://www.ruanyifeng.com/blog/",
			Tags:    `["技术","科普"]`, Weight: 70, Enabled: true},
		{ID: 5, Title: "隐藏友链（测试）",
			ImgURL:  "",
			Desc:    "此友链 enabled=false，用于测试前端过滤逻辑",
			SiteURL: "https://example.com",
			Tags:    `[]`, Weight: 10, Enabled: false},
	}
	// Select("*") 强制包含零值字段（如 enabled=false），避免 GORM 跳过零值导致 DB default:true 生效
	if err := s.db.WithContext(ctx).
		Select("*").
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&links).Error; err != nil {
		return err
	}
	// DoNothing 不更新已存在行，显式修正已入库的 enabled 值
	return s.db.WithContext(ctx).
		Exec("UPDATE friend_links SET enabled=0 WHERE id=5").Error
}

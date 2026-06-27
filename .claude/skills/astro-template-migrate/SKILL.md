---
name: astro-template-migrate
version: 1.0.0
description: "将第三方 Astro 主题/模板迁移为 clomery 前端：① 接入 clomery Go API（文章、标签、分类、搜索、站点配置）；② 切换 SSR 模式并打包为 .pack 文件部署到 clomery。触发场景：引入新的 Astro 主题、替换现有前端模板、对已有模板进行 API 适配改造时。"
---

# astro-template-migrate 工作规范

## 概述

clomery 通过 astro-runtime（QuickJS SSR 引擎）加载 `.pack` 文件渲染前端页面。迁移流程分三个阶段：

1. **模板适配** — SSR 模式 + API 替换静态数据源
2. **打包部署** — astro build → astro-runtime pack → clomery 热加载
3. **seed 配置** — 向 `site_configs` 写入站点初始配置

Windows 下所有 PowerShell 命令参见同目录 [windows-cmd.md](./windows-cmd.md)。

---

## 阶段一：模板适配

### 1-1 前置条件

Astro 模板目录（以下简称 `<template>/`）需满足：

**`.npmrc`** 必须包含 `node-linker=hoisted`，否则 esbuild 无法解析 pnpm 虚拟存储：

```bash
echo "node-linker=hoisted" >> <template>/.npmrc
cd <template> && pnpm install && cd ..
```

**安装 Netlify 适配器**（与 Astro 版本对应）：

| Astro 版本 | 适配器版本 |
|-----------|----------|
| 5.x | `@astrojs/netlify@6` |
| 4.x | `@astrojs/netlify@5` |
| 7.x | `@astrojs/netlify@8` |

```bash
cd <template> && pnpm add @astrojs/netlify@6
```

### 1-2 astro.config.mjs — 切换 SSR 模式

```js
import netlify from "@astrojs/netlify";

export default defineConfig({
  adapter: netlify(),
  output: "server",   // 关键：切换为 SSR
  // ... 其余配置保持不变
});
```

### 1-3 创建 api-utils.ts

新建 `src/utils/api-utils.ts`，所有数据通过 clomery API 获取。
`API_BASE_URL` 由 clomery 的 `frontend.go` 通过 `astroruntime.WithEnv()` 注入，
在 QuickJS 中通过 `process.env.API_BASE_URL` 读取。

```typescript
function apiBase(): string {
  try {
    return (process as any).env?.API_BASE_URL ?? '';
  } catch { return ''; }
}

// 文章列表（分页）— 注意参数名是 page_size 不是 size
export async function fetchPostList(page = 1, size = 8) {
  const res = await fetch(`${apiBase()}/api/v1/posts?page=${page}&page_size=${size}`);
  const json = await res.json();
  return { total: json.data.total, items: json.data.items.map(normalizePost) };
}

// 文章详情（通过 id，不是 slug）
export async function fetchPostById(id: string) { ... }

// 相邻文章
export async function fetchPostNeighbors(id: string) { ... }

// 标签列表
export async function fetchTagList() { ... }

// 分类列表
export async function fetchCategoryList() { ... }

// 搜索（服务端 LIKE 匹配）
export async function fetchSearch(keyword: string, size = 8) {
  const res = await fetch(`${apiBase()}/api/v1/posts?search=${encodeURIComponent(keyword)}&page_size=${size}`);
  const json = await res.json();
  return json.data?.items ?? [];
}

// 站点配置（带 fallback）
export async function fetchConfigKey<T extends object>(key: string, fallback: T): Promise<T> {
  try {
    const res = await fetch(`${apiBase()}/api/v1/config/${key}`);
    if (!res.ok) return fallback;
    const json = await res.json();
    const value = json.data?.value;
    if (value == null || typeof value !== 'object') return fallback;
    return { ...fallback, ...(value as T) };
  } catch { return fallback; }
}
```

### 1-4 SSR 模式关键差异

| 静态模式（SSG） | SSR 模式 |
|---------------|---------|
| `getStaticPaths()` 生成所有路由 | **不执行** `getStaticPaths()`，忽略返回的 props |
| `Astro.props` 由 getStaticPaths 传入 | 只能通过 `Astro.params` 读取 URL 参数 |
| 文章路由 `[...slug].astro` | 改为 `posts/[id].astro`（clomery 以 id 为主键） |

**动态路由页面模板**：

```astro
---
// posts/[id].astro — SSR 方式
const { id } = Astro.params;
if (!id) return Astro.redirect('/');
const post = await fetchPostById(id);
---
```

**分页路由模板**：

```astro
---
// [...page].astro
const pageParam = Astro.params.page;
const currentPage = pageParam ? parseInt(pageParam, 10) : 1;
const { total, items } = await fetchPostList(currentPage, PAGE_SIZE);
---
```

### 1-5 站点配置动态化

各布局/组件从 `/api/v1/config/:key` 读取配置，以静态 `config.ts` 值兜底：

```astro
---
// Layout.astro / Navbar.astro / Profile.astro 等
import { siteConfig as siteConfigDefault } from '../config';
import { fetchConfigKey } from '../utils/api-utils';

const siteConfig = await fetchConfigKey('site', siteConfigDefault);
---
```

需要动态化的典型文件（根据模板实际情况调整）：
- `layouts/Layout.astro` — title、themeColor、banner、favicon
- `layouts/MainGridLayout.astro` — banner 渲染
- `components/Navbar.astro` — 站点标题
- `components/widget/Profile.astro` — 头像、名称、简介、社交链接
- `components/Footer.astro` — 版权作者名
- `components/misc/License.astro` — 许可证信息

### 1-6 搜索替换（移除 Pagefind）

clomery 提供服务端搜索，无需静态索引。在搜索组件（Svelte/React）中：

```typescript
// 替换 window.pagefind.search(keyword)
const res = await fetch(`/api/v1/posts?search=${encodeURIComponent(keyword)}&page_size=8`);
const json = await res.json();
results = json.data?.items ?? [];
```

同时删除 Navbar 中的 Pagefind 加载脚本（`is:inline` 块）。

### 1-7 清理不需要的文件

```bash
# RSS 由 Go API 生成，删除 Astro 侧的 RSS
rm src/pages/rss.xml.ts

# 删除旧的静态路由文件（如果存在）
rm src/pages/posts/[...slug].astro
```

---

## 阶段二：打包部署

### 2-1 构建 Astro SSR bundle

```bash
cd <template>
pnpm exec astro build
# 产物：.netlify/build/entry.mjs + dist/
```

### 2-2 打包为 .pack

**Windows（PowerShell）**：

```powershell
cd D:\projects\myproject\astro-runtime\astro-runtime
.\astro-runtime.exe build --pack `
  --entry "<template>\.netlify\build\entry.mjs" `
  --dist "<template>\dist" `
  --out "<template>\bundle.pack"
```

**Linux/macOS**：

```bash
cd /path/to/astro-runtime
./astro-runtime build --pack \
  --entry <template>/.netlify/build/entry.mjs \
  --dist <template>/dist \
  --out <template>/bundle.pack
```

成功输出示例：`done in 3000ms — 10152 KB → bundle.pack`

### 2-3 部署到 clomery

```bash
# 复制 pack 文件（模板名与 config.yaml 的 view.name 一致）
cp <template>/bundle.pack clomery/packs/<template-name>.pack
```

确认 `clomery/config/config.yaml` 中 `view.name` 与 pack 文件名匹配：

```yaml
view:
  name: <template-name>   # 对应 packs/<template-name>.pack
```

### 2-4 重启 clomery

```bash
# 停止旧进程后重启
./clomery server --config config/config.yaml
```

### 2-5 验证

```bash
curl -o /dev/null -w "%{http_code}" http://127.0.0.1:8080/
# 期望：200

curl http://127.0.0.1:8080/api/v1/posts?page_size=3
# 期望：{"code":"success", "data":{"total":N, "items":[...]}}
```

---

## 阶段三：seed 站点配置

### 3-1 在 seed_app.go 中添加 seedConfigs

`clomery/internal/app/seed_app.go` 新增方法并在 `Run()` 中调用：

```go
import (
    "encoding/json"
    sitecfgmodel "clomery/internal/modules/sitecfg/model"
)

func (s *SeedApp) seedConfigs(ctx context.Context) error {
    type entry struct{ Key string; Value any }
    entries := []entry{
        {"site", map[string]any{
            "title": "My Blog", "subtitle": "副标题",
            "lang": "zh_CN",
            "themeColor": map[string]any{"hue": 250, "fixed": false},
            "banner": map[string]any{
                "enable": false, "src": "", "position": "center",
                "credit": map[string]any{"enable": false, "text": "", "url": ""},
            },
            "toc": map[string]any{"enable": true, "depth": 2},
            "favicon": []any{},
        }},
        {"profile", map[string]any{
            "avatar": "/avatar.jpg",
            "name": "作者名", "bio": "简介",
            "links": []any{
                map[string]any{"name": "GitHub", "url": "https://github.com/xxx", "icon": "fa6-brands:github"},
            },
        }},
        {"license", map[string]any{
            "enable": true,
            "name": "CC BY-NC-SA 4.0",
            "url":  "https://creativecommons.org/licenses/by-nc-sa/4.0/",
        }},
    }
    for _, e := range entries {
        b, _ := json.Marshal(e.Value)
        cfg := sitecfgmodel.SiteConfig{Key: e.Key, Value: string(b)}
        // DoNothing：不覆盖已有用户配置，保证幂等
        s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&cfg)
    }
    return nil
}
```

### 3-2 重新编译 clomery

> `./cmd` 目录是 `package cmd`，**不是** `main` 包，必须从根目录编译：

```bash
# Windows
cd clomery
GOOS=windows GOARCH=amd64 go build -o clomery.exe .

# Linux/macOS
go build -o clomery .
```

### 3-3 执行 seed

```bash
./clomery seed --config config/config.yaml
# 期望末行：✓ 测试数据填充成功
```

### 3-4 验证配置

```bash
curl http://127.0.0.1:8080/api/v1/config/site
# 期望：{"code":"success","data":{"key":"site","value":{"title":"My Blog",...}}}

curl http://127.0.0.1:8080/api/v1/config/profile
# 期望：{"code":"success","data":{"key":"profile","value":{"name":"作者名",...}}}
```

---

## 常见问题

| 现象 | 原因 | 解决 |
|------|------|------|
| esbuild "Cannot read file" | pnpm 虚拟存储 | `.npmrc` 加 `node-linker=hoisted` + reinstall |
| 页面 500，`Astro.props.xxx` undefined | SSR 下 getStaticPaths props 不传递 | 改用 `Astro.params` + API 查询 |
| API 返回空，分页偏移错误 | 参数名用了 `size` 而非 `page_size` | 改为 `?page=${p}&page_size=${size}` |
| `go build ./cmd` 输出 ar archive | `./cmd` 是 `package cmd` 非 `main` | 改为 `go build .`（从根目录） |
| clomery.exe 启动报"not valid application" | Go 编译时未指定 GOOS/GOARCH | `GOOS=windows GOARCH=amd64 go build -o clomery.exe .` |
| config_not_found | seed 使用了旧二进制 | 先 `go build` 再运行 seed |
| `@apply link` CSS 错误 | Tailwind 无法跨文件应用自定义类 | 用等效的内联 Tailwind 类替换 |

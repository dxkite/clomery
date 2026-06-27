# Windows 命令参考

本文件补充 SKILL.md 中各步骤在 Windows（PowerShell + Git Bash）下的等效命令。

---

## 阶段一：模板适配

### 安装依赖

```powershell
# PowerShell
Set-Location "<template>"
pnpm add @astrojs/netlify@6
```

---

## 阶段二：打包部署

### astro build

```powershell
Set-Location "<template>"
pnpm exec astro build 2>&1 | Select-String "Complete|error" | Select-Object -Last 5
```

### astro-runtime pack

```powershell
Set-Location "D:\projects\myproject\astro-runtime\astro-runtime"
.\astro-runtime.exe build --pack `
  --entry "D:\path\to\<template>\.netlify\build\entry.mjs" `
  --dist  "D:\path\to\<template>\dist" `
  --out   "D:\path\to\<template>\bundle.pack"
# 成功：done in NNNNms — XXXXKB → bundle.pack
```

### 复制 pack 并重启 clomery

```powershell
# 复制
Copy-Item "D:\path\to\<template>\bundle.pack" `
          "D:\projects\myproject\astro-runtime\clomery\packs\<name>.pack" -Force

# 停止旧进程
Get-Process -Name clomery -ErrorAction SilentlyContinue | Stop-Process -Force

# 启动
Set-Location "D:\projects\myproject\astro-runtime\clomery"
Start-Process -FilePath ".\clomery.exe" `
  -ArgumentList "server --config config/config.yaml" `
  -RedirectStandardOutput "C:\Users\$env:USERNAME\AppData\Local\Temp\clomery-out.log" `
  -RedirectStandardError  "C:\Users\$env:USERNAME\AppData\Local\Temp\clomery-err.log" `
  -NoNewWindow
Start-Sleep -Seconds 3
Invoke-WebRequest "http://127.0.0.1:8080/" -UseBasicParsing | Select-Object StatusCode
```

---

## 阶段三：seed 配置

### 编译 clomery（必须从根目录，非 ./cmd）

```bash
# Git Bash — 推荐，避免 PowerShell 编译出非 PE 格式
cd "D:/projects/myproject/astro-runtime/clomery"
GOOS=windows GOARCH=amd64 go build -o clomery.exe .
# 验证：xxd clomery.exe | head -1 → 开头应为 4d5a（MZ）
```

### 执行 seed

```powershell
Set-Location "D:\projects\myproject\astro-runtime\clomery"
.\clomery.exe seed --config config/config.yaml 2>&1 | Select-Object -Last 1
# 期望：✓ 测试数据填充成功
```

### 验证配置 API

```powershell
(Invoke-WebRequest "http://127.0.0.1:8080/api/v1/config/site" -UseBasicParsing).Content |
  ConvertFrom-Json | Select-Object -ExpandProperty data |
  Select-Object -ExpandProperty value | Select-Object title, lang
```

---

## 注意事项

- **Go 编译**：PowerShell 下 `go build` 可能输出 ar archive（非 PE）。始终用 Git Bash 执行 `GOOS=windows GOARCH=amd64 go build -o clomery.exe .`
- **路径分隔符**：PowerShell 用反斜杠 `\`，Git Bash 用正斜杠 `/`
- **进程冲突**：重启前先用 `Get-Process -Name clomery | Stop-Process -Force` 停止旧进程，否则端口 8080/8081 会冲突

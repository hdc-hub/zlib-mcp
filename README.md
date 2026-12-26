# zlib-lite · 本地图书搜索下载 MCP 服务

一个自包含的 Go 小程序，给支持 MCP 的 AI 客户端加上「搜书 → 挑版本 → 下载归档」能力。
**源码跨平台、零外部服务依赖**：不需要服务器、不需要数据库，也不往任何外部服务上传你的数据。仓库只含源码，第一次使用需本机编译一次。

## 第一步：从源码构建

仓库**不提交预编译二进制**（`bin/` 已加入 `.gitignore`），因为不同架构不能通用。按你的机器执行一次 `make`：

| 你的电脑 | 命令 | 产物 |
| --- | --- | --- |
| Apple Silicon Mac（M 系列） | `make` | `bin/zlib-lite` |
| Intel Mac | `make darwin-amd64` | `bin/zlib-lite-darwin-amd64` |
| Linux x86_64 | `make linux-amd64` | `bin/zlib-lite-linux-amd64` |
| Windows x86_64 | `make windows-amd64`，或见下方 | `bin/zlib-lite.exe` |

构建需要 **Go 1.26.11+**（`go.mod` 里指定），第一次构建会联网下载依赖。Go 不在 PATH 时写 `make GO=/你的/go/bin/go`。Windows 没装 make 就直接执行：

```
go build -ldflags="-s -w" -o bin/zlib-lite.exe ./cmd/zlib-lite
```

本目录**不带 Go 工具链**，也不带预编译二进制——但 Go 源码是跨平台的，编译一次即可，功能完全一致。

## 三步上手

**1. 构建并拿到可执行文件** — 按上表执行 `make`。先跑一下 `./bin/zlib-lite version`，能打印版本就说明这个二进制适合你的机器。

也可以执行 `make install` 把它装到 `~/.local/bin/zlib-lite`（用 `INSTALL_DIR=/别的/目录` 覆盖）。装好后 MCP 配置指向安装路径，**之后删除或移动源码目录都不影响运行**。

**2. 登录一次**

```
./bin/zlib-lite login          # Windows: bin\zlib-lite.exe login
```

按提示输入邮箱和密码（密码不回显、不写进任何日志）。程序只把**会话 cookies** 存到用户主目录下的 `.config/zlib/session.json`，不存密码。未登录时各工具会返回明确的报错提示。

> 这个 session 文件**不在项目里，不要打包分享**，每个人在自己的电脑上登录一次即可。额度规则与网站一致，受每日下载次数限制。

**3. 注册成 MCP 服务**（stdio 模式）

OpenCode 的 `~/.config/opencode/opencode.json`：

```json
{
  "mcp": {
    "servers": {
      "zlib": {
        "type": "local",
        "command": ["<项目文件夹的绝对路径>/bin/zlib-lite", "mcp"]
      }
    }
  }
}
```

其他 MCP 客户端（Claude Desktop 等）的通用写法：

```json
{
  "mcpServers": {
    "zlib": {
      "command": "<项目文件夹的绝对路径>/bin/zlib-lite",
      "args": ["mcp"]
    }
  }
}
```

把占位符换成真实绝对路径；Windows 指向 `.exe`。**移动或重命名这个文件夹后，记得同步改这里**。注册后在客户端里 `tools/list` 应能看到下面 6 个工具。

## 六个工具

| 工具 | 用途 |
| --- | --- |
| `search_books` | 按书名/作者搜索，支持格式、语言、数量筛选 |
| `get_book` | 取单本详情（含下载链接） |
| `get_profile` | 查账户与每日额度 |
| `check_domains` | 探测可用镜像（无需登录） |
| `download_book` | 按 `id:hash` 下载单本到指定目录 |
| `download_book_set` | **主工作流**：输入书名，自动搜索、按规则选 EPUB 与 PDF、建同名文件夹、规范命名后下载 |

下载结果落在 `<下载目录>/<书名>/<书名>.epub` 和 `<书名>.pdf`。

## 挑版本规则（`download_book_set`）

1. 中文版本优先；
2. 单本优先于套装 / 全集 / 系列 / 文集；
3. 体积 0.2–8 MB 优先，15 MB 以上的扫描版降权（CDN 上容易超时）；
4. 有出版社信息的版本加分；
5. EPUB、PDF 各取一个最高分结果，分别下载。

## 环境变量

| 变量 | 作用 | 默认值 |
| --- | --- | --- |
| `ZLIB_DOWNLOAD_DIR` | 下载根目录 | `~/Desktop/图书` |
| `ZLIB_DOMAIN` | 手动指定可用镜像域名 | 登录时保存的域名 |
| `ZLIB_PROXY` | HTTP 代理地址 | 无 |
| `ZLIB_DOWNLOAD_RETRIES` | 下载重试次数，`0` 表示关闭 | 内置默认值 |

## 后期要改，改哪里

| 想改什么 | 文件 |
| --- | --- |
| 增删 MCP 工具、改参数与返回结构 | `internal/lite/server.go` |
| 挑版本打分、命名规则、主工作流 | `internal/lite/workflow.go`（`editionScore` / `pickEdition` / `handleBookSet`） |
| 登录态读取、客户端构造 | `internal/lite/session.go` |
| 命令入口、默认下载目录 | `cmd/zlib-lite/main.go` |
| 搜索 / 下载 / 域名探测 / EAPI 底层 | `internal/zlib/` |
| 依赖版本 | `go.mod`、`go.sum` |

改完执行 `make` 重新构建即可，MCP 配置里的路径不用动。`go.mod` 的 module 名沿用上游 `github.com/heartleo/zlib`，本地构建不受影响；若要整体改名，需同步替换所有 import 路径。

## 已知限制

- `download_book_set` 只从**搜索第一页**挑版本；首页没有 EPUB 或 PDF 时会在 `warnings` 里说明，可自行改成翻页或多关键词重试。
- 一个格式下载失败只写进 `warnings`，不中断另一格式。
- 打分是启发式的，冷门版本可能选得不合适，按实际使用情况调权重即可。
- 每日下载次数受网站账户额度限制。
- `golang.org/x/term` 只被 `login` 使用，不进入 MCP 运行时。

## 来源与许可

基于开源项目 [heartleo/zlib](https://github.com/heartleo/zlib) 裁剪，只保留「搜索 + 下载」工作流，移除了 TUI（bubbletea）、Kindle（SMTP）、微信读书（二维码 + COS）等模块，因此体积与常驻内存显著更小（原版 18 MB / 15 个工具 → 本版约 8 MB / 6 个工具）。原项目采用 MIT 许可，全文见 `LICENSE`（Copyright (c) 2026 heartleo），本目录沿用同一许可。

> Z-Library 上的图书受版权保护。下载内容请仅用于个人阅读，不要分发或用于商业用途。

## 这个文件夹里有什么

```
zlib-mcp/
├── README.md            本文档
├── LICENSE              MIT 许可
├── Makefile             构建脚本
├── go.mod / go.sum      依赖定义
├── cmd/zlib-lite/       命令入口（login / mcp / version）
├── internal/lite/       MCP server 与工作流
├── internal/zlib/       核心库（搜索、下载、会话、域名）
└── bin/                 构建输出目录（make 生成，不提交）
```

**不包含**：预编译二进制、登录态、已下载的图书、任何个人账号信息。整个文件夹可以直接压缩发给别人，对方执行一次 `make` 即可。

# Git Stats

[English](README_EN.md) | 中文

一个强大的 Git 仓库统计分析工具，用于深入了解代码仓库的提交历史、作者贡献、文件变更和活跃度等信息。

## ✨ 功能特性

- 📊 **综合统计** - 仓库整体概览，包括提交数、作者数、文件变更等
- 👥 **作者分析** - 按贡献者统计提交次数、代码增删量
- 📝 **提交统计** - 查看提交历史、每日提交趋势、提交列表
- 📁 **文件分析** - 追踪文件变更、识别热点文件、查看文件历史
- 🔥 **活跃度分析** - 按小时、星期、月份统计提交活跃度
- 🌿 **分支管理** - 查看所有分支和标签信息
- 🏆 **贡献者排行** - 展示 Top 贡献者榜单
- 🎯 **灵活过滤** - 支持时间范围、作者、文件模式等多维度过滤
- 📄 **多种输出** - 支持表格和 JSON 格式输出

## 🚀 快速开始

### 安装

```bash
# 克隆项目
git clone <repository-url>
cd git-stats

# 构建
go build -o git-stats

# 或直接运行
go run main.go
```

### 基本使用

```bash
# 查看当前目录仓库的综合统计
git-stats stats

# 查看作者统计
git-stats authors

# 查看提交历史
git-stats commits list

# 查看活跃度分析
git-stats activity

# 查看文件统计
git-stats files stats
```

## 📖 命令详解

### 综合统计

```bash
# 显示仓库综合信息
git-stats stats

# 查看所有分支
git-stats stats branches

# 查看所有标签
git-stats stats tags

# 显示前 10 名贡献者
git-stats stats contributors
git-stats stats contributors --top 5
```

### 作者统计

```bash
# 显示所有作者的贡献统计
git-stats authors

# 只显示前 10 名作者
git-stats authors --top 10

# JSON 格式输出
git-stats authors --json
```

### 提交统计

```bash
# 每日提交统计
git-stats commits daily

# 列出所有提交
git-stats commits list

# 仓库概要信息
git-stats commits summary
```

### 文件统计

```bash
# 文件统计汇总
git-stats files stats

# 查看热点文件（修改最频繁）
git-stats files hot

# 查看指定文件的修改历史
git-stats files history path/to/file.go
```

### 活跃度分析

```bash
# 分析提交活跃度（按小时、星期、月份）
git-stats activity
```

## 🎛️ 全局参数

所有命令都支持以下参数：

| 参数 | 简写 | 说明 | 示例 |
|------|------|------|------|
| `--repo` | `-r` | 指定仓库路径 | `-r /path/to/repo` |
| `--since` | | 开始日期 | `--since 2024-01-01` |
| `--until` | | 结束日期 | `--until 2024-12-31` |
| `--author` | `-a` | 过滤作者（可多次指定） | `-a "John" -a "Jane"` |
| `--include` | `-i` | 包含文件模式 | `-i "*.go" -i "*.js"` |
| `--exclude` | `-e` | 排除文件模式 | `-e "vendor/*" -e "*.test"` |
| `--json` | | JSON 格式输出 | `--json` |

### 使用示例

```bash
# 分析特定时间范围的提交
git-stats stats --since 2024-01-01 --until 2024-12-31

# 分析特定作者的贡献
git-stats authors --author "John Doe"

# 只分析 Go 文件，排除 vendor 目录
git-stats files stats --include "*.go" --exclude "vendor/*"

# 分析其他仓库
git-stats stats --repo /path/to/other/repo

# 组合多个过滤条件
git-stats commits list --since 2024-06-01 --author "John" --include "*.go" --json
```

## 📦 依赖项

- [cobra](https://github.com/spf13/cobra) - 强大的 CLI 框架
- [go-git](https://github.com/go-git/go-git) - Git 操作库
- [tablewriter](https://github.com/olekukonko/tablewriter) - 美化表格输出
- [color](https://github.com/fatih/color) - 彩色终端输出

## 🏗️ 项目结构

```
git-stats/
├── main.go              # 程序入口
├── go.mod               # Go 模块定义
├── cmd/                 # 命令行命令
│   ├── root.go         # 根命令和全局配置
│   ├── stats.go        # 综合统计命令
│   ├── authors.go      # 作者统计命令
│   ├── commits.go      # 提交统计命令
│   ├── files.go        # 文件统计命令
│   └── activity.go     # 活跃度分析命令
└── internal/           # 内部包
    ├── analyzer/       # 核心分析逻辑
    │   └── analyzer.go
    ├── models/         # 数据模型
    │   └── models.go
    └── utils/          # 工具函数
        ├── filter.go   # 过滤器
        └── format.go   # 格式化输出
```

## 🔧 开发

### 环境要求

- Go 1.21 或更高版本

### 构建

```bash
# 开发构建
go build -o git-stats

# 生产构建（优化）
go build -ldflags="-s -w" -o git-stats

# 跨平台构建
# Windows
GOOS=windows GOARCH=amd64 go build -o git-stats.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o git-stats

# macOS
GOOS=darwin GOARCH=amd64 go build -o git-stats
```

### 运行测试

```bash
go test ./...
```

## 📝 示例输出

### 综合统计示例
```
===========================================
           仓库综合统计
===========================================

基本信息
----------------------------------------
总提交数:           1,234
作者数:             15
文件数:             456
代码行数(当前):     78,901
总增加行数:         125,678
总删除行数:         46,789
```

### 作者统计示例
```
+------------------+---------+------------+------------+
|       作者       | 提交数  |  新增行数  |  删除行数  |
+------------------+---------+------------+------------+
| John Doe         |     456 |     45,678 |     12,345 |
| Jane Smith       |     234 |     23,456 |      8,901 |
+------------------+---------+------------+------------+
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

---

**Git Stats** - 让 Git 仓库数据可视化，助力团队洞察开发历程 🚀

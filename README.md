# zlog

高性能、可配置的Go语言日志库，基于zerolog和lumberjack实现，提供结构化日志输出和文件轮转管理。

## 功能特性

- **结构化日志**：基于zerolog实现，支持JSON格式输出
- **文件轮转**：基于lumberjack实现，支持按大小、时间自动轮转
- **多级别支持**：支持debug、info、warn、error、fatal、panic等日志级别
- **灵活配置**：支持配置日志目录、文件名、大小限制、备份数量、保留天数和压缩

## 技术栈

- **Go语言**：1.25.0+
- **zerolog**：高性能结构化日志库
- **lumberjack**：日志文件轮转管理
- **pkg/errors**：错误包装和处理

## 安装

```bash
go get github.com/ningzining/zlog
```

## 使用说明

### 基本使用

```go
import (
	"github.com/ningzining/zlog"
	"github.com/rs/zerolog/log"
)

func main() {
	// 初始化日志配置
	config := &zlog.Config{
		Dir:        "./logs",              // 日志存储目录
		Filename:   "app",                 // 日志文件名前缀
		MaxSize:    10,                    // 单个日志文件最大大小(MB)
		MaxBackups: 30,                    // 保留的最大日志文件数
		MaxAge:     30,                    // 日志文件保留天数
		Compress:   false,                 // 是否压缩归档日志
		Level:      "info",                // 日志级别
	}

	// 初始化日志系统
	if err := zlog.Init(config); err != nil {
		panic(err)
	}

	// 输出不同级别的日志
	log.Debug().Msg("调试信息")
	log.Info().Msg("普通信息")
	log.Warn().Msg("警告信息")
	log.Error().Msg("错误信息")
	log.Fatal().Msg("致命错误")
	log.Panic().Msg(" panic错误")
}
```

### 高级使用

#### 结构化字段

```go
log.Info().
	Str("module", "user").
	Int("user_id", 123).
	Str("action", "login").
	Msg("用户登录")
```

#### 错误处理

```go
if err != nil {
	log.Error().Err(err).Msg("操作失败")
}
```

## 配置说明

| 配置项 | 类型 | 默认值 | 说明 |
|-------|------|-------|------|
| Dir | string | 无 | 日志存储目录，必须配置 |
| Filename | string | 无 | 日志文件名前缀，必须配置 |
| MaxSize | int | 无 | 单个日志文件最大大小(MB)，必须配置 |
| MaxBackups | int | 无 | 保留的最大日志文件数，必须配置 |
| MaxAge | int | 无 | 日志文件保留天数，必须配置 |
| Compress | bool | false | 是否压缩归档日志 |
| Level | string | 无 | 日志级别：debug/info/warn/error/fatal/panic |

## 项目结构

```
├── log.go         # 核心日志初始化和配置
├── writer.go      # 日志写入器实现
├── log_test.go    # 测试文件
├── go.mod         # Go模块文件
└── go.sum         # 依赖校验文件
```

## 核心模块

### 配置管理

通过`Config`结构体管理日志配置，包含日志目录、文件名、大小限制、备份数量、保留天数和压缩等配置项。

### 日志初始化

`Init`函数是主要的初始化入口，负责初始化zerolog和创建日志文件。

### 日志写入

使用lumberjack实现日志文件轮转，支持按大小、时间自动轮转日志文件。

### 日志级别管理

支持不同级别的日志输出，可通过配置文件设置日志级别。

## 示例

### 示例代码

```go
package main

import (
	"github.com/ningzining/zlog"
	"github.com/rs/zerolog/log"
)

func main() {
	// 初始化日志
	config := &zlog.Config{
		Dir:        "./logs",
		Filename:   "example",
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     7,
		Compress:   true,
		Level:      "debug",
	}

	if err := zlog.Init(config); err != nil {
		panic(err)
	}

	// 输出日志
	log.Debug().Msg("调试信息")
	log.Info().Msg("普通信息")
	log.Warn().Msg("警告信息")

	// 带结构化字段的日志
	log.Info().
		Str("service", "api").
		Int("port", 8080).
		Msg("服务启动")
}
```

### 输出示例

```json
{"level":"info","time":"2026-02-13 15:30:45.123","caller":"main.go:25","message":"普通信息"}
{"level":"info","time":"2026-02-13 15:30:45.124","caller":"main.go:30","service":"api","port":8080,"message":"服务启动"}
```

## 性能特性

- **零分配**：zerolog设计为零分配，提供极高的日志性能
- **异步写入**：支持异步写入，减少对主业务的影响
- **结构化输出**：JSON格式输出，便于日志分析和处理

## 适用场景

- **Web服务**：记录API请求和响应
- **后台任务**：记录任务执行状态和结果
- **微服务**：记录服务间调用和错误
- **任何需要结构化日志的Go应用**

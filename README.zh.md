<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/erero/release.yml?branch=main&label=BUILD)](https://github.com/yylego/erero/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/erero)](https://pkg.go.dev/github.com/yylego/erero)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/erero/main.svg)](https://coveralls.io/github/yylego/erero?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/erero.svg)](https://github.com/yylego/erero/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/erero)](https://goreportcard.com/report/github.com/yylego/erero)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# erero

**erero** 用于创建、包装和合并 Go 错误。每次调用返回非空错误时，记录一条 ERROR 日志。返回 `nil` 时不记录日志。

在掌握足够上下文的位置调用 erero，外层直接返回这个错误即可，避免重复记录。若只需记录已有的错误并原样返回，使用 `erero.Ero(err)`。

默认日志指向调用 erero 的那一行，标题是所用的函数名，如 `erero.Wrap`，错误原因在 `error` 字段里。使用自定义 zap 配置时，在启动阶段调用 `zaplog.SetLog`，并启用 `zap.AddCaller()` 保留调用位置。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

## 安装

```bash
go get github.com/yylego/erero
```

## 函数选择

| 函数                           | 使用场景                                 | 日志里的堆栈                       |
| ------------------------------ | ---------------------------------------- | ---------------------------------- |
| `New`                          | 用固定消息报告失败                       | 当前调用处                         |
| `Errorf`                       | 用格式化消息报告失败，可用 `%w` 包装原因 | 当前调用处                         |
| `Wrap` / `Wrapf`               | 给已有错误补充上下文                     | 当前调用处，加上原始错误自带的堆栈 |
| `WithMessage` / `WithMessagef` | 给已有错误补充上下文                     | 原始错误自带的堆栈                 |
| `Wro`                          | 简写，补充消息 `wrong`                   | 原始错误自带的堆栈                 |
| `Ero`                          | 记录已有错误并原样返回                   | 原始错误自带的堆栈                 |
| `Join`                         | 合并多个错误，如 `erero.Join(errs...)`   | 无                                 |

## 示例用法

`erero.Errorf` 支持与 `fmt.Errorf` 相同的 `%w` 写法，并附带堆栈。即使格式串里有多个 `%w`，也能用 `errors.Is` 和 `errors.As` 检查各个原因。

```go
package main

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/yylego/erero"
)

func parseCount(text string) (int, error) {
	count, err := strconv.Atoi(text)
	if err != nil {
		return 0, erero.Errorf("parse count: %w", err)
	}
	if count < 1 {
		return 0, erero.New("count must be positive")
	}
	return count, nil
}

func main() {
	count, err := parseCount("ten")
	if err != nil {
		if errors.Is(err, strconv.ErrSyntax) {
			fmt.Println("Use digits to set the count.")
		}
		return
	}
	fmt.Println(count)
}
```

⬆️ **源码:** [源码](internal/demos/demo1x/main.go)

### 附带堆栈的错误包装

`Wrap` 和 `Wrapf` 给已有错误补充上下文和堆栈。示例里的超时时间缺少单位，日志会标明配置文件名和解析失败的原因。

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/yylego/erero"
)

func readTimeout(name string, data []byte) (time.Duration, error) {
	var cfg struct {
		Timeout string `json:"timeout"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return 0, erero.Wrap(err, "decode config")
	}
	timeout, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return 0, erero.Wrapf(err, "parse timeout in %s", name)
	}
	return timeout, nil
}

func main() {
	timeout, err := readTimeout("config.json", []byte(`{"timeout":"30"}`))
	if err != nil {
		return
	}
	fmt.Println(timeout)
}
```

⬆️ **源码:** [源码](internal/demos/demo2x/main.go)

### 仅补充上下文

`WithMessage` 和 `WithMessagef` 保留原始错误，不额外采集堆栈。示例里的校验函数只返回错误，由 `processData` 记录一次校验失败的原因。

```go
package main

import (
	"errors"
	"fmt"

	"github.com/yylego/erero"
)

func validateAge(age int) error {
	if age < 0 {
		return fmt.Errorf("invalid age: %d", age)
	}
	if age < 18 {
		return errors.New("minimum age is 18")
	}
	return nil
}

func validateScore(score int) error {
	if score < 0 || score > 100 {
		return fmt.Errorf("invalid score: %d", score)
	}
	return nil
}

func processData(age, score int) error {
	if err := validateAge(age); err != nil {
		return erero.WithMessage(err, "validate age")
	}
	if err := validateScore(score); err != nil {
		return erero.WithMessage(err, "validate score")
	}
	return nil
}

func main() {
	if err := processData(20, 105); err != nil {
		return
	}
	fmt.Println("Data accepted")
}
```

⬆️ **源码:** [源码](internal/demos/demo3x/main.go)

---

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->

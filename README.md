<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/erero/release.yml?branch=main&label=BUILD)](https://github.com/yylego/erero/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/erero)](https://pkg.go.dev/github.com/yylego/erero)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/erero/main.svg)](https://coveralls.io/github/yylego/erero?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.22%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/erero.svg)](https://github.com/yylego/erero/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/erero)](https://goreportcard.com/report/github.com/yylego/erero)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# erero

**erero** creates, wraps and joins Go errors. Each function logs failures once at ERROR. A `nil` result produces no log.

Use erero at the point where you have enough context to log a failure. To avoid duplicate logs, pass the result back unchanged. Use `erero.Ero(err)` to log an existing cause without wrapping it.

The default log points to the line that calls erero. Its message is the function name, such as `erero.Wrap`, and the `error` field holds the cause. To use a custom zap configuration, set it at startup with `zaplog.SetLog` and include `zap.AddCaller()` to keep source locations.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Installation

```bash
go get github.com/yylego/erero
```

## Function Selection

| Function                       | Use case                                                             | Stack traces in the log                     |
| ------------------------------ | -------------------------------------------------------------------- | ------------------------------------------- |
| `New`                          | Report a failure with a fixed message                                | This line                                   |
| `Errorf`                       | Report a failure with a formatted message, using `%w` to wrap causes | This line                                   |
| `Wrap` / `Wrapf`               | Add context to a cause                                               | This line, plus the stack the cause carries |
| `WithMessage` / `WithMessagef` | Add context to a cause                                               | The stack the cause carries                 |
| `Wro`                          | Shorthand to add the message `wrong`                                 | The stack the cause carries                 |
| `Ero`                          | Log a cause and return it unchanged                                  | The stack the cause carries                 |
| `Join`                         | Combine multiple errors, such as `erero.Join(errs...)`               | None                                        |

## Example Usage

`erero.Errorf` supports `%w` just like `fmt.Errorf` and adds a stack trace. Use `errors.Is` and `errors.As` to inspect the causes, even when the format includes multiple `%w` verbs.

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

⬆️ **Source:** [Source](internal/demos/demo1x/main.go)

### Wrapping with a stack trace

`Wrap` and `Wrapf` add context and a stack trace to an existing cause. Here the timeout lacks a unit, so the log identifies the config file and the cause of the parsing failure.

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

⬆️ **Source:** [Source](internal/demos/demo2x/main.go)

### Context without a new stack trace

`WithMessage` and `WithMessagef` preserve the cause without adding a stack trace. Here the validation functions return errors without logging. `processData` logs the failed check once.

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

⬆️ **Source:** [Source](internal/demos/demo3x/main.go)

---

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->

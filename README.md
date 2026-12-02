# Caculator

使用 Go 和 MyGo 原生 UI 编写的桌面计算器。延续 Qt 版的键位布局和逐步计算方式，搭配立体按键、三套外观和精确的小数运算。

## 界面预览

| 暖砂 · Warm Sand | 石墨 · Graphite | 瓷白 · Porcelain |
| :---: | :---: | :---: |
| ![暖砂外观：米色机身、深色显示屏和陶土色等号键](docs/images/warm-sand.png) | ![石墨外观：深灰机身、深色显示屏和浅蓝色等号键](docs/images/graphite.png) | ![瓷白外观：浅色机身、浅蓝显示屏和蓝色等号键](docs/images/porcelain.png) |

预览由应用的实际 UI 渲染，展示输入 `128 + 64`、尚未按下等号的状态；不包含系统标题栏和菜单栏。

## 功能

- **基础运算**：加、减、乘、除，支持小数输入、退格和清空；显示区同时呈现当前输入与待执行的运算。
- **精确计算**：内部使用 `math/big.Rat` 保存精确值，例如 `0.1 + 0.2 = 0.3`；显示舍入不影响后续计算。
- **三套外观**：暖砂、石墨、瓷白，可从系统菜单切换并自动记住选择。
- **中英双语**：支持简体中文和 English，首次启动匹配系统首选语言，手动选择后自动保存。
- **键鼠操作**：屏幕按钮和物理键盘使用相同的输入逻辑，按键带有按下反馈。
- **可缩放窗口**：支持拖动边缘调整大小和最大化，按键与显示区随窗口缩放，长数字自动适配显示宽度。

## 快速开始

先安装 [mise](https://mise.jdx.dev/getting-started.html)，然后在项目根目录执行：

```sh
mise trust
mise install
mise run start
```

[mise.toml](mise.toml) 固定项目使用的 Go 和 golangci-lint 版本。MyGo 和它的命令行工具由 [go.mod](go.mod) 管理，首次运行会自动下载。

## 使用说明

### 外观与语言

打开系统菜单栏的「外观」，可在暖砂、石墨和瓷白之间切换，当前样式带有选中标记。

打开「语言」或「Language」，可在简体中文和 English 之间切换。切换外观或语言时会保留当前算式，下次启动会恢复上次选择。

### 键盘快捷键

| 操作 | 键盘 |
| --- | --- |
| 输入数字或小数点 | `0`–`9`、`.` |
| 加、减、乘、除 | `+`、`-`、`*`、`/` |
| 计算结果 | `Enter` 或 `=` |
| 删除最后一位 | `Backspace` |
| 清空 | `Esc` |

### 计算规则

- 连续运算**按输入顺序执行**，例如 `2 + 3 × 4 =` 得到 `20`。
- 等待下一操作数时，再按运算符会替换上一个，例如 `2 + × 3 =` 得到 `6`。
- 连续按 `=` 保留当前结果，不会重复执行上一次运算。
- 输入时保留 `0.`、`12.00` 等编辑状态。
- 循环小数和过长的结果最多显示 15 位有效数字，继续运算时仍使用舍入前的精确值。
- 除以零时显示「错误」或 `Error`，直接输入数字或小数点即可重新开始。

## 开发与构建

| 命令 | 用途 |
| --- | --- |
| `mise run start` | 启动计算器 |
| `mise run dev` | 启动应用并监听源码变化，保存后热重载 |
| `mise run test` | 运行计算逻辑和界面测试 |
| `mise run generate` | 根据多语言词条生成 Go 访问器 |
| `mise run fmt` | 写入 `modernize` 的自动修复，并用 `gofmt` 格式化 Go 源码 |
| `mise run lint` | 运行 golangci-lint，检查代码和 Go 格式 |
| `mise run vet` | 运行 Go 静态检查 |
| `mise run build` | 为当前平台打包，产物位于 `build/` |

macOS 打包会生成应用和 DMG。Apple Silicon 上可用 `open build/darwin-arm64/计算器.app` 打开构建产物。

### 代码结构

根目录保留启动入口，计算引擎和桌面应用分别放在 `internal/` 下，测试与对应源码放在同一目录：

```text
main.go
internal/
├── calculator/
│   ├── calculator.go
│   └── calculator_test.go
└── desktop/
    ├── app.go
    ├── view.go
    ├── view_test.go
    ├── appearance.go
    ├── appearance_test.go
    └── menu.go
```

| 文件 | 职责 |
| --- | --- |
| [main.go](main.go) | 调用 `desktop.Run` 启动应用 |
| [internal/calculator/calculator.go](internal/calculator/calculator.go) | 输入状态、精确运算与结果格式化，不依赖 UI |
| [internal/desktop/app.go](internal/desktop/app.go) | 窗口创建与应用事件绑定 |
| [internal/desktop/view.go](internal/desktop/view.go) | 显示区、按键布局与键盘交互 |
| [internal/desktop/appearance.go](internal/desktop/appearance.go) | 外观配色、切换与偏好保存 |
| [internal/desktop/menu.go](internal/desktop/menu.go) | 系统、外观与语言菜单 |
| [locales/](locales/) | 中英文词条与生成的 Go 访问器 |

依赖方向为 `main → desktop → calculator`。界面通过 `Display`、`Pending` 和 `HasError` 查询显示状态，计算器的内部状态和精确累加器不对外暴露。`locales/`、`resources/` 和 `docs/images/` 保留原位，启动、开发和构建命令不变。

修改 Go 源码后运行 `mise run fmt`、`mise run lint` 和 `mise run test`；涉及窗口启动或打包时，再运行 `mise run build`。修改多语言词条后运行 `mise run generate`，并一起提交生成的源码。更多约定见 [AGENTS.md](AGENTS.md)。

# Caculator 开发约定

Caculator 是用 Go 和 MyGo 原生 UI 实现的桌面计算器。根目录的 `main.go` 只负责启动；计算引擎位于 `internal/calculator`，桌面应用位于 `internal/desktop`，测试与对应源码放在同一目录。

## 开发命令

从仓库根目录使用 mise。`mise.toml` 固定开发用的 Go 和 golangci-lint 版本，`go.mod` 声明最低 Go 版本并固定 MyGo 依赖及 CLI。首次使用时执行 `mise trust` 和 `mise install`。

| 命令 | 用途 |
| --- | --- |
| `mise run start` | 启动应用 |
| `mise run dev` | 启动带热重载的 MyGo 开发环境 |
| `mise run fmt` | 应用 `modernize` 自动修复并用 `gofmt` 格式化，会写回源码 |
| `mise run lint` | 检查 Go 代码和格式 |
| `mise run vet` | 运行 Go 静态检查 |
| `mise run test` | 运行计算逻辑与界面测试 |
| `mise run generate` | 根据多语言词条生成 Go 访问器 |
| `mise run build` | 为当前平台打包，产物位于 `build/` |

修改 Go 源码后运行 `fmt`、`lint` 和 `test`。涉及窗口启动或打包的改动再运行 `build`。

## 代码入口和行为

- [internal/calculator/calculator.go](internal/calculator/calculator.go) 管理逐位输入和运算状态，不依赖 MyGo 或多语言词条。`entry` 保留 `0.`、`12.00` 等编辑状态，内部累加器用 `math/big.Rat` 保存精确值。链式计算直接使用累加器，循环小数和过长结果只在显示时舍入。
- 连续运算按输入顺序进行，`2 + 3 × 4 =` 得到 `20`。等待下一操作数时再按运算符会替换上一个，连续按 `=` 会保留当前结果。除以零时显示对应语言的错误提示，可以用数字或小数点开始下一次输入。
- [internal/desktop/view.go](internal/desktop/view.go) 构建显示区和键盘，负责将 MyGo 键盘事件转换为 `Calculator.Press` 输入。显示内容通过 `Display`、`Pending` 和 `HasError` 查询，不直接访问计算器内部状态。
- [main.go](main.go) 调用 `desktop.Run`；[internal/desktop/app.go](internal/desktop/app.go) 创建可缩放的窗口并绑定应用事件。布局变更应检查最小窗口、窄高及宽矮窗口中的长数字、待运算提示和按键。
- [internal/desktop/appearance.go](internal/desktop/appearance.go) 管理外观配色与偏好保存；[internal/desktop/menu.go](internal/desktop/menu.go) 统一构建系统、外观和语言菜单。界面词条分别放在 [简体中文](locales/zh-Hans.json) 和 [English](locales/en.json) 的目录文件中。改完词条后运行 `mise run generate`，并一起提交生成的 Go 源码。
- 计算行为变更用 [internal/calculator/calculator_test.go](internal/calculator/calculator_test.go) 中的按键序列验证。键鼠交互和缩放使用 [internal/desktop/view_test.go](internal/desktop/view_test.go) 中的 MyGo `ui.NewTester`；外观偏好保存使用 [internal/desktop/appearance_test.go](internal/desktop/appearance_test.go) 验证。

## 代码风格

- 用有含义的常量表达控制字符、输入限制、显示精度和布局约束。含义直接的数字键、运算符和配色值可以保留字面量。
- 注释解释行为背后的原因和边界条件，例如为何退格可按字节删除，以及为何继续计算时要使用显示舍入前的值。

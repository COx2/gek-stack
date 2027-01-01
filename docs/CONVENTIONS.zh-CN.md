# 模板的结构和约定

[English](CONVENTIONS.md) | [日本語](CONVENTIONS.ja.md) | 简体中文

这里整理了 [template/](../template/) 的文件夹划分方式和构建流程。虽然叫“约定”，不过请当作“我觉得这样做比较轻松”的建议来读。不合适的地方，尽管改掉。

不用全部记住，也能做出游戏。有疑问的时候再打开看看就足够了。

## 想请你先知道的事

如果赶时间，只要知道这四点就可以了。

1. 名字、版本和 ID 只写在 `app.json` 里，不用到处去改。
2. 放进 Git 的，只有人写的东西。构建生成的东西都会集中在 `build/` 和 `dist/` 里。
3. 构建分为“编译 → 暂存 → 打包”三个阶段，每个阶段的输出位置都是分开的。
4. 游戏规则放在不用打开画面也能测试的地方。

图中的颜色表示和哪个工具有关：浅蓝色是 Go，橙色是 Ebitengine，蓝色是 Kompou，灰色是其他。

## 文件夹的结构

```text
.
├── app.json             名字、版本、ID
├── main.go              只负责启动
├── go.mod / go.sum
├── internal/            游戏本体
│   ├── rules/           规则，不使用画面和声音
│   ├── game/            画面、输入、保存记录
│   ├── sound/           制作并播放音效
│   └── icon/            绘制图标
├── cmd/
│   └── build/           构建的本体
├── installer/
│   ├── installer.ts     安装包的定义
│   ├── Info.plist       macOS 的 .app 信息（模板）
│   ├── strings/         文字（按语言）
│   └── pages/           说明文（按语言）
└── scripts/
    ├── build.sh         构建的入口（Mac）
    └── build.bat        构建的入口（Windows）
```

构建之后会生成下面两个文件夹。它们都不会放进 Git，再构建一次就会恢复原样，所以随时可以放心删掉。

```text
build/
├── darwin-amd64/YourGame
├── darwin-arm64/YourGame
├── windows-amd64/YourGame.exe
└── staging/
    ├── THIRD_PARTY_LICENSES.txt
    ├── icon.ico
    ├── macos/YourGame.app
    └── windows/YourGame.exe
dist/
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-windows-x64-ja.msi
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

## `app.json`

游戏的名字和版本都集中在这个文件里。想把它变成自己的游戏时，先从这里改起吧。

![游戏、.exe、.app、安装包和 dist/ 里的文件名都来自 app.json](images/app-json.zh-CN.svg)

| 项目 | 内容 | 分享之后还能改吗 |
| --- | --- | --- |
| `name` | 显示给玩家看的名字。目前请使用英文字母和数字（[说明](SHARING.zh-CN.md#要发送的文件)） | 建议不要改。安装文件夹和应用的名字也会跟着变 |
| `exe` | 文件名。英文字母、数字、`-`、`_` | 建议不要改。记录的保存位置会变 |
| `version` | `1.2.3` 的形式 | 每次发布新版本时，请调高 |
| `maker` | 作者名。目前请使用英文字母和数字 | 可以改 |
| `identifier` | Mac 用的 ID。请选一个只有你使用的（例如 `io.github.<用户名>.<游戏名>`） | 请不要改 |
| `upgradeCode` | Windows 用的 ID。留空的话，第一次构建会生成并写进来 | 请不要改 |

如果从自己的另一个游戏复制一份来做新游戏，请把 `upgradeCode` 改回 `""`，`identifier` 也换成新的。如果保持同样的值，新游戏可能会被当成旧游戏的新版本。这里很容易忘记，请多留意一下。

## 文件该放在哪里

如果在想“这个文件该放哪儿呢”，请从上往下依次回答看看。

![由人编辑的放在源代码的文件夹，go build 的输出放在 build/<GOOS>-<GOARCH>/，成品放在 dist/，其他放在 build/staging/](images/where.zh-CN.svg)

- `build/` 下面使用 Go 的写法来区分（是 `darwin-arm64`，不是 `macos-arm64`），因为看到它的是写代码的人。
- `dist/` 里的文件名是 `<exe>-<版本>-<系统>-<CPU>[-<语言>].<扩展名>`。看到它的是收到文件的人，所以用了更熟悉的 `macos` 和 `windows`。
- `rsrc_windows_amd64.syso` 是例外。它用来给 `.exe` 加上图标，为了让 `go build` 能读到，会输出在 `main.go` 旁边。它不会放进 Git，不用在意。

## Go 代码

- `main.go` 只负责启动，游戏的内容放在 `internal/` 里。
- 文件夹按作用来划分。避开 `util` 这类看不出内容的名字，之后会更容易找到东西。
- `rules` 特意没有使用 Ebitengine。运行 `go test ./...`，不用打开画面就能确认“尖刺是不是都能躲开”这样的规则，所以可以放心地修改。
- 使用的方向统一为单向。改了哪里会影响到哪里，会更容易看清。

```text
main → game → rules
          └→ sound
main、cmd/build → icon
```

## 记录和错误保存在哪里

记录保存在 `os.UserConfigDir()` 下面，而不是安装位置。这样即使安装了新版本，记录也不会消失。

| 系统 | 保存位置 |
| --- | --- |
| Windows | `%AppData%\YourGame` |
| macOS | `~/Library/Application Support/YourGame` |

`best.txt` 里是最高分，`error.log` 里是无法运行时的错误。Windows 上没有地方显示错误，所以保存成了文件。如果有人告诉你“运行不了”，请对方把 `error.log` 发给你，就能找到线索。

## 构建的流程

```sh
scripts/build.sh            # 全部
scripts/build.sh windows    # 只做 .msi
scripts/build.sh macos      # 只做 .pkg 和 .dmg
```

在 Windows 上，用同样的参数运行 `scripts\build.bat` 就好。需要准备的只有 Go 和 Kompou。

![编译、暂存、打包三个阶段](images/build-flow.zh-CN.svg)

| 阶段 | 做什么 | 输出位置 |
| --- | --- | --- |
| 1. 编译 | 为每种系统和 CPU 的组合运行 `go build` | `build/<GOOS>-<GOARCH>/` |
| 2. 暂存 | 把 Mac 用的两个二进制文件合成一个，组装成 `.app`；复制 Windows 用的 `.exe` | `build/staging/` |
| 3. 打包 | 由 Kompou 制作安装包 | `dist/` |

- 具体的处理用 Go 写在 `cmd/build` 里。`build.sh` 和 `build.bat` 只是调用它，所以不用为 Windows 和 Mac 各写一遍。
- 会按文件名查找所用程序库的许可证文本，和游戏放在一起。如果某个程序库一份也找不到，构建会停下来告诉你。它也可能有遗漏，而且不会收集你自己添加的图片、声音和字体的许可证，所以分发之前请参考[把游戏发给别人](SHARING.zh-CN.md#把许可证也一起交给对方)自行确认。
- 图标也会在每次构建时，由 `internal/icon` 的代码重新生成。改了代码，下次构建就是新图标。
- 在 Mac 上构建时，`.app` 会带上一个“不属于任何人”的简易签名（ad-hoc 签名）。在 Windows 上构建时没有这个签名，不过没关系。
- 要用证书签名时，请在环境变量 `SIGNING_MACOS` 和 `SIGNING_WINDOWS` 中指定设置文件。步骤在[签名](SIGNING.zh-CN.md)里。

## 想改这些的时候，请看这里

希望能帮你快速找到想改的地方。

| 想做的事 | 修改的地方 |
| --- | --- |
| 换图标 | `internal/icon/icon.go` 里的 `at` |
| 增加声音 | `internal/sound/sound.go` |
| 使用图片文件 | 放在使用它的包旁边，用 `//go:embed` 读取 |
| 修改说明文字 | `installer/strings/`、`installer/pages/` |
| 在安装界面里放图片 | `installer/installer.ts` 的 `ui` 和 `macos` |
| 修改模块名 | `go.mod`，以及以 `yourgame/` 开头的 import |

玩游戏的人看不到模块名 `yourgame`。如果不介意，保持原样就好。

模板里的注释和构建时的提示是英文的。

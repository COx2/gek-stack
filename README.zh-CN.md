# GEK Stack

**做出来，发出去，请人来玩。**

[日本語](README.md) | [English](README.en.md) | 简体中文

![GEK Stack：用 Go 编写，用 Ebitengine 运行，用 Kompou 做成 Windows 和 Mac 的安装包](docs/images/gek.zh-CN.svg)

周日写了一个小游戏，想让朋友也玩一玩，不管对方用的是 Windows 还是 Mac。GEK Stack 就是为此准备的一套工具和做法：用 Go 编写，用 Ebitengine 运行，用 Kompou 做成安装包。

## Quick start

先来体验一下，一直做到安装包生成为止。把下面的命令复制、粘贴就可以了。

### Mac（已安装 Homebrew）

如果你在用 [Homebrew](https://brew.sh/zh-cn/)，直接把这段粘贴到“终端”里。

```sh
brew install go
brew install --cask cocotone/tap/kompou

git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
scripts/build.sh
open dist
```

### Mac（没有 Homebrew）

没有 Homebrew 也没关系。下面的命令会从官方来源直接安装 Kompou 和 Go。

```sh
curl -fsSL https://raw.githubusercontent.com/cocotone/kompou/main/install.sh | sh
curl -fL -o /tmp/go.pkg "https://go.dev/dl/go1.27.5.darwin-$(uname -m | sed s/x86_64/amd64/).pkg"
sudo installer -pkg /tmp/go.pkg -target /
```

最后要求输入密码时，请输入登录 Mac 的密码。输入时屏幕上不会显示任何字符，这是正常的。

完成后，**请重新打开一个“终端”窗口**，再粘贴下面这段。

```sh
curl -fsSL https://github.com/COx2/gek-stack/archive/refs/heads/main.tar.gz | tar xz
cp -R gek-stack-main/template my-game
cd my-game
scripts/build.sh
open dist
```

### Windows

打开 PowerShell，先把工具准备好。

```powershell
winget install -e --source winget --id GoLang.Go
winget install -e --source winget --id Git.Git
irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex
```

完成后，**请重新打开一个 PowerShell 窗口**，再粘贴下面这段。

```powershell
git clone https://github.com/COx2/gek-stack
Copy-Item -Recurse gek-stack\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### 完成了

打开的文件夹里，已经有 Windows 和 Mac 两边的安装包。无论你用的是哪个系统，一台电脑就能全部做出来。

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

里面是一个只用一个按键的小游戏。打开适合你电脑的那个，玩玩看吧。

![模板游戏：沿着白色圆环奔跑，躲开红色尖刺，收集黄色星星](docs/images/yourgame.png)

- 第一次构建需要下载程序库，会稍微久一点。
- 不需要另外安装 Ebitengine，Go 会自动准备好。
- 如果安装不顺利，或者不使用 winget，请从各自的页面安装 [Go](https://go.dev/dl/) 1.27.5 或更高版本、[Kompou](https://cocotone.github.io/kompou/) 1.4.3 或更高版本，以及 [Git](https://git-scm.com/)。

接下来，把它慢慢改成你自己的游戏就好。

## 1. 做出来

在 `my-game` 文件夹里运行下面的命令，不用制作安装包，就能马上启动游戏。

```sh
go run .
```

如果 Mac 提示找不到 developer tools，请改用下面的命令。不安装 Apple 的开发工具也能运行。

```sh
CGO_ENABLED=0 go run .
```

画面、声音和图标都是用简短的代码做出来的。换个颜色，多加几根尖刺，或者整个改成另一个游戏，从喜欢的地方开始改就好。

## 2. 发出去

打开 `app.json`，写上游戏的名字（`name`）、你的名字（`maker`），以及只有你使用的 ID（`identifier`，例如 `io.github.<用户名>.<游戏名>`）。然后再构建一次。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

模板目前没有中文版的 `.msi`，中文名字也无法写入现有的 `.msi`。`name` 和 `maker` 请先使用英文字母和数字。

## 3. 请人来玩

把 `.msi` 发给用 Windows 的人，把 `.dmg` 发给用 Mac 的人。

打开个人制作的安装包时，系统通常会警告“无法确认开发者”。不知情的人看到会不安，所以最好提前说一声。可以直接发送下面这段话：

> 这是我自己做的游戏。因为没有签名，打开时会出现警告。只有当文件是我直接发给你的时候，才请按下面的步骤继续。
>
> **Windows**：打开文件。出现“Windows 已保护你的电脑”时，点“更多信息”，再选“仍要运行”。
>
> **Mac**：打开 .dmg 里的 .pkg，出现警告后先关闭。然后打开“系统设置”→“隐私与安全性”，向下滚动，点“仍要打开”。

**没有签名的安装包，并不是每个人都能打开。** 在启用了“智能应用控制”的 Windows 11 电脑上，未签名的文件原则上会被阻止，也没有继续打开的按钮。公司或学校管理的电脑也可能不允许打开。请不要为了一个游戏，让别人关掉系统的保护功能。

签名之后，能打开的人会更多。Mac 需要加入 Apple Developer Program（每年 99 美元）。Windows 需要证书颁发机构的证书；微软的 Artifact Signing 目前只对美国和加拿大的个人开放。构建时，请为每个系统分别指定 [Kompou 的签名配置文件](https://github.com/cocotone/kompou/blob/main/docs/signing.md)：

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## 三个工具，两条原则

| 工具 | 负责什么 |
| --- | --- |
| [**G**o](https://go.dev/) | 编写代码，为两个系统构建 |
| [**E**bitengine](https://ebitengine.org/) | 画出来，响起来，动起来 |
| [**K**ompou](https://cocotone.github.io/kompou/) | 做成安装包，送到玩家手里 |

- **Code-made assets**：素材也用代码来做。
- **One-command build**：构建只要一条命令。

这些都不是规定，只是“这样做比较轻松”的建议。不合适的地方，换掉就好。

[docs/](docs/) 里的文档和模板中的注释目前只有日文。

## 支持的系统

目前支持 Windows 和 macOS，接下来计划支持 Linux。不涉及网页和手机。

## 关于这里

这是个人的兴趣项目。回复可能会慢，也有些事情做不到。如果你用 GEK Stack 做了什么，欢迎在 Issue 里告诉我。

Kompou 是我作为事业在开发的工具。它以 MIT 许可证开源，可以免费使用。我开始做 GEK Stack，是想在自己的兴趣里尽情地用它来玩。

## 许可证

- [template/](template/) 采用 [0BSD](template/LICENSE)。用它做出来的游戏，不需要保留 GEK Stack 的名字或版权声明。请删除其中的 `LICENSE`，或者换成你自己的。
- 其他文档和图片采用 [MIT 许可证](LICENSE)。

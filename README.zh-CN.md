# GEK Stack

**做出来，发出去，请人来玩。**

[日本語](README.md) | [English](README.en.md) | 简体中文

![GEK Stack：用 Go 编写，用 Ebitengine 运行，用 Kompou 做成 Windows 和 Mac 的安装包](docs/images/gek.zh-CN.svg)

周日写的一个小游戏，用 Windows 的朋友能玩，用 Mac 的朋友也能玩。我希望每个人都能轻松体会到这份快乐，于是把工具和做法整理到了一起。这就是 GEK Stack。

用 Go 编写，用 Ebitengine 运行，再用 Kompou 做成安装包。

## Quick start

先来体验一下，一口气做到安装包生成为止吧。只要把下面的命令复制、粘贴进去就好，暂时看不懂也没关系。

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

最后要求输入密码时，请输入登录 Mac 的密码。输入时屏幕上不会显示任何字符，不用担心，其实已经输入进去了。

完成后，**请重新打开一个“终端”窗口**，再粘贴下面这段。

```sh
curl -fsSL https://github.com/COx2/gek-stack/archive/refs/heads/main.tar.gz | tar xz
cp -R gek-stack-main/template my-game
cd my-game
scripts/build.sh
open dist
```

### Windows（可以使用 winget）

打开 PowerShell 或“命令提示符”都可以，用你习惯的那个就好，粘贴的内容是一样的。我们先把工具准备好。

```bat
winget install -e --source winget --id GoLang.Go
winget install -e --source winget --id Git.Git
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
```

完成后，**请重新打开一个窗口**，再粘贴下面这段。

```bat
git clone https://github.com/COx2/gek-stack
xcopy /E /I gek-stack\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### Windows（不能使用 winget）

如果提示找不到 winget，也没关系。下面的命令会从官方来源直接安装 Kompou 和 Go。同样，PowerShell 和“命令提示符”都可以用。

```bat
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
curl.exe -fLo go.msi https://go.dev/dl/go1.27.5.windows-amd64.msi
msiexec /i go.msi /passive
```

如果 Windows 询问是否允许更改，请确认内容后选择“是”。等 Go 的安装窗口关闭之后，**请重新打开一个窗口**，再粘贴下面这段。不需要安装 Git。

```bat
curl.exe -fLo gek-stack.zip https://github.com/COx2/gek-stack/archive/refs/heads/main.zip
tar -xf gek-stack.zip
xcopy /E /I gek-stack-main\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### 完成了

打开的文件夹里，Windows 和 Mac 两边的安装包都已经准备好了。无论你用的是哪个系统，手边的这一台电脑就能全部做出来。

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

里面是一个只用一个按键的小游戏。打开适合你电脑的那个，先玩玩看吧。

![模板游戏：沿着白色圆环奔跑，躲开红色尖刺，收集黄色星星](docs/images/yourgame.png)

- 第一次构建需要下载程序库，会稍微久一点。
- 不需要另外安装 Ebitengine，Go 会自动帮你准备好。
- 如果安装不顺利，请从各自的页面安装 [Go](https://go.dev/dl/) 1.27.5 或更高版本、[Kompou](https://cocotone.github.io/kompou/) 1.4.3 或更高版本，以及 [Git](https://git-scm.com/)。

能做到这里，就已经很棒了。接下来，把它慢慢改成你自己的游戏就好。

## 1. 做出来

制作游戏的时候，不必每次都做安装包。在 `my-game` 文件夹里运行下面的命令，就能马上启动游戏。

```sh
go run .
```

如果 Mac 提示找不到 developer tools，可以试试下面的命令。不安装 Apple 的开发工具也能运行。

```sh
CGO_ENABLED=0 go run .
```

画面、声音和图标都是用简短的代码做出来的。可以换个颜色，多加几根尖刺，或者干脆改成另一个游戏。从哪里开始都没关系，挑你感兴趣的地方，放心地改吧。

## 2. 发出去

打开 `app.json`，试着写上游戏的名字（`name`）、你的名字（`maker`），以及只有你使用的 ID（`identifier`，例如 `io.github.<用户名>.<游戏名>`）。每一项的写法，在[模板的结构和约定](docs/CONVENTIONS.zh-CN.md#appjson)里有介绍。写好之后，再构建一次就可以了。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

很抱歉，模板目前还没有中文版的 `.msi`，中文名字也无法写入现有的 `.msi`。`name` 和 `maker` 请先使用英文字母和数字。

## 3. 请人来玩

把 `.msi` 发给用 Windows 的朋友，把 `.dmg` 发给用 Mac 的朋友吧。

打开个人制作的安装包时，系统通常会警告“无法确认开发者”。这并不是说你的游戏有问题，只是不知情的人看到，难免会有点不安。提前说一声，对方也会更放心。下面这段话可以直接发给朋友，也可以改成你自己的说法：

> 我做了一个游戏，有空的话来玩玩看吧！这是我个人做的，没有签名，所以打开时会出现警告。只有当文件是我直接发给你的时候，才请按下面的步骤继续。
>
> **Windows**：打开文件。出现“Windows 已保护你的电脑”时，点“更多信息”，再选“仍要运行”。
>
> **Mac**：打开 .dmg 里的 .pkg，出现警告后先关闭。然后打开“系统设置”→“隐私与安全性”，向下滚动，点“仍要打开”。
>
> 如果照着做还是打不开，多半是被电脑的设置拦住了。请不要改动设置，直接告诉我就好。

有一件事想先告诉你：**没有签名的安装包，并不是每个人都能打开。** 在启用了“智能应用控制”的 Windows 11 电脑上，未签名的文件原则上会被阻止，也没有继续打开的按钮。公司或学校管理的电脑也可能不允许打开。请不要为了一个游戏，让别人关掉系统的保护功能。见面时用你的电脑一起玩，也很开心。

如果也想让这些朋友玩到，可以看看[签名](docs/SIGNING.zh-CN.md)。签名需要花钱，刚开始的时候不准备也没关系。更详细的说明整理在[把游戏发给别人](docs/SHARING.zh-CN.md)里，需要时可以看看。

还有一件重要的事。你的游戏里包含 Go、Ebitengine 等软件，**需要遵守它们的许可证的，是分发游戏的你。** 哪怕只发给一位朋友，也一样。构建时会收集找到的许可证文本，放进安装包，但这不一定就足够了。分发之前，请读一读[把许可证也一起交给对方](docs/SHARING.zh-CN.md#把许可证也一起交给对方)，并确认各个许可证的原文。

## 三个工具，两条原则

| 工具 | 负责什么 |
| --- | --- |
| [**G**o](https://go.dev/) | 编写代码，为两个系统构建 |
| [**E**bitengine](https://ebitengine.org/) | 画出来，响起来，动起来 |
| [**K**ompou](https://cocotone.github.io/kompou/) | 做成安装包，送到玩家手里 |

- **Code-made assets**：素材也用代码来做。
- **One-command build**：构建只要一条命令。

这些都不是规定，只是我觉得“这样做比较轻松”的一点建议。有不合适的地方，请尽管换掉。

如果想再多了解一点，也欢迎看看这些。

- [我的想法](docs/PRINCIPLES.zh-CN.md)：为什么选这三个，以及其他工具更合适的时候
- [模板的结构和约定](docs/CONVENTIONS.zh-CN.md)：文件夹的划分和构建的流程
- [把游戏发给别人](docs/SHARING.zh-CN.md)：要遵守的许可证、想提前告诉对方的事，以及对方的打开方法
- [签名](docs/SIGNING.zh-CN.md)：让更多人能打开的方法和费用

模板里的注释和构建时的提示是英文的。

## 支持的系统

目前支持 Windows 和 macOS，接下来计划支持 Linux。很抱歉，网页和手机不在支持范围内。

## 关于这里

这是个人的兴趣项目。回复可能会慢一些，也不一定能满足所有的要求，感谢你的耐心和理解。如果你用 GEK Stack 做了什么，哪怕再小，也欢迎在 Issue 里告诉我，我会非常高兴的。

Kompou 是我作为事业在开发的工具。它以 MIT 许可证开源，任何人都可以免费使用。我开始做 GEK Stack，是想在自己的兴趣里尽情地用它来玩。

## 许可证

- [template/](template/) 采用 [0BSD](template/LICENSE)。用它做出来的游戏，不需要保留 GEK Stack 的名字或版权声明，请放心使用。复制过去的 `LICENSE`，记得删掉，或者换成你自己的。
- 其他文档和图片采用 [MIT 许可证](LICENSE)。
- 游戏里包含的 Go、Ebitengine 等软件，各有自己的许可证。分发之前想请你确认的事，整理在[把游戏发给别人](docs/SHARING.zh-CN.md#把许可证也一起交给对方)里（不是法律建议）。

# GEK Stack

**做出来，发出去，请人来玩。**

[日本語](README.md) | [English](README.en.md) | 简体中文

![GEK Stack：用 Go 编写，用 Ebitengine 运行，用 Kompou 做成 Windows 和 Mac 的安装包](docs/images/gek.zh-CN.svg)

周日写了一个小游戏，想让朋友也玩一玩，不管对方用的是 Windows 还是 Mac。GEK Stack 就是为此准备的一套工具和做法：用 Go 编写，用 Ebitengine 运行，用 Kompou 做成安装包。

## 1. 做出来

安装 [Go](https://go.dev/dl/) 1.27.5 或更高版本，然后把 [template/](template/) 文件夹复制一份，起个喜欢的名字。

```sh
git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
go run .
```

在 Windows 上，也可以用文件资源管理器复制 `template`。

一个只用一个按键的小游戏就会运行起来。

![模板游戏：沿着白色圆环奔跑，躲开红色尖刺，收集黄色星星](docs/images/yourgame.png)

画面、声音和图标都是用简短的代码做出来的。换个颜色，多加几根尖刺，或者整个改成另一个游戏，从喜欢的地方开始改就好。

## 2. 发出去

安装 [Kompou](https://cocotone.github.io/kompou/) 1.4.3 或更高版本，在 `app.json` 里写上游戏的名字和你的名字。剩下的只要一条命令。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

`dist/` 里会出现 Windows 用的 `.msi`（英文版和日文版），以及 Mac 用的 `.dmg` 和 `.pkg`。无论在哪个系统上构建，两边的安装包都能做出来。

模板目前没有中文版的 `.msi`，中文名字也无法写入现有的 `.msi`。`app.json` 里的 `name` 和 `maker` 请先使用英文字母和数字。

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

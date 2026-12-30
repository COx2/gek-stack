# GEK Stack

**Make it. Share it. Get it played.**

[日本語](README.md) | English | [简体中文](README.zh-CN.md)

![GEK Stack: write it in Go, run it with Ebitengine, turn it into Windows and Mac installers with Kompou](docs/images/gek.en.svg)

You wrote a small game on Sunday, and you want your friends to play it, whether they use Windows or a Mac. GEK Stack is a set of tools and habits for that: write it in Go, run it with Ebitengine, and turn it into installers with Kompou.

## Quick start

Let's go all the way to the installers first. Copy the commands, paste them, and that's it.

### Mac, with Homebrew

If you use [Homebrew](https://brew.sh/), paste this into Terminal.

```sh
brew install go
brew install --cask cocotone/tap/kompou

git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
scripts/build.sh
open dist
```

### Mac, without Homebrew

No Homebrew? No problem. This gets Kompou and Go straight from their official sources.

```sh
curl -fsSL https://raw.githubusercontent.com/cocotone/kompou/main/install.sh | sh
curl -fL -o /tmp/go.pkg "https://go.dev/dl/go1.27.5.darwin-$(uname -m | sed s/x86_64/amd64/).pkg"
sudo installer -pkg /tmp/go.pkg -target /
```

When it asks for a password, type the one you log in to your Mac with. Nothing appears as you type, but it is being entered.

Then **open a new Terminal window** and paste the rest.

```sh
curl -fsSL https://github.com/COx2/gek-stack/archive/refs/heads/main.tar.gz | tar xz
cp -R gek-stack-main/template my-game
cd my-game
scripts/build.sh
open dist
```

### Windows

Open PowerShell and get the tools first.

```powershell
winget install -e --source winget --id GoLang.Go
winget install -e --source winget --id Git.Git
irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex
```

Then **open a new PowerShell window** and paste the rest.

```powershell
git clone https://github.com/COx2/gek-stack
Copy-Item -Recurse gek-stack\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### There they are

The folder that opens has the installers for both Windows and the Mac. One computer is enough to build them all, whichever system it runs.

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

Inside is a small one-button game. Open the one for your computer and give it a try.

![The template game: run around a white ring, avoid the red spikes and collect the yellow stars](docs/images/yourgame.png)

- The first build takes a little longer, because it downloads the libraries.
- You don't need to install Ebitengine. Go fetches it for you.
- If something doesn't install, or you don't use winget, get [Go](https://go.dev/dl/) 1.27.5 or later, [Kompou](https://cocotone.github.io/kompou/) 1.4.3 or later and [Git](https://git-scm.com/) from their own pages.

From here on, you turn it into a game of your own.

## 1. Make it

In the `my-game` folder, this starts the game right away, without making installers.

```sh
go run .
```

If your Mac says that no developer tools were found, run it like this. It works without Apple's developer tools.

```sh
CGO_ENABLED=0 go run .
```

The graphics, the sounds and the icon are all short pieces of code. Change a color, add more spikes, or replace the whole game. Start wherever you like.

## 2. Share it

Open `app.json` and write the name of your game (`name`), your own name (`maker`) and an ID that only you use (`identifier`, such as `io.github.<your user name>.<your game>`). Use plain Latin letters in `name` and `maker` if you want the English `.msi`. Then build again.

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

## 3. Get it played

Send the `.msi` to people on Windows and the `.dmg` to people on a Mac.

An installer made by an individual usually brings up a warning about an unknown developer. It looks alarming to someone who doesn't expect it, so tell people beforehand. Here is a message you can send:

> This is a game I made. It isn't signed, so your computer will show a warning. Please go on only if you got the file directly from me.
>
> **Windows:** Open the file. When "Windows protected your PC" appears, choose "More info", then "Run anyway".
>
> **Mac:** Open the .pkg in the .dmg and close the warning. Then open System Settings > Privacy & Security, scroll down and choose "Open Anyway".

**Not everyone can open an unsigned installer.** On Windows 11 PCs where Smart App Control is on, unsigned files are generally blocked with no button to continue, and computers managed by a company or a school may refuse them too. Don't ask anyone to turn their protection off for a game.

Signing lets more people open it. For the Mac it takes the Apple Developer Program (99 USD a year). For Windows it takes a certificate from a certificate authority, or Microsoft's Artifact Signing (individuals in the USA and Canada only). The build takes a [Kompou signing file](https://github.com/cocotone/kompou/blob/main/docs/signing.md) for each system:

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## Three tools, two principles

| Tool | What it does |
| --- | --- |
| [**G**o](https://go.dev/) | You write the game in it, and it builds for both systems |
| [**E**bitengine](https://ebitengine.org/) | Draws, plays sounds and runs the game |
| [**K**ompou](https://cocotone.github.io/kompou/) | Makes the installers that people receive |

- **Code-made assets**: the graphics and sounds are code, too.
- **One-command build**: one command makes everything you hand out.

These are suggestions that made things easier for me, not rules. Replace whatever doesn't suit you.

The documents in [docs/](docs/) and the comments in the template are in Japanese for now.

## Supported systems

Windows and macOS today. Linux is planned next. The web and phones are out of scope.

## About this place

This is a personal hobby project. Replies can be slow, and some requests won't be possible. If you make something with GEK Stack, I'd love to hear about it in an issue.

Kompou is a tool that I develop as my business. It is open source under the MIT License and free to use. I started GEK Stack to have as much fun with it as I can in my own hobby.

## License

- [template/](template/) is under [0BSD](template/LICENSE). A game you make from it doesn't have to mention GEK Stack or keep the copyright notice. Delete its `LICENSE` or replace it with your own.
- Everything else, the documents and the figures, is under the [MIT License](LICENSE).

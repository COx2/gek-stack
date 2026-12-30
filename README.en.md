# GEK Stack

**Make it. Share it. Get it played.**

[日本語](README.md) | English | [简体中文](README.zh-CN.md)

![GEK Stack: write it in Go, run it with Ebitengine, turn it into Windows and Mac installers with Kompou](docs/images/gek.en.svg)

You wrote a small game on Sunday, and now your friends are playing it, on Windows and on their Macs. I'd love for anyone to be able to enjoy that feeling, so I put the tools and the know-how together in one place. That's GEK Stack.

You write the game in Go, run it with Ebitengine, and turn it into installers with Kompou.

## Quick start

Let's start by going all the way to finished installers. Just copy the commands and paste them in. You don't need to understand them yet.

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

When it asks for a password, type the one you log in to your Mac with. Nothing appears as you type, but don't worry, it's being entered.

When that's done, **open a new Terminal window** and paste the rest.

```sh
curl -fsSL https://github.com/COx2/gek-stack/archive/refs/heads/main.tar.gz | tar xz
cp -R gek-stack-main/template my-game
cd my-game
scripts/build.sh
open dist
```

### Windows, with winget

Open PowerShell or Command Prompt, whichever you like. The commands are the same in both. Let's get the tools first.

```bat
winget install -e --source winget --id GoLang.Go
winget install -e --source winget --id Git.Git
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
```

When that's done, **open a new window** and paste the rest.

```bat
git clone https://github.com/COx2/gek-stack
xcopy /E /I gek-stack\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### Windows, without winget

If it says that winget can't be found, that's all right. This gets Kompou and Go straight from their official sources. It works in both PowerShell and Command Prompt, too.

```bat
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
curl.exe -fLo go.msi https://go.dev/dl/go1.27.5.windows-amd64.msi
msiexec /i go.msi /passive
```

When Windows asks whether to allow changes, have a look and choose "Yes". Once the Go installer has closed, **open a new window** and paste the rest. You don't need to install Git.

```bat
curl.exe -fLo gek-stack.zip https://github.com/COx2/gek-stack/archive/refs/heads/main.zip
tar -xf gek-stack.zip
xcopy /E /I gek-stack-main\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### There they are

The folder that opens has installers for both Windows and the Mac, all made on your one computer. It works the same way from either system.

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

Inside is a small one-button game. Open the installer for your computer and have a go.

![The template game: run around a white ring, avoid the red spikes and collect the yellow stars](docs/images/yourgame.png)

- The first build takes a little longer, because it downloads the libraries.
- There's no need to install Ebitengine. Go fetches it for you.
- If something won't install, you can get [Go](https://go.dev/dl/) 1.27.5 or later, [Kompou](https://cocotone.github.io/kompou/) 1.4.3 or later and [Git](https://git-scm.com/) from their own pages.

If you've made it this far, the hard part is over. From here on, you're turning it into a game of your own.

## 1. Make it

While you're working on the game, you don't have to make installers every time. Run this in the `my-game` folder and it starts right away.

```sh
go run .
```

If your Mac says that no developer tools were found, try it like this instead. You don't need to install Apple's developer tools.

```sh
CGO_ENABLED=0 go run .
```

The graphics, the sounds and the icon are all short pieces of code. Try changing a color, add a few more spikes, or turn it into a completely different game. There's no wrong place to start, so go with whatever catches your eye.

## 2. Share it

Open `app.json` and fill in the name of your game (`name`), your own name (`maker`) and an ID that only you use (`identifier`, such as `io.github.<your user name>.<your game>`). There's more about each of them in [How the template is laid out](docs/CONVENTIONS.en.md#appjson). If you'd like the English `.msi` too, please use plain Latin letters in `name` and `maker`.

Then all that's left is to build again.

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

## 3. Get it played

Send the `.msi` to your friends on Windows and the `.dmg` to your friends on a Mac.

An installer made by an individual usually brings up a warning about an unknown developer. Nothing is wrong with your game, but the warning can be a little unsettling if you don't see it coming, so it's kind to mention it beforehand. Here's a message you're welcome to use, in your own words if you like:

> I made a game, and I'd be happy if you gave it a try! I made it on my own and it isn't signed, so your computer will show a warning. Please go on only if you got the file directly from me.
>
> **Windows:** Open the file. When "Windows protected your PC" appears, choose "More info", then "Run anyway".
>
> **Mac:** Open the .pkg in the .dmg and close the warning. Then open System Settings > Privacy & Security, scroll down and choose "Open Anyway".
>
> If it still won't open, your computer's settings are probably blocking it. Please leave them as they are and just let me know.

There's one thing I'd like you to know: **not everyone can open an unsigned installer.** On Windows 11 PCs where Smart App Control is on, unsigned files are generally blocked with no button to continue, and computers managed by a company or a school may refuse them too. Please don't ask anyone to turn their protection off for a game. Playing it together on your computer is fun, too.

When you want to reach those people as well, have a look at [Signing](docs/SIGNING.en.md). It costs money, so there's no need to have it ready when you're just starting out. There's also a longer guide to [sharing your game](docs/SHARING.en.md), whenever you'd like it.

One more thing matters. Your game contains software such as Go and Ebitengine, and **the person who has to keep their licenses is you, the one who shares the game.** That's true even when you give it to one friend. The build collects the license texts it finds and puts them in the installers, but that may not be all you need. Before you share your game, please read [Pass the licenses along, too](docs/SHARING.en.md#pass-the-licenses-along-too) and check the licenses themselves.

## Three tools, two principles

| Tool | What it does |
| --- | --- |
| [**G**o](https://go.dev/) | You write the game in it, and it builds for both systems |
| [**E**bitengine](https://ebitengine.org/) | Draws, plays sounds and runs the game |
| [**K**ompou](https://cocotone.github.io/kompou/) | Makes the installers that people receive |

- **Code-made assets**: the graphics and sounds are code, too.
- **One-command build**: one command makes everything you hand out.

None of these are rules. They're just things that made life easier for me, so please feel free to swap out whatever doesn't suit you.

If you'd like to know a little more, these are for you.

- [The thinking behind it](docs/PRINCIPLES.en.md): why I chose these three, and when another tool may suit you better
- [How the template is laid out](docs/CONVENTIONS.en.md): the folders, and how a build works
- [Sharing your game](docs/SHARING.en.md): the licenses to keep, what to tell people beforehand, and how they open it
- [Signing](docs/SIGNING.en.md): how to reach more people, and what it costs

## Supported systems

GEK Stack works for Windows and macOS today, and Linux is planned next. I'm afraid it doesn't cover the web or phones.

## About this place

This is a personal hobby project. I may be slow to reply, and I can't promise to do everything I'm asked, so thank you for being patient with me. If you make something with GEK Stack, however small, I'd be delighted to hear about it in an issue.

Kompou is a tool that I develop as my business. It's open source under the MIT License, and free for everyone to use. I started GEK Stack to have as much fun with it as I can in my own hobby.

## License

- [template/](template/) is under [0BSD](template/LICENSE). A game you make from it doesn't have to mention GEK Stack or keep the copyright notice, so please use it without a second thought. Just remember to delete the copied `LICENSE` or replace it with your own.
- Everything else, the documents and the figures, is under the [MIT License](LICENSE).
- Go, Ebitengine and the other software inside your game have licenses of their own. Things to check before you share it are in [Sharing your game](docs/SHARING.en.md#pass-the-licenses-along-too). (That page isn't legal advice.)

# GEK Stack

**Make it. Share it. Get it played.**

[日本語](README.md) | English | [简体中文](README.zh-CN.md)

![GEK Stack: write it in Go, run it with Ebitengine, turn it into Windows and Mac installers with Kompou](docs/images/gek.en.svg)

You wrote a small game on Sunday, and you want your friends to play it, whether they use Windows or a Mac. GEK Stack is a set of tools and habits for that: write it in Go, run it with Ebitengine, and turn it into installers with Kompou.

## 1. Make it

Install [Go](https://go.dev/dl/) 1.27.5 or later, and copy the [template/](template/) folder under a name you like.

```sh
git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
go run .
```

On Windows, you can copy `template` in File Explorer instead.

A small one-button game starts.

![The template game: run around a white ring, avoid the red spikes and collect the yellow stars](docs/images/yourgame.png)

The graphics, the sounds and the icon are all short pieces of code. Change a color, add more spikes, or replace the whole game. Start wherever you like.

## 2. Share it

Install [Kompou](https://cocotone.github.io/kompou/) 1.4.3 or later, and write the name of your game and your own name in `app.json`. The rest is one command.

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

The installers for Windows (`.msi`, in English and Japanese) and for the Mac (`.dmg` and `.pkg`) appear in `dist/`. You can build all of them on either system.

The name of the game and your own name need plain Latin letters for the English `.msi`.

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

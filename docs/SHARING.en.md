# Sharing your game

[日本語](SHARING.md) | English | [简体中文](SHARING.zh-CN.md)

This is a guide to handing your finished game to someone and having them open it. You've put work into it, so let's prepare a little, and make it a pleasant thing to receive.

## The files to hand over

| For | File |
| --- | --- |
| Windows, in English | `…-windows-x64-en.msi` |
| Windows, in Japanese | `…-windows-x64-ja.msi` |
| Mac (macOS 13 or later) | `…-macos-universal.dmg` |

The `.dmg` holds both the installer and an uninstaller for later, so it's the one I'd usually give people. Use the `.pkg` when you want to hand over the installer alone.

If the name of your game or your own name contains Japanese or other non-Latin characters, the English `.msi` isn't made, because its character set can't hold them. To share it with English speakers, it's safest to use plain Latin letters.

## Pass the licenses along, too

Your game contains software made by other people, such as Go and Ebitengine. All of it is free to use, but its licenses set conditions for passing it on. **The person who has to check and keep them is the one who shares the game, and that's you. Please prepare with that in mind even when you give it to just one friend, and even when the game is free.**

This section is a note of what I looked up while making the template. It isn't legal advice, and it may contain mistakes or leave things out, so please read the licenses themselves before you share your game. If you're unsure, or if you share it as part of your work, I'd recommend asking a lawyer or another qualified professional.

### Some of the conditions in the licenses

This isn't a complete list.

| What you use | License | Examples of its conditions |
| --- | --- | --- |
| Go (the standard library, and the Go font used for the text in the game) | [BSD 3-Clause](https://go.dev/LICENSE) | When you share it in binary form, reproduce the copyright notice, the conditions and the disclaimer in the documentation or other materials. Don't use the authors' names to endorse or promote your product without permission |
| Ebitengine | [Apache License 2.0](https://github.com/hajimehoshi/ebiten/blob/main/LICENSE) | Give recipients a copy of the license. If there's a NOTICE file, include its notices. If you change files, say so in them |
| Libraries that Ebitengine uses | A license of their own | Please check the texts collected in `THIRD_PARTY_LICENSES.txt` |
| Kompou | [MIT](https://github.com/cocotone/kompou/blob/main/LICENSE) | If you share Kompou itself, include its copyright notice and license text. For the installers you make, its [README](https://github.com/cocotone/kompou#license) says that Kompou requires no attribution |
| The GEK Stack template | [0BSD](../template/LICENSE) | It has no condition to keep the copyright notice |

### What the build can and can't do for you

The template's build collects the license texts it finds in `THIRD_PARTY_LICENSES.txt` and puts that file in the installers. **It's only there to help you prepare. It doesn't guarantee that everything you need is there, or that the conditions are met.** It looks for file names such as `LICENSE` and `NOTICE`, so it misses files with other names and notices that are only in the source code. Please read through the file once before you share your game.

| How you share it | Where the license texts are |
| --- | --- |
| `.msi`, `.pkg` or `.dmg` | They go into the install folder on Windows, and into `YourGame.app/Contents/Resources/` on a Mac |
| The `.app` from `build/staging/macos/`, in a ZIP | Inside the `.app` |
| The `.exe` or another bare executable, in a ZIP | **They aren't in there.** Please put `build/staging/THIRD_PARTY_LICENSES.txt` in the same ZIP |

Please remember to check the things you add yourself, too.

- **Go libraries**: the build doesn't check what their licenses ask for. Some ask you to publish your source code, for example, so please read the license before you use one.
- **Pictures, sounds and fonts**: the build doesn't collect these. Please check the terms where you got them, to see whether you may share them and whether they need a credit or a license text.

## What to tell people beforehand

A few words along with the file will help the other person open it with confidence.

An installer made by an individual usually has no signature to prove who made it, so both Windows and the Mac show a warning when it's opened. It doesn't mean that your game is broken. The computer is only saying, "I couldn't check who made this", so there's no need to panic.

There's just one thing I'd like you to know. **On some computers there's no way past the warning, and the person won't be able to play.**

| Their computer | Without a signature |
| --- | --- |
| Mac | They can open it with the steps below |
| Most Windows PCs | They can open it with the steps below |
| Windows 11 with Smart App Control on | I'm afraid it generally can't be opened |
| A computer from work or school | It may not open, depending on the administrator's settings |

When you want to reach those people as well, have a look at [signing](SIGNING.en.md).

![How to open the installer. On Windows, choose "More info" and "Run anyway". On a Mac, choose "Open Anyway" in "Privacy & Security"](images/open.en.svg)

Here's a message to send with the file. Please change the words to suit the person you're writing to.

> I made a game, and I'd be happy if you gave it a try! I made it on my own and it isn't signed, so your computer will show a warning. Please go on with these steps only if you got the file directly from me.
>
> **Windows**
> 1. Open the file.
> 2. When "Windows protected your PC" appears, choose "More info", then "Run anyway".
> 3. Follow the steps on the screen, and you're done.
>
> **Mac**
> 1. Open the .dmg, then the .pkg inside it. If a warning appears, close it for now.
> 2. Open System Settings > Privacy & Security, scroll down and choose "Open Anyway".
> 3. If it asks once more, choose to open it. Type your password, follow the steps, and you're done.
>
> If it still won't open, your computer's settings are probably blocking it. Please leave them as they are and just let me know.

- The words on the screen can differ a little between versions of the system.
- On a Mac, "Open Anyway" is only there for about an hour after someone tries to open the file. If they can't find it, ask them to open the `.pkg` once more.

### Leave the choice to them

I know how much you want them to play! Still, let's put their peace of mind first. The warning is there to protect them.

- If they say they'd rather not, let's leave it at that.
- Please don't ask anyone to turn the protection itself off. If it won't open, they could play on another computer, or on yours the next time you meet. That's fun, too.
- If you put the file where anyone can get it, choose one place, and add a line such as "Please don't open copies from anywhere else".

## Good places to put it

- **For people you know**: the file sharing or chat you always use is plenty. Email may refuse an installer as an attachment, so do watch out for that.
- **For everyone**: GitHub Releases and [itch.io](https://itch.io/) both work well. A screenshot and a line or two about the game make people more likely to try it.

Before you publish it, try to install, play and remove it once on a computer that isn't your own, if you can. Check the Windows version on Windows and the Mac version on a Mac, and you can share it with confidence.

## When you have a new version

Once people play, you're sure to find things to fix and things to add. Here's how to share a new version.

1. Raise the `version` in `app.json` (from `0.1.0` to `0.2.0`, for example).
2. Build again, and share it the same way.

All they have to do is open the new installer. It replaces the old version, and their best score stays. `upgradeCode` and `identifier` are the important values that make this work. **Once you've shared the game, please don't change them.**

## When they want to remove it

If people know how to remove it, they'll feel freer to try it.

- **Windows**: they can remove it from Settings > Apps, like any other app.
- **Mac**: ask them to open "Uninstall (name of the game).pkg" in the `.dmg`.

The record of their play stays here even after that. If they'd like to clear everything away, they can delete this folder, too.

| System | Folder |
| --- | --- |
| Windows | `%AppData%\YourGame` |
| macOS | `~/Library/Application Support/YourGame` |

## When you'd like fewer warnings

As more people play, you might like to think about signing. There will be fewer warnings, and more people can open your game. For the Mac it costs 99 USD a year, and the effect is clear. Windows takes a little more money and effort. I've put the ways and the steps together in [Signing](SIGNING.en.md), so have a look when you feel like it.

## Pages I used

The steps are based on these official pages.

- [Safely open apps on your Mac (Apple)](https://support.apple.com/en-us/102445)
- [Open a Mac app from an unknown developer (Apple)](https://support.apple.com/guide/mac-help/mh40616/mac)
- [SmartScreen reputation for Windows app developers (Microsoft)](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)
- [Smart App Control (Microsoft)](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)

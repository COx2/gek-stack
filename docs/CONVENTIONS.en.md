# How the template is laid out

[日本語](CONVENTIONS.md) | English | [简体中文](CONVENTIONS.zh-CN.md)

Here's how [template/](../template/) arranges its folders, and how it builds. I call these conventions, but please read them as "this made things easier for me". Feel free to change whatever doesn't fit.

You can make a game without knowing all of this. Just come back when you're wondering about something.

## Good to know first

If you're in a hurry, these four are enough.

1. The name, the version and the IDs are written only in `app.json`, so you never have to hunt for other places to change.
2. Only things that people write go into Git. Everything the build makes ends up in `build/` and `dist/`.
3. A build has three stages, "compile → stage → package", and each has its own output folder.
4. The rules of the game live where they can be tested without a screen.

The colors in the figures show which tool is involved: light blue for Go, orange for Ebitengine, blue for Kompou, and gray for everything else.

## The folders

```text
.
├── app.json             the name, the version and the IDs
├── main.go              starts the game, nothing more
├── go.mod / go.sum
├── internal/            the game itself
│   ├── rules/           the rules, without graphics or sound
│   ├── game/            the screen, the input, saving the best score
│   ├── sound/           makes and plays the sound effects
│   └── icon/            draws the icon
├── cmd/
│   └── build/           the build itself
├── installer/
│   ├── installer.ts     the definition of the installers
│   ├── Info.plist       details of the macOS .app (a form to fill in)
│   ├── strings/         the texts, for each language
│   └── pages/           the closing words, for each language
└── scripts/
    ├── build.sh         where a build starts (Mac)
    └── build.bat        where a build starts (Windows)
```

A build makes the two folders below. Neither goes into Git, and building again brings them back, so feel free to delete them at any time.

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

The name and the version of your game are all in this file. When you make the game your own, this is a good place to start.

![The game, the .exe, the .app, the installers and the file names in dist/ all come from app.json](images/app-json.en.svg)

| Key | What it is | Can it change after you've shared the game? |
| --- | --- | --- |
| `name` | The name people see. Other scripts work, too ([a note on that](SHARING.en.md#the-files-to-hand-over)) | Better not. The installation folder and the app would get a new name |
| `exe` | The file name: plain letters, digits, `-` and `_` | Better not. The best score would be kept in a different place |
| `version` | In the form `1.2.3` | Please raise it for every new version |
| `maker` | Your name | Yes, that's fine |
| `identifier` | The ID for the Mac. Choose one that only you use (such as `io.github.<your user name>.<your game>`) | Please don't change it |
| `upgradeCode` | The ID for Windows. Leave it empty, and the first build makes one and writes it here | Please don't change it |

When you start a new game from a copy of another game of yours, please set `upgradeCode` back to `""` and choose a new `identifier`. With the same values, the new game could be taken for a new version of the old one. It's an easy one to forget, so do keep an eye on it.

## Where a file goes

When you wonder where to put a file, try answering these from the top.

![Files that people edit go into the source folders, the output of go build into build/<GOOS>-<GOARCH>/, finished files into dist/, and everything else into build/staging/](images/where.en.svg)

- The folders in `build/` use Go's own names (`darwin-arm64`, not `macos-arm64`), because the people who see them are the ones who write the code.
- Files in `dist/` are named `<exe>-<version>-<system>-<CPU>[-<language>].<extension>`. The people who receive them see these, so they use the familiar `macos` and `windows`.
- `rsrc_windows_amd64.syso` is the exception. It gives the `.exe` its icon, and it's written next to `main.go` so that `go build` can find it. It stays out of Git, so there's no need to worry about it.

## The Go code

- `main.go` only starts the game. The game itself lives in `internal/`.
- Folders are divided by what they do. If you avoid vague names such as `util`, things are easier to find later.
- `rules` is written without Ebitengine on purpose. `go test ./...` can check rules such as "can every spike be avoided?" without opening a screen, so you can make changes with confidence.
- Packages use each other in one direction only. That makes it easier to see what a change will affect.

```text
main → game → rules
          └→ sound
main, cmd/build → icon
```

## Where scores and errors are kept

The best score is saved under `os.UserConfigDir()`, not in the installation folder, so it's still there after a new version is installed.

| System | Folder |
| --- | --- |
| Windows | `%AppData%\YourGame` |
| macOS | `~/Library/Application Support/YourGame` |

`best.txt` holds the best score, and `error.log` holds the error when the game couldn't run. Windows has nowhere to show such an error, so it's kept in a file. If someone tells you "it doesn't work", asking for their `error.log` will give you a clue.

## How a build works

```sh
scripts/build.sh            # everything
scripts/build.sh windows    # only the .msi files
scripts/build.sh macos      # only the .pkg and the .dmg
```

On Windows, use `scripts\build.bat` in the same way. All you need to have is Go and Kompou.

![The three stages: compile, stage, package](images/build-flow.en.svg)

| Stage | What happens | Output |
| --- | --- | --- |
| 1. Compile | Runs `go build` for each system and CPU | `build/<GOOS>-<GOARCH>/` |
| 2. Stage | Joins the two binaries for the Mac into one and builds the `.app`. Copies the `.exe` for Windows | `build/staging/` |
| 3. Package | Kompou makes the installers | `dist/` |

- The work is written in Go, in `cmd/build`. `build.sh` and `build.bat` only call it, so nothing has to be written twice for Windows and the Mac.
- The build looks for the license files of the libraries you use by name, and ships them with the game. If it finds none for a library, it stops and tells you. It can miss some, and it doesn't collect the licenses of pictures, sounds and fonts you add, so please check them yourself before you share the game, with the help of [Sharing your game](SHARING.en.md#pass-the-licenses-along-too).
- The icon is drawn again from the code in `internal/icon` every time. Change the code, and the next build has your new icon.
- On a Mac, the build gives the `.app` a simple signature that belongs to nobody (an ad hoc signature). A build on Windows leaves it out, and that's fine.
- To sign with a certificate, set the environment variables `SIGNING_MACOS` and `SIGNING_WINDOWS` to your settings files. The steps are in [Signing](SIGNING.en.md).

## When you want to change something

I hope this helps you find the right place.

| You'd like to | Where to look |
| --- | --- |
| Change the icon | `at` in `internal/icon/icon.go` |
| Add a sound | `internal/sound/sound.go` |
| Use a picture file | Put it next to the package that uses it, and load it with `//go:embed` |
| Change the descriptions | `installer/strings/` and `installer/pages/` |
| Put a picture in the installer | `ui` and `macos` in `installer/installer.ts` |
| Rename the module | `go.mod`, and the imports that start with `yourgame/` |

The module name `yourgame` is never shown to players. If it doesn't bother you, it's fine to leave it.

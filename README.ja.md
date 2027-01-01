# GEK Stack

**作って、渡して、遊んでもらう。**

[English](README.md) | 日本語 | [简体中文](README.zh-CN.md)

![GEK Stack。作って、渡して、遊んでもらう。Go で書き、Ebitengine で動かし、Kompou で Windows の .msi と Mac の .pkg、.dmg にする](docs/images/gek.ja.svg)

日曜日に書いた小さなゲームを、Windows の友だちにも、Mac の友だちにも遊んでもらう。そんな楽しみを、だれでも気軽に味わえたらいいなと思って、道具と作り方をひとまとめにしました。それが GEK Stack です。

Go で書いて、Ebitengine で動かして、Kompou でインストーラーにします。

## Quick start

まずは、インストーラーができるところまで体験してみましょう。下のコマンドをコピーして、貼り付けるだけで大丈夫です。

### Mac（Homebrew があるとき）

[Homebrew](https://brew.sh/ja/) をお使いなら、ターミナルにこのまま貼り付けてください。

```sh
brew install go
brew install --cask cocotone/tap/kompou

git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
scripts/build.sh
open dist
```

### Mac（Homebrew がないとき）

Homebrew がなくても大丈夫です。Kompou と Go を、それぞれの公式の配布元から直接入れます。

```sh
curl -fsSL https://raw.githubusercontent.com/cocotone/kompou/main/install.sh | sh
curl -fL -o /tmp/go.pkg "https://go.dev/dl/go1.27.5.darwin-$(uname -m | sed s/x86_64/amd64/).pkg"
sudo installer -pkg /tmp/go.pkg -target /
```

最後にパスワードを聞かれたら、Mac にログインするときのパスワードを入れてください。入力した文字は画面に出ませんが、ちゃんと届いています。

終わったら、**ターミナルを開き直してから**、続きを貼り付けてください。

```sh
curl -fsSL https://github.com/COx2/gek-stack/archive/refs/heads/main.tar.gz | tar xz
cp -R gek-stack-main/template my-game
cd my-game
scripts/build.sh
open dist
```

### Windows（winget があるとき）

PowerShell でも、コマンド プロンプトでも、お好きなほうを開いてください。貼り付ける内容は同じです。まずは道具をそろえます。

```bat
winget install -e --source winget --id GoLang.Go
winget install -e --source winget --id Git.Git
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
```

終わったら、**ウィンドウを開き直してから**、続きを貼り付けてください。

```bat
git clone https://github.com/COx2/gek-stack
xcopy /E /I gek-stack\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### Windows（winget がないとき）

「winget が見つからない」という内容のメッセージが出ても大丈夫です。Kompou と Go を、それぞれの公式の配布元から直接入れます。こちらも、PowerShell とコマンド プロンプトのどちらでも使えます。

```bat
powershell -c "irm https://raw.githubusercontent.com/cocotone/kompou/main/install.ps1 | iex"
curl.exe -fLo go.msi https://go.dev/dl/go1.27.5.windows-amd64.msi
msiexec /i go.msi /passive
```

「変更を加えることを許可しますか？」と聞かれたら、内容を確かめて「はい」を選んでください。Go のインストール画面が閉じたら、**ウィンドウを開き直してから**、続きを貼り付けてください。Git を入れる必要はありません。

```bat
curl.exe -fLo gek-stack.zip https://github.com/COx2/gek-stack/archive/refs/heads/main.zip
tar -xf gek-stack.zip
xcopy /E /I gek-stack-main\template my-game
cd my-game
scripts\build.bat
explorer dist
```

### できあがり

開いたフォルダに、Windows 用と Mac 用のインストーラーが並んでいます。Windows でも Mac でも、お持ちのパソコン 1 台で両方作れます。

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

中に入っているのは、ボタン 1 つで遊ぶ小さなゲームです。自分のパソコンに合うものを開いて、遊んでみてください。

![テンプレートのゲーム。白い輪の上を走り、赤いトゲをよけて黄色い星を集める](docs/images/yourgame.png)

- はじめてのビルドでは、ライブラリをダウンロードするので少し時間がかかります。
- Ebitengine を入れる作業は要りません。Go が自動で用意してくれます。
- うまく入らないときは、[Go](https://go.dev/dl/) 1.27.5 以降、[Kompou](https://cocotone.github.io/kompou/) 1.4.3 以降、[Git](https://git-scm.com/) を、それぞれのページから入れてください。

ここまでできたら、あとは中身を自分のゲームに変えていくだけです。

## 1. 作る

`my-game` フォルダでこのコマンドを実行すると、インストーラーを作らずに、すぐゲームを動かせます。

```sh
go run .
```

Mac で「developer tools」が見つからないという内容のメッセージが出たら、次のように実行してみてください。Apple の開発ツールを入れなくても動きます。

```sh
CGO_ENABLED=0 go run .
```

絵も音もアイコンも、短いコードでできています。色を変えてみる、トゲを増やしてみる、まるごと別のゲームにしてしまう。どこから触ってもかまいませんので、気になったところから自由に書き換えてみてください。

## 2. 渡す

`app.json` を開いて、ゲームの名前（`name`）、自分の名前（`maker`）、自分だけの ID（`identifier`）を書いてみましょう。それぞれの書き方は [作り方の約束](docs/CONVENTIONS.ja.md#appjson) で紹介しています。

書けたら、もう一度ビルドするだけです。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

## 3. 遊んでもらう

Windows の人には `.msi` を、Mac の人には `.dmg` を送ってあげてください。

個人が作ったインストーラーを開くと、たいてい「確認できない開発元」という内容の警告が出ます。ゲームに問題があるわけではないのですが、何も知らずに見ると、ちょっと不安になってしまいますよね。先にひとこと伝えておくと、受け取った人も安心できると思います。そのまま送れる案内文を [渡し方](docs/SHARING.ja.md) に用意しましたので、よかったら使ってください。

パソコンの設定によっては、署名のないインストーラーをどうしても開けない人もいます。その人にも届けたくなったら、[署名](docs/SIGNING.ja.md) を読んでみてください。費用がかかるものなので、始めるときに用意しておかなくても大丈夫です。

もうひとつ、大切なことがあります。ゲームには Go や Ebitengine などのソフトウェアが入っていて、**そのライセンスを守るのは、ゲームを配るあなたです。** 友だち 1 人に渡すときも同じです。ビルドは、見つけたライセンス文を集めてインストーラーに入れますが、それで十分とは限りません。配る前に [ライセンスも一緒に渡しましょう](docs/SHARING.ja.md#ライセンスも一緒に渡しましょう) を読んで、それぞれの原文を確かめてください。

## 3 つの道具と、2 つの原則

| 道具 | 受け持つこと |
| --- | --- |
| [**G**o](https://go.dev/) | 書いて、両方の OS 用にビルドする |
| [**E**bitengine](https://ebitengine.org/) | 描いて、鳴らして、動かす |
| [**K**ompou](https://cocotone.github.io/kompou/) | インストーラーにして、届ける |

- **Code-made assets**: 素材も、コードで作る。
- **One-command build**: ビルドは、コマンド 1 つ。

どれも決まりではなく、「こうすると楽でしたよ」というおすすめです。合わないところがあれば、遠慮なく取り替えてください。

もう少し知りたくなったら、こちらもどうぞ。

- [考え方](docs/PRINCIPLES.ja.md): この 3 つを選んだ理由と、ほかの道具が向いているときのこと
- [作り方の約束](docs/CONVENTIONS.ja.md): フォルダの分け方と、ビルドの流れ
- [渡し方](docs/SHARING.ja.md): 守りたいライセンスと、先にお伝えしておくこと、受け取った人の開き方
- [署名](docs/SIGNING.ja.md): もっと多くの人に開いてもらう方法と、その費用

## 対応する OS

今は Windows と macOS に対応しています。次は Linux を予定していますので、楽しみにしていてください。Web とスマートフォンには対応していません。ごめんなさい。

## この場所について

個人の趣味のプロジェクトです。お返事が遅くなったり、ご要望に応えられなかったりすることもありますが、気長にお付き合いいただけると助かります。GEK Stack で何か作ったら、どんなに小さなものでも、Issue で教えてもらえるととてもうれしいです。

Kompou は、私が事業として手がけているツールです。MIT ライセンスのオープンソースで、どなたでも無料で使えます。GEK Stack は、それを自分の趣味で思いきり使って遊ぶために始めました。

## ライセンス

- [template/](template/) は [0BSD](template/LICENSE) です。コピーして作ったゲームに、GEK Stack の名前や著作権表示を残す必要はありません。コピーした `LICENSE` は、消すか、自分のものに差し替えておきましょう。
- それ以外の文書と図は [MIT](LICENSE) です。
- あなたのゲームに入る Go や Ebitengine などには、それぞれのライセンスがあります。配る前に確かめたいことを、[渡し方](docs/SHARING.ja.md#ライセンスも一緒に渡しましょう) にまとめました（法律的な助言ではありません）。

# GEK Stack

**作って、渡して、遊んでもらう。**

日本語 | [English](README.en.md) | [简体中文](README.zh-CN.md)

![GEK Stack。作って、渡して、遊んでもらう。Go で書き、Ebitengine で動かし、Kompou で Windows の .msi と Mac の .pkg、.dmg にする](docs/images/gek.svg)

日曜日に書いた小さなゲームを、Windows の友だちにも、Mac の友だちにも遊んでもらう。そんな楽しみを、だれでも気軽に味わえたらいいなと思って、道具と作り方をひとまとめにしました。それが GEK Stack です。

Go で書いて、Ebitengine で動かして、Kompou でインストーラーにします。はじめての方も、ここから順番に進めていけば大丈夫です。

## 1. 作る

[Go](https://go.dev/dl/) 1.27.5 以降を入れて、[template/](template/) フォルダを好きな名前でコピーしてみましょう。

```sh
git clone https://github.com/COx2/gek-stack
cp -R gek-stack/template my-game
cd my-game
go run .
```

Windows では、エクスプローラーで `template` をコピーしても大丈夫です。

ボタン 1 つで遊ぶ、小さなゲームが動きだします。まずは少し遊んでみてください。

![テンプレートのゲーム。白い輪の上を走り、赤いトゲをよけて黄色い星を集める](docs/images/yourgame.png)

絵も音もアイコンも、短いコードでできています。色を変えてみる、トゲを増やしてみる、まるごと別のゲームにしてしまう。どこから触ってもかまいませんので、気になったところから自由に書き換えてみてください。

## 2. 渡す

[Kompou](https://cocotone.github.io/kompou/) 1.4.3 以降を入れて、`app.json` にゲームの名前と自分の名前を書いてみましょう。あとはコマンドを 1 つ実行するだけです。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

`dist/` に、Windows 用と Mac 用のインストーラーがそろいます。Windows でも Mac でも、お持ちのパソコン 1 台あれば両方作れます。

```text
dist/
├── YourGame-0.1.0-windows-x64-ja.msi
├── YourGame-0.1.0-windows-x64-en.msi
├── YourGame-0.1.0-macos-universal.dmg
├── YourGame-0.1.0-macos-universal.pkg
└── Uninstall YourGame-0.1.0-macos-universal.pkg
```

## 3. 遊んでもらう

Windows の人には `.msi` を、Mac の人には `.dmg` を送ってあげてください。

個人が作ったインストーラーを開くと、たいてい「確認できない開発元」という内容の警告が出ます。ゲームに問題があるわけではないのですが、何も知らずに見ると、ちょっと不安になってしまいますよね。先にひとこと伝えておくと、受け取った人も安心できると思います。そのまま送れる案内文を [渡し方](docs/SHARING.md) に用意しましたので、よかったら使ってください。

パソコンの設定によっては、署名のないインストーラーをどうしても開けない人もいます。その人にも届けたくなったら、[署名](docs/SIGNING.md) を読んでみてください。費用がかかるものなので、始めるときに用意しておかなくても大丈夫です。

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

- [考え方](docs/PRINCIPLES.md): この 3 つを選んだ理由と、ほかの道具が向いているときのこと
- [作り方の約束](docs/CONVENTIONS.md): フォルダの分け方と、ビルドの流れ
- [渡し方](docs/SHARING.md): 先にお伝えしておくことと、受け取った人の開き方
- [署名](docs/SIGNING.md): もっと多くの人に開いてもらう方法と、その費用

## 対応する OS

今は Windows と macOS に対応しています。次は Linux を予定していますので、楽しみにしていてください。Web とスマートフォンには対応していません。ごめんなさい。

## この場所について

個人の趣味のプロジェクトです。お返事が遅くなったり、ご要望に応えられなかったりすることもありますが、気長にお付き合いいただけると助かります。GEK Stack で何か作ったら、どんなに小さなものでも、Issue で教えてもらえるととてもうれしいです。

Kompou は、私が事業として手がけているツールです。MIT ライセンスのオープンソースで、どなたでも無料で使えます。GEK Stack は、それを自分の趣味で思いきり使って遊ぶために始めました。

## ライセンス

- [template/](template/) は [0BSD](template/LICENSE) です。コピーして作ったゲームに、GEK Stack の名前や著作権表示を残す必要はありません。コピーした `LICENSE` は、消すか、自分のものに差し替えておきましょう。
- それ以外の文書と図は [MIT](LICENSE) です。

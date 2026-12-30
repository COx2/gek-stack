# 作り方の約束

[template/](../template/) が従っている、フォルダの分け方とビルドの流れです。「こうすると楽だった」という提案なので、合わないところは変えてください。

## 要点

1. 名前、バージョン、ID は `app.json` だけに書きます。
2. Git に入れるのは、人が書いたものだけです。ビルドで作られるものは `build/` と `dist/` に集めます。
3. ビルドは「コンパイル → ステージング → パッケージ」の 3 段階で、段階ごとに出力先を分けます。
4. ゲームのルールは、画面なしでテストできる場所に置きます。

図の色は、どの道具が関わるかを表します。水色は Go、橙は Ebitengine、青は Kompou、灰色はそれ以外です。

## フォルダの構成

```text
.
├── app.json             名前、バージョン、ID
├── main.go              起動処理だけを書く
├── go.mod / go.sum
├── internal/            ゲーム本体
│   ├── rules/           ルール。描画も音も使わない
│   ├── game/            画面、入力、記録の保存
│   ├── sound/           効果音を作って鳴らす
│   └── icon/            アイコンを描く
├── cmd/
│   └── build/           ビルドの本体
├── installer/
│   ├── installer.ts     インストーラーの定義
│   ├── Info.plist       macOS の .app の情報（ひな形）
│   ├── strings/         文言（言語ごと）
│   └── pages/           案内文（言語ごと）
└── scripts/
    ├── build.sh         ビルドの入口（Mac）
    └── build.bat        ビルドの入口（Windows）
```

ビルドすると、次の 2 つができます。どちらも Git では無視し、いつ消してもかまいません。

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

![app.json の内容を、ゲーム、.exe、.app、インストーラー、dist/ のファイル名で使う](images/app-json.svg)

| 項目 | 内容 | 配ったあとに変えてよいか |
| --- | --- | --- |
| `name` | 画面に出る名前。日本語も使える（[注意](SHARING.md#どのファイルを渡すか)） | 避ける。インストール先のフォルダやアプリの名前も変わる |
| `exe` | ファイル名。半角の英数字、`-`、`_` | 避ける。記録の保存先が変わる |
| `version` | `1.2.3` の形 | 新しい版を渡すたびに上げる |
| `maker` | 作者名 | よい |
| `identifier` | Mac 用の ID。自分だけが使う文字列にする（例: `io.github.<ユーザー名>.<ゲーム名>`） | 変えない |
| `upgradeCode` | Windows 用の ID。空にしておくと、最初のビルドが作って書き込む | 変えない |

自分の別のゲームをコピーして新しいゲームを始めるときは、`upgradeCode` を `""` に戻し、`identifier` も変えます。同じ値のままだと、新しいゲームが、前のゲームの新しい版として扱われるおそれがあります。

## 置き場所の決め方

![人が編集するならソース側、go build の出力なら build/<GOOS>-<GOARCH>/、渡す完成品なら dist/、そのほかは build/staging/](images/where.svg)

- `build/` の下は Go の値で分けます（`macos-arm64` ではなく `darwin-arm64`）。開発する人が見る名前だからです。
- `dist/` のファイル名は `<exe>-<バージョン>-<OS>-<CPU>[-<言語>].<拡張子>` とします。受け取る人が見る名前なので、`macos`、`windows` と書きます。
- 例外は `rsrc_windows_amd64.syso` です。`.exe` にアイコンを入れるためのファイルで、`go build` が読めるように直下へ出力し、Git では無視します。

## Go のコード

- `main.go` には起動処理だけを書き、ゲームの中身は `internal/` に置きます。
- フォルダは役割で分けます。`util` のような、中身のわからない名前は使いません。
- `rules` は Ebitengine を使いません。`go test ./...` で、画面を開かずに「必ずよけられるか」のようなルールを確かめられます。
- 使う向きは一方向にします。

```text
main → game → rules
          └→ sound
main、cmd/build → icon
```

## 記録とエラー

インストール先には書き込まず、`os.UserConfigDir()` の下に保存します。

| OS | 保存先 |
| --- | --- |
| Windows | `%AppData%\YourGame` |
| macOS | `~/Library/Application Support/YourGame` |

`best.txt` が最高点、`error.log` が動かなかったときのエラーです。Windows ではエラーを表示する場所がないので、ファイルに残します。

## ビルドの流れ

```sh
scripts/build.sh            # すべて
scripts/build.sh windows    # .msi だけ
scripts/build.sh macos      # .pkg と .dmg だけ
```

Windows では、同じ引数で `scripts\build.bat` を使います。必要なのは Go と Kompou だけです。

![コンパイル、ステージング、パッケージの 3 段階](images/build-flow.svg)

| 段階 | すること | 出力先 |
| --- | --- | --- |
| 1. コンパイル | OS と CPU の組み合わせごとに `go build` を実行する | `build/<GOOS>-<GOARCH>/` |
| 2. ステージング | Mac 用の 2 つのバイナリを 1 つにまとめ、`.app` に組み立てる。Windows 用の `.exe` をコピーする | `build/staging/` |
| 3. パッケージ | Kompou がインストーラーを作る | `dist/` |

- 処理は `cmd/build` に Go で書きます。`build.sh` と `build.bat` は、それを呼ぶだけです。
- 使ったライブラリのライセンス文を自動で集め、ゲームと一緒に入れます。見つからないライブラリがあれば、ビルドは止まります。
- アイコンも、ビルドのたびに `internal/icon` のコードから作ります。
- Mac でビルドすると、`.app` に「だれの署名でもない」簡易な署名（ad-hoc 署名）が付きます。Windows でビルドしたときは、これを省きます。
- 証明書で署名するときは、環境変数 `SIGNING_MACOS` と `SIGNING_WINDOWS` に設定ファイルを指定します。手順は [署名](SIGNING.md) にあります。

## よくある変更

| したいこと | 変える場所 |
| --- | --- |
| アイコンを変える | `internal/icon/icon.go` の `at` |
| 音を足す | `internal/sound/sound.go` |
| 画像ファイルを使う | 使うパッケージの隣に置き、`//go:embed` で読み込む |
| 説明文を変える | `installer/strings/`、`installer/pages/` |
| インストーラーの画面に絵を入れる | `installer/installer.ts` の `ui` と `macos` |
| モジュール名を変える | `go.mod` と、`yourgame/` で始まる import |

モジュール名の `yourgame` は、遊ぶ人には見えません。気にならなければ、そのままで大丈夫です。

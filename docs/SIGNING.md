# 署名

日本語 | [English](SIGNING.en.md) | [简体中文](SIGNING.zh-CN.md)

署名は、「だれが作ったファイルか」と「途中で書き換えられていないこと」を、OS が確かめられるようにする印です。言葉はむずかしそうですが、宅配便の差出人欄のようなものだと思ってもらえれば大丈夫です。

**署名がなくても渡せます。ただし、開けない人もいます。** 費用のかかるものなので、友だちに配り始めるときは、なくても大丈夫です。「遊べなかった」という人が出てきたら、ここに戻ってきてください。

## 署名がないときに起こること

| 相手のパソコン | 署名がないとき |
| --- | --- |
| Mac | 警告が出ますが、「システム設定」の「プライバシーとセキュリティ」から開けます |
| 普通の Windows | 警告が出ますが、「詳細情報」→「実行」で開けます |
| 「スマート アプリ コントロール」が有効な Windows 11 | 残念ながら、原則としてブロックされ、遊べません |
| 会社や学校のパソコン | 管理者の設定によっては、開けないことがあります |

## 選べる方法と費用

日本に住む個人が使えるかどうかを含めて、2026 年 12 月に調べてまとめました。費用や条件は変わることがありますので、申し込む前に、公式のページでも確かめてみてください。

| OS | 方法 | 費用の目安 | 個人で使えるか |
| --- | --- | --- | --- |
| Mac | Apple Developer Program | 年 99 米ドル | 使えます |
| Windows | 認証局の証明書（OV など） | 年 150〜300 米ドル | 認証局によって違います。申し込む前に確かめておくと安心です |
| Windows | Microsoft の Artifact Signing | 月 9.99 米ドルから | 今のところ、米国とカナダに住む人だけです。日本では法人だけが使えます |
| Windows | Microsoft Store で配る | 署名は無料 | 使えます。ただし MSIX 形式が必要です。GEK Stack が作る `.msi` を出すには、自分で署名しておく必要があります |

署名すると、次のようなよいことがあります。

- **Mac**: 署名して Apple の公証を受けると、「開発元を確認できない」という警告が出なくなります。受け取った人は、ずっと気軽に開けるようになります。
- **Windows**: 作者名が表示され、「スマート アプリ コントロール」が有効なパソコンでも動きます。「Windows によって PC が保護されました」に似た警告は、使う人が増えるまで出ることがあります。

どちらから始めるか迷ったら、効果がはっきりしている Mac からがおすすめです。

ひとつだけ、気をつけてほしいことがあります。個人で証明書を取ると、作者名として**本名が表示されます**。ハンドルネームで活動している方は、申し込む前に、それでもよいかどうかをゆっくり考えてみてください。

## はじめる前の準備

署名の設定は OS ごとに別のファイルです。`app.json` と同じ場所に `signing/` フォルダを作り、設定と証明書をまとめて入れておきましょう。テンプレートでは、このフォルダが Git に入らないようにしてありますので、うっかり公開してしまう心配を減らせます。

```text
signing/
├── macos.json
└── windows.json
```

設定ファイルには、パスワードを書かなくて大丈夫です。必要なときは環境変数の**名前**だけを書いて、パスワードそのものは環境変数に入れておきます。

## Mac 用に署名するときは

Mac で作業する場合の手順です。Xcode を使いますので、先に入れておいてください。手順は多めですが、1 から 5 までは最初の 1 回だけで済みます。

1. [Apple Developer Program](https://developer.apple.com/jp/programs/) に登録します。審査に時間がかかることもあるので、余裕をもって進めてください。
2. Xcode の設定のアカウント画面で、**Developer ID Application** と **Developer ID Installer** の 2 つの証明書を作ります。前のほうはゲームに、後ろのほうはインストーラーに使います。
3. 証明書の名前を確かめておきます。

   ```sh
   security find-identity -v
   ```

4. 公証に使うログイン情報を保存します。パスワードを聞かれたら、Apple Account の「アプリ用パスワード」を入れます。

   ```sh
   xcrun notarytool store-credentials gek-notary --apple-id <メールアドレス> --team-id <チーム ID>
   ```

5. `signing/macos.json` を作ります。`identity` は、手順 3 で出た名前に書き換えてください。

   ```json
   {
     "signer": "apple",
     "developerIdApplication": { "type": "keychain", "identity": "Developer ID Application: Your Name (TEAMID1234)" },
     "developerIdInstaller": { "type": "keychain", "identity": "Developer ID Installer: Your Name (TEAMID1234)" },
     "notarization": { "keychainProfile": "gek-notary" }
   }
   ```

6. いよいよビルドです。Apple からの返事を待つので、いつもより時間がかかります。お茶でも飲みながら待っていてください。

   ```sh
   SIGNING_MACOS=signing/macos.json scripts/build.sh macos
   ```

7. 最後に結果を確かめます。`accepted` と `Notarized Developer ID` が出れば成功です。おつかれさまでした。

   ```sh
   spctl --assess --type open --context context:primary-signature -vv dist/YourGame-0.1.0-macos-universal.dmg
   ```

Windows で Mac 用に署名することもできます。その場合は、`apple` の代わりに `rcodesign` という道具を使います。くわしい書き方は、[Kompou の文書](https://github.com/cocotone/kompou/blob/main/docs/signing.md)にあります。

## Windows 用に署名するときは

証明書の鍵は、専用の USB トークンか、認証局のクラウドに保管されます。どちらになるかで手順が変わりますので、当てはまるほうを読んでください。

### USB トークンの場合

Windows で作業します。トークンのドライバーと、`signtool` を含む Windows SDK を、先に入れておいてください。

1. PowerShell で、証明書の拇印（Thumbprint）を確かめます。証明書を見分けるための番号のことです。

   ```powershell
   Get-ChildItem Cert:\CurrentUser\My
   ```

2. `signing\windows.json` を作ります。`urls` は、証明書を買った認証局のタイムスタンプサーバーに書き換えてください。

   ```json
   {
     "signer": "signtool",
     "keystore": { "type": "certStore", "thumbprint": "0123456789ABCDEF0123456789ABCDEF01234567" },
     "timestamp": { "urls": ["http://timestamp.digicert.com"] }
   }
   ```

3. 準備ができたら、コマンド プロンプトでビルドします。

   ```bat
   set SIGNING_WINDOWS=signing\windows.json
   scripts\build.bat windows
   ```

4. PowerShell で結果を確かめます。`Status` が `Valid` なら成功です。おつかれさまでした。

   ```powershell
   Get-AuthenticodeSignature dist\*.msi
   ```

### 認証局のクラウドの場合

`jsign` という道具を使うと、Mac からでも署名できます。設定は認証局ごとに違いますので、[Kompou の文書](https://github.com/cocotone/kompou/blob/main/docs/signing.md)の例を参考にしてみてください。

## 両方に署名したいときは

両方の設定ができたら、同時に指定できます。片方だけでもかまいません。その場合、もう片方は署名なしで作られます。

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## 大切にしてほしいこと

証明書は、いわば自分の印鑑です。次の 3 つだけは、大切にしてください。

- 証明書、鍵、パスワードは、Git に入れず、だれにも渡さないでください。もし漏れてしまったら、あわてず、すぐに発行元へ連絡して無効にしてもらいましょう。
- 署名したあとのファイルは、書き換えないでください。署名が無効になってしまいます。
- 署名した版も、渡す前にほかのパソコンで一度開いてみると安心です。

## 参考にしたページ

- [Apple Developer Program への登録（Apple、英語）](https://developer.apple.com/support/enrollment/)
- [Windows のコード署名の選択肢（Microsoft、英語）](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
- [Artifact Signing を使える地域（Microsoft、英語）](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)
- [SmartScreen の評判（Microsoft）](https://learn.microsoft.com/ja-jp/windows/apps/package-and-deploy/smartscreen-reputation)
- [スマート アプリ コントロール（Microsoft）](https://learn.microsoft.com/ja-jp/windows/apps/develop/smart-app-control/overview)

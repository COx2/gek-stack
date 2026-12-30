# 署名

署名は、「だれが作ったファイルか」と「途中で書き換えられていないこと」を、OS が確かめられるようにする印です。

**署名がなくても渡せます。ただし、開けない人もいます。** 友だちに配り始める段階では、なくてもかまいません。遊べない人が出てきたら、ここを読んでください。

## 署名がないとどうなるか

| 相手のパソコン | 署名がないとき |
| --- | --- |
| Mac | 警告が出る。「システム設定」の「プライバシーとセキュリティ」から開ける |
| 普通の Windows | 警告が出る。「詳細情報」→「実行」で開ける |
| 「スマート アプリ コントロール」が有効な Windows 11 | 原則としてブロックされ、遊べない |
| 会社や学校のパソコン | 管理者の設定によっては、開けない |

## どんな方法があるか

日本に住む個人が使えるかどうかを含めて、2026 年 12 月に調べた内容です。費用や条件は変わるので、申し込む前に公式のページで確かめてください。

| OS | 方法 | 費用の目安 | 個人で使えるか |
| --- | --- | --- | --- |
| Mac | Apple Developer Program | 年 99 米ドル | 使える |
| Windows | 認証局の証明書（OV など） | 年 150〜300 米ドル | 認証局による。申し込む前に確かめる |
| Windows | Microsoft の Artifact Signing | 月 9.99 米ドルから | 米国とカナダに住む人だけ。日本は法人のみ |
| Windows | Microsoft Store で配る | 署名は無料 | 使える。ただし MSIX 形式が必要で、GEK Stack の `.msi` には自分で署名しなければならない |

それぞれの効果は次のとおりです。

- **Mac**: 署名して Apple の公証を受けると、「開発元を確認できない」という警告が出なくなります。
- **Windows**: 作者名が表示され、「スマート アプリ コントロール」が有効なパソコンでも動きます。「Windows によって PC が保護されました」に似た警告は、使う人が増えるまで出ることがあります。

お金をかけるなら、効果がはっきりしている Mac から始めるのがおすすめです。

個人で証明書を取ると、作者名として**本名が表示されます**。ハンドルネームで活動している人は、申し込む前に考えておいてください。

## 準備

署名の設定は OS ごとに別のファイルです。`app.json` と同じ場所に `signing/` フォルダを作り、設定と証明書をまとめて入れます。テンプレートの `.gitignore` は、このフォルダを Git から外しています。

```text
signing/
├── macos.json
└── windows.json
```

設定ファイルにパスワードは書きません。環境変数の**名前**を書き、パスワードは環境変数に入れます。

## Mac 用に署名する

Mac で作業する場合の手順です。Xcode を使います。

1. [Apple Developer Program](https://developer.apple.com/jp/programs/) に登録します。
2. Xcode の設定のアカウント画面で、**Developer ID Application** と **Developer ID Installer** の 2 つの証明書を作ります。前者はゲーム、後者はインストーラーに使います。
3. 証明書の名前を確かめます。

   ```sh
   security find-identity -v
   ```

4. 公証に使うログイン情報を保存します。パスワードを聞かれたら、Apple Account の「アプリ用パスワード」を入れます。

   ```sh
   xcrun notarytool store-credentials gek-notary --apple-id <メールアドレス> --team-id <チーム ID>
   ```

5. `signing/macos.json` を作ります。`identity` は、手順 3 で出た名前にします。

   ```json
   {
     "signer": "apple",
     "developerIdApplication": { "type": "keychain", "identity": "Developer ID Application: Your Name (TEAMID1234)" },
     "developerIdInstaller": { "type": "keychain", "identity": "Developer ID Installer: Your Name (TEAMID1234)" },
     "notarization": { "keychainProfile": "gek-notary" }
   }
   ```

6. ビルドします。Apple の返事を待つので、いつもより時間がかかります。

   ```sh
   SIGNING_MACOS=signing/macos.json scripts/build.sh macos
   ```

7. 結果を確かめます。`accepted` と `Notarized Developer ID` が出れば成功です。

   ```sh
   spctl --assess --type open --context context:primary-signature -vv dist/YourGame-0.1.0-macos-universal.dmg
   ```

Windows で Mac 用に署名することもできます。その場合は、`apple` の代わりに `rcodesign` という道具を使います。書き方は [Kompou の文書](https://github.com/cocotone/kompou/blob/main/docs/signing.md)にあります。

## Windows 用に署名する

証明書の鍵は、専用の USB トークンか、認証局のクラウドに保管されます。どちらかで手順が変わります。

### USB トークンの場合

Windows で作業します。トークンのドライバーと、`signtool` を含む Windows SDK を入れておきます。

1. PowerShell で、証明書の拇印（Thumbprint）を確かめます。

   ```powershell
   Get-ChildItem Cert:\CurrentUser\My
   ```

2. `signing\windows.json` を作ります。`urls` は、証明書を買った認証局のタイムスタンプサーバーにします。

   ```json
   {
     "signer": "signtool",
     "keystore": { "type": "certStore", "thumbprint": "0123456789ABCDEF0123456789ABCDEF01234567" },
     "timestamp": { "urls": ["http://timestamp.digicert.com"] }
   }
   ```

3. コマンド プロンプトでビルドします。

   ```bat
   set SIGNING_WINDOWS=signing\windows.json
   scripts\build.bat windows
   ```

4. PowerShell で結果を確かめます。`Status` が `Valid` なら成功です。

   ```powershell
   Get-AuthenticodeSignature dist\*.msi
   ```

### 認証局のクラウドの場合

`jsign` という道具を使うと、Mac からでも署名できます。設定は認証局ごとに違うので、[Kompou の文書](https://github.com/cocotone/kompou/blob/main/docs/signing.md)の例を見てください。

## 両方に署名する

2 つを同時に指定できます。片方だけ指定すると、もう片方は署名なしで作られます。

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## 守ること

- 証明書、鍵、パスワードは、Git に入れず、だれにも渡しません。もし漏れたら、すぐに発行元へ連絡して無効にしてもらいます。
- 署名したあとのファイルは書き換えません。署名が無効になります。
- 署名した版も、渡す前にほかのパソコンで一度開いてみます。

## 参考

- [Apple Developer Program への登録（Apple、英語）](https://developer.apple.com/support/enrollment/)
- [Windows のコード署名の選択肢（Microsoft、英語）](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
- [Artifact Signing を使える地域（Microsoft、英語）](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)
- [SmartScreen の評判（Microsoft）](https://learn.microsoft.com/ja-jp/windows/apps/package-and-deploy/smartscreen-reputation)
- [スマート アプリ コントロール（Microsoft）](https://learn.microsoft.com/ja-jp/windows/apps/develop/smart-app-control/overview)

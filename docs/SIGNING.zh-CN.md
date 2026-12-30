# 签名

[日本語](SIGNING.md) | [English](SIGNING.en.md) | 简体中文

签名是一种标记，让系统可以确认“文件是谁做的”，以及“中途有没有被改过”。听起来有点难，不过把它想成快递上的寄件人姓名就可以了。

**没有签名也可以分享。只是，会有人打不开。** 签名需要花钱，所以刚开始和朋友分享时，没有也没关系。等到有人说“我玩不了”的时候，再回到这里来看看吧。

## 没有签名时会发生什么

| 对方的电脑 | 没有签名时 |
| --- | --- |
| Mac | 会出现警告，但可以在“系统设置”的“隐私与安全性”中打开 |
| 一般的 Windows | 会出现警告，但可以通过“更多信息”→“仍要运行”打开 |
| 启用了“智能应用控制”的 Windows 11 | 很遗憾，原则上会被阻止，玩不了 |
| 公司或学校的电脑 | 根据管理员的设置，可能无法打开 |

## 可以选择的方法和费用

这是我在 2026 年 12 月查到的内容。费用和条件可能会变，也可能因居住地而不同，申请之前请再看一下官方页面。

| 系统 | 方法 | 大致费用 | 个人能用吗 |
| --- | --- | --- | --- |
| Mac | Apple Developer Program | 每年 99 美元 | 可以 |
| Windows | 证书颁发机构的证书（OV 等） | 每年 150～300 美元 | 各机构不同，申请之前先问清楚会比较放心 |
| Windows | 微软的 Artifact Signing | 每月 9.99 美元起 | 目前只限住在美国和加拿大的人。组织可以使用的国家更多一些 |
| Windows | 通过 Microsoft Store 分发 | 签名免费 | 可以，但需要 MSIX 格式。如果要上架 GEK Stack 做出的 `.msi`，需要先自己签名 |

签名之后，会有这些好处。

- **Mac**：签名并通过 Apple 的公证之后，就不会再出现“无法确认开发者”的警告，对方打开时会轻松很多。
- **Windows**：会显示作者名，在启用了“智能应用控制”的电脑上也能运行。类似“Windows 已保护你的电脑”的警告，在使用的人变多之前仍可能出现。

如果不知道从哪边开始，推荐先从效果明确的 Mac 开始。

有一件事请留意。以个人身份取得证书时，**会显示你的真实姓名**作为作者。如果你平时用网名活动，申请之前请慢慢想一想，自己是否能接受。

## 开始之前的准备

每个系统的签名设置是各自独立的文件。在 `app.json` 所在的位置建一个 `signing/` 文件夹，把设置和证书放在一起吧。模板已经设置好，不会把这个文件夹放进 Git，这样就不容易一不小心公开出去。

```text
signing/
├── macos.json
└── windows.json
```

设置文件里不需要写密码。需要的时候，只写环境变量的**名称**，密码本身放在环境变量里。

## 为 Mac 签名

这是在 Mac 上操作时的步骤。会用到 Xcode，请先安装好。步骤看起来有点多，不过第 1 到第 5 步只需要做一次。

1. 加入 [Apple Developer Program](https://developer.apple.com/cn/programs/)。审核可能需要一些时间，请留出余裕。
2. 在 Xcode 设置的账户页面里，创建 **Developer ID Application** 和 **Developer ID Installer** 两个证书。前一个用于游戏，后一个用于安装包。
3. 确认一下证书的名称。

   ```sh
   security find-identity -v
   ```

4. 保存公证时使用的登录信息。要求输入密码时，请输入 Apple 账户的“App 专用密码”。

   ```sh
   xcrun notarytool store-credentials gek-notary --apple-id <邮箱地址> --team-id <团队 ID>
   ```

5. 创建 `signing/macos.json`。请把 `identity` 换成第 3 步里显示的名称。

   ```json
   {
     "signer": "apple",
     "developerIdApplication": { "type": "keychain", "identity": "Developer ID Application: Your Name (TEAMID1234)" },
     "developerIdInstaller": { "type": "keychain", "identity": "Developer ID Installer: Your Name (TEAMID1234)" },
     "notarization": { "keychainProfile": "gek-notary" }
   }
   ```

6. 终于可以构建了。因为要等 Apple 的回复，会比平时久一些，喝杯茶慢慢等吧。

   ```sh
   SIGNING_MACOS=signing/macos.json scripts/build.sh macos
   ```

7. 最后确认结果。如果显示 `accepted` 和 `Notarized Developer ID`，就成功了。辛苦啦！

   ```sh
   spctl --assess --type open --context context:primary-signature -vv dist/YourGame-0.1.0-macos-universal.dmg
   ```

在 Windows 上也可以为 Mac 签名。这时请用名为 `rcodesign` 的工具代替 `apple`，详细写法在 [Kompou 的文档](https://github.com/cocotone/kompou/blob/main/docs/signing.md)里。

## 为 Windows 签名

证书的密钥，会保存在专用的 USB 令牌里，或者保存在证书颁发机构的云端。两种情况的步骤不同，请看适合你的那一部分。

### 使用 USB 令牌时

需要在 Windows 上操作。请先装好令牌的驱动程序，以及包含 `signtool` 的 Windows SDK。

1. 在 PowerShell 里确认证书的指纹（Thumbprint）。它是用来区分证书的编号。

   ```powershell
   Get-ChildItem Cert:\CurrentUser\My
   ```

2. 创建 `signing\windows.json`。请把 `urls` 换成你购买证书的机构提供的时间戳服务器。

   ```json
   {
     "signer": "signtool",
     "keystore": { "type": "certStore", "thumbprint": "0123456789ABCDEF0123456789ABCDEF01234567" },
     "timestamp": { "urls": ["http://timestamp.digicert.com"] }
   }
   ```

3. 准备好之后，在命令提示符里构建。

   ```bat
   set SIGNING_WINDOWS=signing\windows.json
   scripts\build.bat windows
   ```

4. 在 PowerShell 里确认结果。如果 `Status` 是 `Valid`，就成功了。辛苦啦！

   ```powershell
   Get-AuthenticodeSignature dist\*.msi
   ```

### 使用证书颁发机构的云端时

使用名为 `jsign` 的工具，在 Mac 上也能签名。各机构的设置不一样，请参考 [Kompou 的文档](https://github.com/cocotone/kompou/blob/main/docs/signing.md)里的例子。

## 想为两边都签名的时候

两边的设置都准备好之后，可以同时指定。只有一边也没关系，另一边会做成没有签名的安装包。

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## 请好好保管

证书就像你自己的印章。只有下面三点，请一定留意。

- 证书、密钥和密码，请不要放进 Git，也不要交给任何人。万一泄露了，不要慌，马上联系颁发机构让它失效。
- 签名之后，请不要再改动文件，否则签名就会失效。
- 即使签了名，发出去之前先在另一台电脑上打开一次，会更放心。

## 参考页面

- [加入 Apple Developer Program（Apple）](https://developer.apple.com/cn/support/enrollment/)
- [Windows 的代码签名选项（Microsoft）](https://learn.microsoft.com/zh-cn/windows/apps/package-and-deploy/code-signing-options)
- [可以使用 Artifact Signing 的地区（Microsoft）](https://learn.microsoft.com/zh-cn/azure/artifact-signing/quickstart)
- [SmartScreen 信誉（Microsoft）](https://learn.microsoft.com/zh-cn/windows/apps/package-and-deploy/smartscreen-reputation)
- [智能应用控制（Microsoft）](https://learn.microsoft.com/zh-cn/windows/apps/develop/smart-app-control/overview)

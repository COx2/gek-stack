# Signing

English | [日本語](SIGNING.ja.md) | [简体中文](SIGNING.zh-CN.md)

A signature is a mark that lets the system check who made a file, and that nobody has changed it along the way. It may sound difficult, but you can think of it as the sender's name on a parcel.

**You can share your game without one. But not everyone will be able to open it.** Signing costs money, so there's no need for it when you start sharing with friends. Come back here when someone tells you, "I couldn't play it."

## What happens without a signature

| Their computer | Without a signature |
| --- | --- |
| Mac | A warning appears, but it can be opened from "Privacy & Security" in System Settings |
| Most Windows PCs | A warning appears, but "More info" and "Run anyway" open it |
| Windows 11 with Smart App Control on | I'm afraid it's generally blocked, and they can't play |
| A computer from work or school | It may not open, depending on the administrator's settings |

## Your options and what they cost

This is what I found in December 2026. Prices and conditions can change, and they can depend on where you live, so please check the official pages before you apply.

| System | Way | Rough cost | Can an individual use it? |
| --- | --- | --- | --- |
| Mac | Apple Developer Program | 99 USD a year | Yes |
| Windows | A certificate from a certificate authority (such as OV) | 150 to 300 USD a year | It depends on the authority, so it's best to ask before you apply |
| Windows | Artifact Signing by Microsoft | From 9.99 USD a month | Only if you live in the USA or Canada for now. Organizations can use it in more countries |
| Windows | The Microsoft Store | Signing is free | Yes, but it takes the MSIX format. To offer the `.msi` that GEK Stack makes, you need to sign it yourself first |

Here's what a signature does for you.

- **Mac**: when your game is signed and notarized by Apple, the warning about an unknown developer goes away. It becomes much easier for people to open.
- **Windows**: your name is shown, and the game runs even where Smart App Control is on. A warning like "Windows protected your PC" can still appear until enough people have used it.

If you're not sure where to start, I'd suggest the Mac, where the effect is clear.

There's one thing to be careful about. When you get a certificate as an individual, **your real name is shown** as the maker. If you go by another name online, please take your time to decide whether you're comfortable with that before you apply.

## Before you start

Each system has its own settings file for signing. Make a `signing/` folder next to `app.json`, and keep the settings and certificates together there. The template keeps this folder out of Git, so you're less likely to publish it by accident.

```text
signing/
├── macos.json
└── windows.json
```

You don't write passwords in the settings files. Where one is needed, you write only the **name** of an environment variable, and keep the password itself in that variable.

## Signing for the Mac

These are the steps when you work on a Mac. They use Xcode, so please install it first. It may look like a lot, but you only do steps 1 to 5 once.

1. Join the [Apple Developer Program](https://developer.apple.com/programs/). It can take a while to be approved, so give yourself some time.
2. In the accounts section of Xcode's settings, make two certificates: **Developer ID Application** and **Developer ID Installer**. The first is for the game, the second for the installer.
3. Look up the names of your certificates.

   ```sh
   security find-identity -v
   ```

4. Save the login that notarization uses. When it asks for a password, enter an app-specific password of your Apple Account.

   ```sh
   xcrun notarytool store-credentials gek-notary --apple-id <your email> --team-id <your team ID>
   ```

5. Make `signing/macos.json`. Replace each `identity` with the names from step 3.

   ```json
   {
     "signer": "apple",
     "developerIdApplication": { "type": "keychain", "identity": "Developer ID Application: Your Name (TEAMID1234)" },
     "developerIdInstaller": { "type": "keychain", "identity": "Developer ID Installer: Your Name (TEAMID1234)" },
     "notarization": { "keychainProfile": "gek-notary" }
   }
   ```

6. Time to build! It waits for an answer from Apple, so it takes longer than usual. How about a cup of tea?

   ```sh
   SIGNING_MACOS=signing/macos.json scripts/build.sh macos
   ```

7. Finally, check the result. If you see `accepted` and `Notarized Developer ID`, it worked. Well done!

   ```sh
   spctl --assess --type open --context context:primary-signature -vv dist/YourGame-0.1.0-macos-universal.dmg
   ```

You can also sign for the Mac from Windows. In that case you use a tool called `rcodesign` instead of `apple`. The details are in the [Kompou documentation](https://github.com/cocotone/kompou/blob/main/docs/signing.md).

## Signing for Windows

The key of your certificate is kept either on a special USB token or in the cloud of the certificate authority. The steps are different, so please read the part that fits yours.

### With a USB token

You do this on Windows. Please install the driver of the token and the Windows SDK, which includes `signtool`, first.

1. In PowerShell, look up the thumbprint of your certificate. It's a number that tells certificates apart.

   ```powershell
   Get-ChildItem Cert:\CurrentUser\My
   ```

2. Make `signing\windows.json`. Replace the address in `urls` with the timestamp server of the authority you bought the certificate from.

   ```json
   {
     "signer": "signtool",
     "keystore": { "type": "certStore", "thumbprint": "0123456789ABCDEF0123456789ABCDEF01234567" },
     "timestamp": { "urls": ["http://timestamp.digicert.com"] }
   }
   ```

3. When you're ready, build in Command Prompt.

   ```bat
   set SIGNING_WINDOWS=signing\windows.json
   scripts\build.bat windows
   ```

4. Check the result in PowerShell. If `Status` is `Valid`, it worked. Well done!

   ```powershell
   Get-AuthenticodeSignature dist\*.msi
   ```

### With the cloud of a certificate authority

With a tool called `jsign`, you can sign from a Mac as well. The settings are different for each authority, so please use the examples in the [Kompou documentation](https://github.com/cocotone/kompou/blob/main/docs/signing.md) as a guide.

## Signing for both

Once you have both settings, you can use them together. One is fine, too. The installers for the other system are then made without a signature.

```sh
SIGNING_MACOS=signing/macos.json SIGNING_WINDOWS=signing/windows.json scripts/build.sh
```

## Please take good care of these

A certificate is like your own handwritten signature. There are just three things to look after.

- Please keep certificates, keys and passwords out of Git, and don't hand them to anyone. If one does leak, stay calm, and contact the issuer right away to have it revoked.
- Please don't change a file after it's signed. The signature would no longer be valid.
- Even with a signature, it's reassuring to open the installer once on another computer before you share it.

## Pages I used

- [Enrolling in the Apple Developer Program (Apple)](https://developer.apple.com/support/enrollment/)
- [Code signing options for Windows (Microsoft)](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options)
- [Where Artifact Signing is available (Microsoft)](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)
- [SmartScreen reputation (Microsoft)](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation)
- [Smart App Control (Microsoft)](https://learn.microsoft.com/en-us/windows/apps/develop/smart-app-control/overview)

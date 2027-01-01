# YourGame

[English](README.md) | 日本語

輪の上を走って、トゲをよけながら星を集めるゲームです。スペースキー、クリック、ゲームパッドのボタンの、どれを押しても内側と外側が切り替わります。お好きなものでどうぞ。

## 動かす

```sh
go run .
go test ./...
```

## 配布物を作る

Go と [Kompou](https://cocotone.github.io/kompou/) を使います。先に入れておいてください。名前とバージョンは `app.json` に書いてあります。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

`dist/` に、Windows 用の `.msi` と、Mac 用の `.pkg`、`.dmg` ができあがります。だれかに渡して、遊んでもらってください。

インストーラーには、ビルドが見つけた Go や Ebitengine などのライセンス文を集めた `THIRD_PARTY_LICENSES.txt` が入ります。漏れがあるかもしれませんので、配る前に中身と、それぞれのライセンスの原文を確かめてください。`.exe` などの実行ファイルだけを渡すときは、`build/staging/` にある同じファイルを添えてください。

---

[GEK Stack](https://github.com/COx2/gek-stack) のテンプレートから作りました。テンプレートは 0BSD なので、この行も `LICENSE` も、気兼ねなく消したり書き換えたりしてください。

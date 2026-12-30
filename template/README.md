# YourGame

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

インストーラーには、Go や Ebitengine などのライセンス文 `THIRD_PARTY_LICENSES.txt` が入っています。インストーラーを使わず、`.exe` などの実行ファイルだけを渡すときは、`build/staging/` にある同じファイルを必ず添えてください。

---

[GEK Stack](https://github.com/COx2/gek-stack) のテンプレートから作りました。テンプレートは 0BSD なので、この行も `LICENSE` も、気兼ねなく消したり書き換えたりしてください。

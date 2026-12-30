# YourGame

輪の上を走り、トゲをよけて星を集めるゲームです。スペースキー、クリック、ゲームパッドのボタンのどれかで、内側と外側を切り替えます。

## 動かす

```sh
go run .
go test ./...
```

## 配布物を作る

Go と [Kompou](https://cocotone.github.io/kompou/) を使います。名前とバージョンは `app.json` に書きます。

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

`dist/` に、Windows 用の `.msi` と、Mac 用の `.pkg`、`.dmg` ができます。

---

[GEK Stack](https://github.com/COx2/gek-stack) のテンプレートから作りました。テンプレートは 0BSD なので、この行と `LICENSE` は、消しても書き換えてもかまいません。

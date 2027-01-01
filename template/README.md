# YourGame

English | [日本語](README.ja.md)

Run around a ring, avoid the spikes and collect the stars. The space bar, a click and a gamepad button all do the same thing: they switch you between the inside and the outside. Use whichever you like.

## Run it

```sh
go run .
go test ./...
```

## Make the installers

You need Go and [Kompou](https://cocotone.github.io/kompou/), so please install them first. The name and the version are in `app.json`.

```sh
scripts/build.sh       # Mac
scripts\build.bat      # Windows
```

You'll find the `.msi` for Windows and the `.pkg` and `.dmg` for the Mac in `dist/`. Hand them to someone and let them play.

The installers include `THIRD_PARTY_LICENSES.txt`, which collects the license texts that the build found for Go, Ebitengine and the other software in the game. Some may be missing, so before you share the game, please check the file and the licenses themselves. If you hand over only an executable, such as the `.exe`, include the same file from `build/staging/` with it.

---

Made from the [GEK Stack](https://github.com/COx2/gek-stack) template. The template is under 0BSD, so feel free to delete or change this line and `LICENSE`.

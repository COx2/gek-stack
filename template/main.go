// YourGame は GEK Stack のテンプレートです。名前やバージョンは app.json に書きます。
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"image"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"yourgame/internal/game"
	"yourgame/internal/icon"
)

//go:embed app.json
var appJSON []byte

func main() {
	var app struct{ Name, Exe string }
	if err := json.Unmarshal(appJSON, &app); err != nil {
		log.Fatal(err)
	}
	// 記録やエラーは、インストール先ではなくユーザーの設定フォルダに書く
	var dir string
	if base, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(base, app.Exe)
	}
	ebiten.SetWindowTitle(app.Name)
	ebiten.SetWindowIcon([]image.Image{icon.Draw(16), icon.Draw(32), icon.Draw(48), icon.Draw(128)})
	ebiten.SetWindowSize(game.Width, game.Height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(game.New(dir)); err != nil && !errors.Is(err, ebiten.Termination) {
		// Windows のゲームには標準エラー出力がないので、ファイルにも残す
		if dir != "" && os.MkdirAll(dir, 0o755) == nil {
			_ = os.WriteFile(filepath.Join(dir, "error.log"), []byte(err.Error()+"\n"), 0o644)
		}
		log.Fatal(err)
	}
}

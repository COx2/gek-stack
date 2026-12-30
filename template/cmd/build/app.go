package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// App は app.json の内容です。
type App struct {
	Name, Exe, Version, Maker, Identifier, UpgradeCode string
}

var (
	fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	version  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	bundleID = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	emptyID  = regexp.MustCompile(`"upgradeCode":\s*""`)
)

// loadApp は app.json を読みます。upgradeCode が空なら新しい値を作り、app.json に書き込みます。
func loadApp(file string) (app App, err error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return app, err
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&app); err != nil {
		return app, fmt.Errorf("%s: %w", file, err)
	}
	switch {
	case app.Name == "" || strings.ContainsAny(app.Name, `\/:*?"<>|`):
		err = errors.New(`name が空か、ファイル名に使えない文字 \ / : * ? " < > | が入っているようです。確かめてみてください`)
	case !fileName.MatchString(app.Exe):
		err = errors.New("exe は半角の英数字、-、_ で書いてください")
	case !version.MatchString(app.Version):
		err = errors.New("version は 1.2.3 の形で書いてください")
	case app.Maker == "":
		err = errors.New("maker が空のようです。作者名を書いてください")
	case !bundleID.MatchString(app.Identifier):
		err = errors.New("identifier は com.example.yourgame のような形で書いてください")
	}
	if err != nil {
		return app, fmt.Errorf("%s: %w", file, err)
	}
	if app.UpgradeCode == "" {
		app.UpgradeCode = newGUID()
		if !emptyID.Match(b) {
			return app, fmt.Errorf(`%s: "upgradeCode": "" の行がありません`, file)
		}
		b = emptyID.ReplaceAll(b, []byte(`"upgradeCode": "`+app.UpgradeCode+`"`))
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return app, err
		}
		fmt.Printf("%s に upgradeCode を書き込みました。このゲームの大切な目印です。コミットして、これからは変えないようにしてください\n", file)
	}
	if strings.HasPrefix(app.Identifier, "com.example.") {
		fmt.Printf("お知らせ: 配る前に、%s の identifier を自分のものに変えておいてください (今は %s です)\n", file, app.Identifier)
	}
	return app, nil
}

func newGUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80 // 乱数から作る形式 (バージョン 4)
	return fmt.Sprintf("{%X-%X-%X-%X-%X}", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

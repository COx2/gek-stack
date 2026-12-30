// build は Windows / macOS 用のゲーム本体とインストーラーを作ります。Windows と macOS のどちらでも動きます。
//
//	scripts/build.sh  [windows|macos|all]    macOS
//	scripts\build.bat [windows|macos|all]    Windows
//
// 必要なもの: Go と kompou。名前やバージョンは app.json に書きます。
//
// 環境変数:
//
//	SIGNING_MACOS=signing/macos.json        .pkg と .dmg の署名設定 (kompou の --signing)
//	SIGNING_WINDOWS=signing/windows.json    .msi の署名設定
//
// 省略した OS の分は署名なしで作ります (macOS で作った .app だけ ad-hoc 署名)。
package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

const (
	goWinres = "github.com/tc-hib/go-winres@v0.3.3"
	staging  = "build/staging/"
	licenses = staging + "THIRD_PARTY_LICENSES.txt"
	iconICO  = staging + "icon.ico"
)

func main() {
	log.SetFlags(0)
	what := "all"
	if len(os.Args) > 1 {
		what = os.Args[1]
	}
	if len(os.Args) > 2 || what != "all" && what != "windows" && what != "macos" {
		log.Fatal("使い方: build [windows|macos|all]")
	}
	if err := build(what != "macos", what != "windows"); err != nil {
		log.Fatal(err)
	}
}

func build(windows, macos bool) error {
	if _, err := exec.LookPath("kompou"); err != nil {
		return errors.New("kompou が見つかりません。https://cocotone.github.io/kompou/ の手順で入れてから、もう一度試してください")
	}
	// 署名の道具は OS ごとに違うので、設定も分ける
	signWindows, signMac := os.Getenv("SIGNING_WINDOWS"), os.Getenv("SIGNING_MACOS")
	for _, s := range []string{signWindows, signMac} {
		if s != "" {
			if _, err := os.Stat(s); err != nil {
				return fmt.Errorf("署名の設定ファイルを読めません: %w", err)
			}
		}
	}
	app, err := loadApp("app.json")
	if err != nil {
		return err
	}

	fmt.Printf("== %s %s\n", app.Name, app.Version)
	text, err := licenseText(app.Name)
	if err != nil {
		return err
	}
	if err := errors.Join(write(licenses, text, 0o644), write(iconICO, ico(), 0o644)); err != nil {
		return err
	}
	var steps []func() error
	if windows {
		steps = append(steps, func() error { return windowsExe(app) })
	}
	if macos {
		for _, arch := range []string{"amd64", "arm64"} {
			steps = append(steps, func() error { return compile("darwin", arch, app.Exe, "") })
		}
	}
	if err := parallel(steps...); err != nil {
		return err
	}
	if macos {
		if err := macApp(app); err != nil {
			return err
		}
	}

	fmt.Println("== インストーラー")
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	out := "dist/" + app.Exe + "-" + app.Version
	steps = nil
	pack := func(signing, file string, args ...string) {
		args = append([]string{"build", "installer/installer.ts", "-o", out + file}, args...)
		if signing != "" {
			args = append(args, "--signing", signing)
		}
		steps = append(steps, func() error { return run(nil, "kompou", args...) })
	}
	if windows { // .msi は 1 言語につき 1 ファイル
		if latin(app.Name + app.Maker) {
			pack(signWindows, "-windows-x64-en.msi", "--target", "msi", "--culture", "en-US")
		} else {
			fmt.Println("名前に日本語などが入っているので、英語版の .msi は作らずに進めます (英語版の文字コードでは表せないためです)")
		}
		pack(signWindows, "-windows-x64-ja.msi", "--target", "msi", "--culture", "ja-JP")
	}
	if macos {
		pack(signMac, "-macos-universal.pkg", "--target", "pkg")
		pack(signMac, "-macos-universal.dmg", "--target", "dmg")
	}
	if err := parallel(steps...); err != nil {
		return err
	}
	fmt.Println("できました！ dist/ をのぞいてみてください")
	return nil
}

// latin は、英語版の .msi の文字コードで確実に表せる文字だけかを返します。
func latin(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r > '~' })
}

func target(goos, arch, file string) string { return "build/" + goos + "-" + arch + "/" + file }

// compile は go build の出力を build/<GOOS>-<GOARCH>/ に置きます。
func compile(goos, arch, file, ldflags string) error {
	return run([]string{"CGO_ENABLED=0", "GOOS=" + goos, "GOARCH=" + arch},
		"go", "build", "-trimpath", "-ldflags", "-s -w"+ldflags, "-o", target(goos, arch, file), ".")
}

func windowsExe(app App) error {
	// アイコンやバージョン情報の .syso は、go build が読むプロジェクト直下に出す
	err := run(nil, "go", "run", goWinres, "simply", "--arch", "amd64", "--icon", iconICO, "--manifest", "gui",
		"--product-version", app.Version, "--file-version", app.Version, "--product-name", app.Name,
		"--file-description", app.Name, "--original-filename", app.Exe+".exe", "--out", "rsrc")
	if err != nil {
		return err
	}
	if err := compile("windows", "amd64", app.Exe+".exe", " -H windowsgui"); err != nil {
		return err
	}
	return copyFile(staging+"windows/"+app.Exe+".exe", target("windows", "amd64", app.Exe+".exe"), 0o755)
}

// macApp は 2 つのバイナリを 1 つにまとめ、.app に組み立てます。
func macApp(app App) error {
	if err := os.RemoveAll(staging + "macos"); err != nil {
		return err
	}
	amd64, err := os.ReadFile(target("darwin", "amd64", app.Exe))
	if err != nil {
		return err
	}
	arm64, err := os.ReadFile(target("darwin", "arm64", app.Exe))
	if err != nil {
		return err
	}
	bin, err := universal(amd64, arm64)
	if err != nil {
		return err
	}
	plist, err := os.ReadFile("installer/Info.plist")
	if err != nil {
		return err
	}
	var name bytes.Buffer
	if err := xml.EscapeText(&name, []byte(app.Name)); err != nil {
		return err
	}
	info := strings.NewReplacer("@NAME@", name.String(), "@EXE@", app.Exe, "@ID@", app.Identifier, "@VERSION@", app.Version).Replace(string(plist))
	bundle := staging + "macos/" + app.Name + ".app"
	err = errors.Join(
		write(bundle+"/Contents/MacOS/"+app.Exe, bin, 0o755),
		write(bundle+"/Contents/Info.plist", []byte(info), 0o644),
		write(bundle+"/Contents/Resources/icon.icns", icns(), 0o644),
		copyFile(bundle+"/Contents/Resources/THIRD_PARTY_LICENSES.txt", licenses, 0o644),
	)
	if err != nil {
		return err
	}
	if _, err := exec.LookPath("codesign"); err != nil {
		fmt.Println("codesign がないので、.app 全体の署名は省いて進めます")
		return nil
	}
	if err := run(nil, "codesign", "--force", "--sign", "-", bundle); err != nil {
		return err
	}
	return run(nil, "codesign", "--verify", "--strict", bundle)
}

// parallel は並列に走らせ、すべて終わるのを待ってからエラーを返します。
func parallel(steps ...func() error) error {
	errs := make([]error, len(steps))
	var wg sync.WaitGroup
	for i, f := range steps {
		wg.Go(func() { errs[i] = f() })
	}
	wg.Wait()
	return errors.Join(errs...)
}

var printing sync.Mutex

// run はコマンドを実行します。並列でも混ざらないよう、出力は終わってからまとめて表示します。
func run(env []string, command string, args ...string) error {
	c := exec.Command(command, args...)
	c.Env = append(os.Environ(), env...)
	out, err := c.CombinedOutput()
	printing.Lock()
	defer printing.Unlock()
	os.Stdout.Write(out)
	if err != nil {
		return fmt.Errorf("%s %s: %w", command, args[0], err)
	}
	return nil
}

func write(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}

func copyFile(to, from string, mode os.FileMode) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return write(to, b, mode)
}

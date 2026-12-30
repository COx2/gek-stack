// build makes the game and its installers for Windows and macOS. It runs on both of them.
//
//	scripts/build.sh  [windows|macos|all]    macOS
//	scripts\build.bat [windows|macos|all]    Windows
//
// It needs Go and kompou. The name and the version are in app.json.
//
// Environment variables:
//
//	SIGNING_MACOS=signing/macos.json        signing settings for the .pkg and the .dmg (kompou --signing)
//	SIGNING_WINDOWS=signing/windows.json    signing settings for the .msi files
//
// Without them, the installers aren't signed (only an .app built on macOS gets an ad hoc signature).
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
		log.Fatal("usage: build [windows|macos|all]")
	}
	if err := build(what != "macos", what != "windows"); err != nil {
		log.Fatal(err)
	}
}

func build(windows, macos bool) error {
	if _, err := exec.LookPath("kompou"); err != nil {
		return errors.New("can't find kompou. Please install it from https://cocotone.github.io/kompou/ and try again")
	}
	// Each system has its own signing tools, so the settings are separate, too
	signWindows, signMac := os.Getenv("SIGNING_WINDOWS"), os.Getenv("SIGNING_MACOS")
	for _, s := range []string{signWindows, signMac} {
		if s != "" {
			if _, err := os.Stat(s); err != nil {
				return fmt.Errorf("can't read the signing settings: %w", err)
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

	fmt.Println("== Installers")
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
	if windows { // one .msi for each language
		if latin(app.Name + app.Maker) {
			pack(signWindows, "-windows-x64-en.msi", "--target", "msi", "--culture", "en-US")
		} else {
			fmt.Println("Going on without the English .msi: its character set can't hold the non-Latin letters in name or maker.")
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
	fmt.Println("All done! Have a look in dist/")
	return nil
}

// latin reports whether the character set of the English .msi is sure to hold every letter.
func latin(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r > '~' })
}

func target(goos, arch, file string) string { return "build/" + goos + "-" + arch + "/" + file }

// compile puts the output of go build into build/<GOOS>-<GOARCH>/.
func compile(goos, arch, file, ldflags string) error {
	return run([]string{"CGO_ENABLED=0", "GOOS=" + goos, "GOARCH=" + arch},
		"go", "build", "-trimpath", "-ldflags", "-s -w"+ldflags, "-o", target(goos, arch, file), ".")
}

func windowsExe(app App) error {
	// The .syso with the icon and the version goes next to main.go, where go build finds it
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

// macApp joins the two binaries into one and builds the .app.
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
		fmt.Println("There's no codesign here, so going on without signing the .app as a whole.")
		return nil
	}
	if err := run(nil, "codesign", "--force", "--sign", "-", bundle); err != nil {
		return err
	}
	return run(nil, "codesign", "--verify", "--strict", bundle)
}

// parallel runs the steps at the same time, waits for all of them, and then returns the errors.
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

// run runs a command. It shows the output at the end, so that parallel commands don't mix theirs.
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

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const good = `{
  "name": "My Game",
  "exe": "MyGame",
  "version": "1.2.3",
  "maker": "Me",
  "identifier": "net.me.mygame",
  "upgradeCode": ""
}
`

func appFile(t *testing.T, s string) string {
	f := filepath.Join(t.TempDir(), "app.json")
	if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestUpgradeCodeIsMadeOnce(t *testing.T) {
	f := appFile(t, good)
	first, err := loadApp(f)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^\{[0-9A-F]{8}-[0-9A-F]{4}-4[0-9A-F]{3}-[89AB][0-9A-F]{3}-[0-9A-F]{12}\}$`).MatchString(first.UpgradeCode) {
		t.Errorf("upgradeCode %q", first.UpgradeCode)
	}
	again, err := loadApp(f)
	if err != nil || again != first {
		t.Errorf("second load: %+v, %v", again, err)
	}
	b, _ := os.ReadFile(f)
	if want := strings.Replace(good, `"upgradeCode": ""`, `"upgradeCode": "`+first.UpgradeCode+`"`, 1); string(b) != want {
		t.Errorf("app.json was changed elsewhere:\n%s", b)
	}
}

func TestBadApp(t *testing.T) {
	for _, r := range [][2]string{{"My Game", "My/Game"}, {"MyGame", "My Game"}, {"1.2.3", "1.2"}, {`"Me"`, `""`}, {"net.me.mygame", "mygame"}, {"maker", "makr"}} {
		if _, err := loadApp(appFile(t, strings.Replace(good, r[0], r[1], 1))); err == nil {
			t.Errorf("no error for %q", r[1])
		}
	}
}

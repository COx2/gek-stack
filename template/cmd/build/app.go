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

// App is the content of app.json.
type App struct {
	Name, Exe, Version, Maker, Identifier, UpgradeCode string
}

var (
	fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	version  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	bundleID = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
	emptyID  = regexp.MustCompile(`"upgradeCode":\s*""`)
)

// loadApp reads app.json. If upgradeCode is empty, it makes a new one and writes it into the file.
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
		err = errors.New(`name is empty, or has a character that can't be in a file name: \ / : * ? " < > |`)
	case !fileName.MatchString(app.Exe):
		err = errors.New("please use only plain letters, digits, - and _ in exe")
	case !version.MatchString(app.Version):
		err = errors.New("please write version in the form 1.2.3")
	case app.Maker == "":
		err = errors.New("maker is empty. Please write your name there")
	case !bundleID.MatchString(app.Identifier):
		err = errors.New("please write identifier in a form such as com.example.yourgame")
	}
	if err != nil {
		return app, fmt.Errorf("%s: %w", file, err)
	}
	if app.UpgradeCode == "" {
		app.UpgradeCode = newGUID()
		if !emptyID.Match(b) {
			return app, fmt.Errorf(`%s: please add the line "upgradeCode": ""`, file)
		}
		b = emptyID.ReplaceAll(b, []byte(`"upgradeCode": "`+app.UpgradeCode+`"`))
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return app, err
		}
		fmt.Printf("Added an upgradeCode to %s. It identifies your game, so please commit it and don't change it from now on.\n", file)
	}
	if strings.HasPrefix(app.Identifier, "com.example.") {
		fmt.Printf("A reminder: before you share the game, please change identifier in %s to one of your own (now it's %s).\n", file, app.Identifier)
	}
	return app, nil
}

func newGUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80 // the form made from random numbers (version 4)
	return fmt.Sprintf("{%X-%X-%X-%X-%X}", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

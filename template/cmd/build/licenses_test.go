package main

import (
	"strings"
	"testing"
)

func TestLicenseText(t *testing.T) {
	t.Chdir("../..")
	text, err := licenseText("YourGame")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"The Go Authors",         // Go
		"Apache License",         // Ebitengine
		"Marcus Geelnard",        // GLFW, from Ebitengine's NOTICE.md
		"Bigelow & Holmes Inc..", // the Go fonts
	} {
		if !strings.Contains(string(text), want) {
			t.Errorf("%q is missing from the licenses", want)
		}
	}
}

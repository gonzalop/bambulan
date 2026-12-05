package main

import (
	"html/template"
	"strings"
	"testing"
)

// Printer-supplied text (filament names, filenames, types) must never be inserted via innerHTML.
func TestTemplatesDoNotUseInnerHTML(t *testing.T) {
	for _, name := range []string{
		"templates/index.html",
		"templates/files.html",
		"templates/common.js",
	} {
		src, err := templateFS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if strings.Contains(string(src), ".innerHTML") {
			t.Errorf("%s uses .innerHTML; build DOM nodes with textContent instead", name)
		}
	}
}

func TestTemplatesParse(t *testing.T) {
	for _, name := range []string{
		"templates/index.html",
		"templates/files.html",
		"templates/login.html",
	} {
		if _, err := template.ParseFS(templateFS, name); err != nil {
			t.Errorf("parse %s: %v", name, err)
		}
	}
	for _, asset := range []string{
		"templates/style.css",
		"templates/common.js",
	} {
		data, err := templateFS.ReadFile(asset)
		if err != nil {
			t.Errorf("read %s: %v", asset, err)
		} else if len(data) == 0 {
			t.Errorf("%s is empty", asset)
		}
	}
}

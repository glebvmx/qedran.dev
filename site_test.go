package site

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAssets(t *testing.T) {
	const want = "3ea91596dede5fab179b28688aee2b3ff54265df7d285e3215d415237e0b9baa"
	if fmt.Sprintf("%x", sha256.Sum256([]byte(read(t, "docs/rattler.png")))) != want {
		t.Error("original logo changed")
	}
	for _, name := range []string{"LICENSE", "NOTICE"} {
		if read(t, name) != read(t, "docs/"+name+".txt") {
			t.Errorf("published %s differs from source", name)
		}
	}
}

func TestPages(t *testing.T) {
	const base = "https://glebvmx.github.io/qedran.dev/"
	links := regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	for lang, dir := range map[string]string{"en": "", "ru": "ru/"} {
		t.Run(lang, func(t *testing.T) {
			path, err := filepath.Abs("docs/" + dir + "index.html")
			if err != nil {
				t.Fatal(err)
			}
			page := read(t, path)
			if !strings.Contains(read(t, "docs/sitemap.xml"), "<loc>"+base+dir+"</loc>") {
				t.Error("missing sitemap entry")
			}
			for _, match := range links.FindAllStringSubmatch(page, -1) {
				u, err := url.Parse(match[1])
				if err != nil {
					t.Fatal(err)
				}
				if u.Scheme == "https" {
					continue
				}
				if u.Fragment != "" && !strings.Contains(page, `id="`+u.Fragment+`"`) {
					t.Errorf("missing anchor %s", u.Fragment)
				}
				if u.Path != "" {
					target := filepath.Join(filepath.Dir(path), u.Path)
					if strings.HasSuffix(u.Path, "/") {
						target = filepath.Join(target, "index.html")
					}
					if _, err := os.Stat(target); err != nil {
						t.Error(err)
					}
				}
			}
			cmd := exec.Command("google-chrome", "--headless", "--disable-gpu",
				"--user-data-dir="+t.TempDir(), "--dump-dom", "file://"+path)
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{
				`<html lang="` + lang + `">`, `rel="canonical" href="` + base + dir + `"`,
				`<div id="trace">`, "max(42, 128) → 128", `id="right" class="chosen"`,
			} {
				if !strings.Contains(string(out), want) {
					t.Errorf("missing rendered content %q", want)
				}
			}
		})
	}
}

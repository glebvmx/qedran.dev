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

const base = "https://qedran.dev/"
func TestPagesDomain(t *testing.T) {
	if "https://"+strings.TrimSpace(read(t, "docs/CNAME"))+"/" != base {
		t.Fatal("Pages domain must match the canonical origin")
	}
	for _, path := range []string{"docs/index.html", "docs/ru/index.html", "docs/sitemap.xml", "README.md"} {
		if strings.Contains(read(t, path), "glebvmx.github.io/qedran.dev") {
			t.Errorf("obsolete Pages origin in %s", path)
		}
	}
}

func TestEnglishOnly(t *testing.T) {
	sitemap := read(t, "docs/sitemap.xml")
	if strings.Count(sitemap, "<loc>") != 1 || !strings.Contains(sitemap, "<loc>"+base+"</loc>") {
		t.Error("only the canonical homepage should be indexed")
	}
	redirect := read(t, "docs/ru/index.html")
	for _, want := range []string{
		`<html lang="en">`, `name="robots" content="noindex"`,
		`rel="canonical" href="` + base + `"`, `http-equiv="refresh" content="0; url=../"`,
	} {
		if !strings.Contains(redirect, want) {
			t.Errorf("legacy redirect missing %q", want)
		}
	}
	cyrillic := regexp.MustCompile(`\p{Cyrillic}`)
	for _, file := range []string{"docs/index.html", "docs/ru/index.html", "docs/example.js", "README.md", "docs/ctx/project.yaml"} {
		if cyrillic.MatchString(read(t, file)) {
			t.Errorf("%s contains Cyrillic text", file)
		}
	}
}

func TestHomepage(t *testing.T) {
	path, err := filepath.Abs("docs/index.html")
	if err != nil {
		t.Fatal(err)
	}
	page := read(t, path)
	if strings.Contains(page, "hreflang=") {
		t.Error("unexpected language alternate")
	}
	links := regexp.MustCompile(`(?:href|src|srcset)="([^"]+)"`)
	for _, match := range links.FindAllStringSubmatch(page, -1) {
		u, err := url.Parse(match[1])
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains("/"+u.Path+"/", "/ru/") {
			t.Errorf("unexpected localized link %s", u)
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
		`<html lang="en">`, `rel="canonical" href="` + base + `"`,
		`property="og:url" content="` + base + `"`, `property="og:image" content="` + base + `brand/social-1200x630.png"`,
		"Designed for AI. <span>Verified by mathematics.</span>", "Quod Erat Demonstrandum.", "Full compiler correctness remains open.",
		`<div id="trace">`, "decrement(2) → Some(1)", `id="forwarded" class="chosen"`,
		"IP Prefix example © 2026 glebvmx", "forward/specs/Lib.antt#L44-L45", "forward/specs/Lib.antt#L47-L48",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing rendered content %q", want)
		}
	}
}

func TestHopCounter(t *testing.T) {
	// Use a disposable copy so the test script never ships to visitors.
	dir := t.TempDir()
	page := read(t, "docs/index.html")
	const check = `<script>
window.addEventListener("DOMContentLoaded", () => {
  const slider = document.getElementById("hops");
  const matches = n => {
    const value = n < 2 ? "None" : "Some(" + (n - 1) + ")";
    return slider.valueAsNumber === n &&
      document.getElementById("count").textContent === String(n) &&
      document.getElementById("result").value === "decrement(" + n + ") → " + value &&
      document.querySelectorAll("pre .chosen").length === 1 &&
      document.querySelector("pre .chosen").id === (n < 2 ? "expired" : "forwarded");
  };
  for (let n = 0; n < 256; n++) {
    slider.value = n;
    slider.dispatchEvent(new Event("input", {bubbles: true}));
    if (!matches(n)) return;
  }
  for (const n of [0, 1, 2, 64, 255]) {
    document.querySelector('[data-hops="' + n + '"]').click();
    if (!matches(n)) return;
  }
  document.body.dataset.checked = "256+5";
});
</script>`
	files := map[string]string{
		"index.html": strings.Replace(page, "</body>", check+"</body>", 1),
		"example.js": read(t, "docs/example.js"),
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command("google-chrome", "--headless", "--disable-gpu",
		"--user-data-dir="+t.TempDir(), "--dump-dom", "file://"+filepath.Join(dir, "index.html")).Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `data-checked="256+5"`) {
		t.Fatal("hop counter, branch highlighting or preset check failed")
	}
}

package site

import (
	"crypto/sha256"
	"fmt"
	"html"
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
	if fmt.Sprintf("%x", sha256.Sum256([]byte(read(t, "docs/original-logo.png")))) != want {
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

func TestProjectLinks(t *testing.T) {
	const github = "https://github.com/glebvmx/"
	const ip = github + "ip-prefix/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/"
	page := read(t, "docs/index.html")
	for _, path := range []string{"docs/index.html", "README.md"} {
		doc := read(t, path)
		if strings.Contains(strings.ToLower(doc), "rattler") {
			t.Errorf("retired name in %s", path)
		}
		if regexp.MustCompile(`github\.com/glebvmx/(rattle|rattle-registry|rattler-(arp|switch|stp|lean|ip)|rattle-acl-engine)([^a-zA-Z0-9_.-]|$)`).MatchString(doc) {
			t.Errorf("retired project URL in %s", path)
		}
		for _, file := range []string{"forward/src/lib.rt#L8-L12", "forward/specs/Lib.antt#L44-"} {
			if !strings.Contains(doc, ip+file) {
				t.Errorf("missing IP Prefix pin for %s in %s", file, path)
			}
		}
	}
	const nos = github + "qedran-nos/blob/595056dac116afce12a01086a051eee498b93810/"
	for _, link := range []string{
		nos + "replay/engine/src/main.rt",
		nos + "lab/RESULTS.md",
		github + "qedran/blob/main/ROADMAP.md#parallel-mir-generation",
	} {
		if !strings.Contains(page, `href="`+link+`"`) {
			t.Errorf("missing research link %s", link)
		}
	}
	const source = ip + "forward/src/lib.rt#L8-L12"
	body, footer, found := strings.Cut(page, "<footer")
	if !found {
		t.Fatal("missing footer")
	}
	if !strings.Contains(body, `href="`+source+`">Source ↗</a>`) {
		t.Error("the code example must link to the pinned decrement function")
	}
	for _, link := range []string{
		`href="` + base + `source">Language source`,
		`href="` + github + `qedran.dev">Website source`,
		`href="` + source + `">IP Prefix example</a>`,
		`href="./NOTICE.txt">Attribution</a>`,
	} {
		if !strings.Contains(footer, link) {
			t.Errorf("missing footer destination %s", link)
		}
	}
}

func TestPublicRoutes(t *testing.T) {
	routes := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(read(t, "docs/_redirects")), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || (fields[2] != "302" && fields[2] != "301") || routes[fields[0]] != "" {
			t.Fatalf("invalid or duplicate redirect %q", line)
		}
		dst, err := url.Parse(fields[1])
		if err != nil || dst.Scheme != "https" || (dst.Host != "qedran.dev" && dst.Host != "github.com" && dst.Host != "glebvmx.github.io") {
			t.Fatalf("invalid destination %q", fields[1])
		}
		routes[fields[0]] = fields[1]
	}
	const source = "https://github.com/glebvmx/qedran"
	for path, want := range map[string]string{
		"/source":       source,
		"/verification": source + "/blob/main/VERIFICATION.md",
		"/build":        source + "/blob/main/BUILD.md",
		"/roadmap":      source + "/blob/main/ROADMAP.md",
		"/upstream":     source + "/blob/main/UPSTREAM.md",
		"/studies":      "https://glebvmx.github.io/projects/qedran/",
	} {
		if routes[path] != want {
			t.Errorf("wrong destination for %s", path)
		}
	}
	if routes["/guide"] != "" {
		t.Fatal("the Qedran guide must be served locally")
	}
	routes["/guide"] = base + "guide"
	const study = "870cd5bbcc6445da06e9d449a4e2fb3d9618dbf6"
	for _, filename := range []string{"UPSTREAM.md", "VERIFICATION.md"} {
		file := study + "/" + filename
		if routes["/source/"+file] != source+"/blob/"+file {
			t.Errorf("wrong source for %s", file)
		}
	}
	for _, revision := range []string{study, "d02b2e56673c5f1bb1422342b45fdbc02d642bc8"} {
		file := revision + "/docs/ECOSYSTEM.md"
		if routes["/source/"+file] != source+"/blob/"+file+"?plain=1#L21-L30" {
			t.Errorf("missing ecosystem pin or fragment for %s", revision)
		}
	}
	page := read(t, "docs/index.html")
	if !strings.Contains(page, `href="https://github.com/anthropics/rattle">Anthropic’s Rattle</a>`) {
		t.Error("missing upstream attribution")
	}
	if !strings.Contains(page, `href="https://qedran.dev/studies#verification"`) {
		t.Error("missing verification section link")
	}
	const ip = "https://github.com/glebvmx/ip-prefix/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/forward/"
	for name, files := range map[string][]string{
		"overview":        {"src/lib.rt#L8-L12", "specs/Lib.antt#L9-L10"},
		"language-design": {"src/lib.rt#L8-L12"},
		"antt":            {"src/lib.rt#L8-L12", "specs/Lib.antt#L9-L10", "specs/Lib.antt#L44-L45", "specs/Lib.antt#L47-L48"},
	} {
		path := "/articles/" + name
		canonical := base + "articles/" + name
		article := read(t, "docs"+path+".html")
		if routes[path] != "" || strings.Contains(strings.ToLower(article), "rattler") {
			t.Errorf("article redirected or contains the retired name: %s", name)
		}
		if !strings.Contains(article, `rel="canonical" href="`+canonical+`"`) ||
			!strings.Contains(page, `href="`+canonical+`"`) ||
			!strings.Contains(read(t, "docs/sitemap.xml"), "<loc>"+canonical+"</loc>") {
			t.Errorf("inconsistent article URL %s", canonical)
		}
		for _, file := range files {
			if !strings.Contains(article, `href="`+ip+file+`"`) {
				t.Errorf("missing IP Prefix pin %s in %s", file, name)
			}
		}
		routes[path] = canonical
	}
	for _, link := range regexp.MustCompile(`href="(/[^"#]+)"`).FindAllStringSubmatch(read(t, "docs/guide.html"), -1) {
		if routes[link[1]] == "" {
			t.Errorf("unknown guide destination %s", link[1])
		}
	}
	for _, match := range regexp.MustCompile(`href="https://qedran\.dev(/[^"#]+)`).FindAllStringSubmatch(read(t, "docs/index.html"), -1) {
		if routes[match[1]] == "" {
			t.Errorf("missing route %s", match[1])
		}
	}
}

func TestEnglishOnly(t *testing.T) {
	sitemap := read(t, "docs/sitemap.xml")
	if strings.Count(sitemap, "<loc>") != 5 || !strings.Contains(sitemap, "<loc>"+base+"</loc>") {
		t.Error("expected the canonical homepage, language guide and three articles")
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
	for _, file := range []string{"docs/index.html", "docs/ru/index.html", "docs/example.js", "docs/guide.html", "docs/guide.js", "README.md", "docs/ctx/project.yaml"} {
		if cyrillic.MatchString(read(t, file)) {
			t.Errorf("%s contains Cyrillic text", file)
		}
	}
}

func TestLanguageGuide(t *testing.T) {
	guide := read(t, "docs/guide.html")
	home := read(t, "docs/index.html")
	const canonical = base + "guide"
	for _, want := range []string{
		`<h1>Qedran language guide</h1>`, `rel="canonical" href="` + canonical + `"`,
		`id="quick-start"`, `id="contracts"`, `id="tests"`, `id="toolchain"`,
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("missing guide content %s", want)
		}
	}
	if regexp.MustCompile(`(?i)guide\.md|rattler|http-equiv="refresh"`).MatchString(guide) {
		t.Error("guide must stay self-contained")
	}
	if !strings.Contains(home, `href="`+canonical+`">Language guide`) ||
		!strings.Contains(home, `href="`+canonical+`#quick-start">Quick start`) ||
		!strings.Contains(read(t, "docs/sitemap.xml"), "<loc>"+canonical+"</loc>") {
		t.Error("missing guide entry point")
	}
	for _, link := range regexp.MustCompile(`href="(/?)#([^"]+)"`).FindAllStringSubmatch(guide, -1) {
		target := guide
		if link[1] == "/" {
			target = home
		}
		if !strings.Contains(target, `id="`+link[2]+`"`) {
			t.Errorf("missing section for %s", link[0])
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
		`IP Prefix example</a> © 2026 glebvmx`, "forward/specs/Lib.antt#L44-L45", "forward/specs/Lib.antt#L47-L48",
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
      document.getElementById("incoming").textContent === String(n) &&
      document.getElementById("decision").textContent === (n < 2 ? "Drop" : "Forward") &&
      document.getElementById("outgoing").textContent === (n < 2 ? "—" : String(n - 1)) &&
      [...document.querySelectorAll("[data-hops]")].every(button =>
        button.getAttribute("aria-pressed") === String(Number(button.dataset.hops) === n)) &&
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


// Render the homepage and guide in same-origin frames, including widths below
// the minimum desktop window size imposed by some Chrome versions.
func TestResponsiveLayout(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{"style.css", "example.js", "guide.js"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(read(t, "docs/"+file)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := `<!doctype html><html lang="en"><body><textarea hidden id="source">` + html.EscapeString(read(t, "docs/index.html")) + `</textarea><textarea hidden id="guide-source">` + html.EscapeString(read(t, "docs/guide.html")) + `</textarea><script>
const source = document.getElementById("source").textContent;
const initial = document.createElement("iframe");
initial.srcdoc = source.replace('<script src="./example.js" defer>', '<script type="text/plain">');
initial.onload = () => {
  const doc = initial.contentDocument;
  if (doc.getElementById("route").offsetHeight === 0 &&
      doc.getElementById("trace").offsetHeight === 0 &&
      doc.querySelector("pre").offsetHeight > 0) {
    initial.dataset.fallback = "visible";
  }
};
document.body.appendChild(initial);

const widths = [320, 390, 430, 768, 1440];
for (const width of widths) {
  const frame = document.createElement("iframe");
  frame.width = width;
  frame.height = 900;
  frame.srcdoc = source;
  frame.onload = () => {
    const doc = frame.contentDocument;
    const root = doc.documentElement;
    if (root.scrollWidth <= root.clientWidth &&
        doc.getElementById("trace").offsetHeight > 0 &&
        doc.getElementById("route").offsetHeight > 0 &&
        [...doc.querySelectorAll(".editor, .file, pre, .presets, #trace, #route")].every(el =>
          el.scrollWidth <= el.clientWidth + 1) &&
        [...doc.querySelectorAll("nav a, footer a, .studies a")].every(a =>
          a.offsetWidth > 0 && a.getBoundingClientRect().right <= root.clientWidth + 1)) {
      frame.dataset.fits = width;
    }
  };
  document.body.appendChild(frame);

  const guide = document.createElement("iframe");
  guide.width = width;
  guide.height = 900;
  guide.srcdoc = document.getElementById("guide-source").textContent;
  guide.onload = () => {
    const doc = guide.contentDocument;
    const root = doc.documentElement;
    const slider = doc.getElementById("used");
    const buttons = [...doc.querySelectorAll("[data-used]")];
    if (buttons.length !== 4) return;
    const matches = n => {
      const expected = n > 8 ? "None" : "Some(" + (8 - n) + ")";
      return slider.valueAsNumber === n &&
        doc.getElementById("count").textContent === String(n) &&
        buttons.every(button => button.getAttribute("aria-pressed") === String(Number(button.dataset.used) === n)) &&
        doc.getElementById("result").value === "free_slots(8, " + n + ") → " + expected &&
        doc.querySelectorAll(".occupied").length === Math.min(n, 8) &&
        doc.querySelectorAll(".chosen").length === 1 &&
        doc.getElementById(n > 8 ? "invalid" : "valid").classList.contains("chosen") &&
        root.scrollWidth <= root.clientWidth &&
        [...doc.querySelectorAll("pre, #queue")].every(el => el.scrollWidth <= el.clientWidth + 1);
    };
    if (doc.getElementById("queue").offsetHeight === 0 || !matches(6)) return;
    for (let n = 0; n <= 10; n++) {
      slider.value = n;
      slider.dispatchEvent(new Event("input", {bubbles:true}));
      if (!matches(n)) return;
    }
    for (const button of buttons) {
      button.click();
      if (!matches(Number(button.dataset.used))) return;
    }
    guide.dataset.checked = width;
  };
  document.body.appendChild(guide);
}
</script></body></html>`
	path := filepath.Join(dir, "layout.html")
	if err := os.WriteFile(path, []byte(check), 0600); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []string{"light", "dark"} {
		args := []string{"--headless", "--disable-gpu", "--user-data-dir=" + t.TempDir()}
		if theme == "dark" {
			args = append(args, "--force-dark-mode")
		}
		out, err := exec.Command("google-chrome", append(args, "--dump-dom", "file://"+path)...).Output()
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), `data-fallback="visible"`) {
			t.Errorf("check static example before script initialization in %s mode", theme)
		}
		for _, width := range []int{320, 390, 430, 768, 1440} {
			if !strings.Contains(string(out), fmt.Sprintf(`data-checked="%d"`, width)) {
				t.Errorf("check guide layout and queue controls in %s mode at %dpx", theme, width)
			}
			if !strings.Contains(string(out), fmt.Sprintf(`data-fits="%d"`, width)) {
				t.Errorf("check layout in %s mode at %dpx", theme, width)
			}
		}
	}
}

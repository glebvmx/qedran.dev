# Qedran ∎

A systems programming language with formal verification.

The [English](https://glebvmx.github.io/qedran.dev/) and
[Russian](https://glebvmx.github.io/qedran.dev/ru/) pages are served from
`docs/` on the main branch by GitHub Pages. There is no build step.
Open `docs/index.html` locally to preview the site.

Qedran is an independent research project derived from Anthropic’s Rattle.
It has no official affiliation with Anthropic. The [language repository](https://github.com/glebvmx/rattler)
and the linked historical articles still use the name Rattler.

The [logo](https://github.com/glebvmx/rattler/blob/85628351e7898becb679b33a164eec7535bf0a24/docs/brand/rattler.png)
is preserved byte for byte. The [example](https://github.com/glebvmx/rattler/blob/85628351e7898becb679b33a164eec7535bf0a24/rattle/tests/programs/separate/a/src/lib.rt#L23-L29)
is © 2026 Anthropic PBC. The slider illustrates the conditional in JavaScript.
The proof is linked separately. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

Run `go test site_test.go` with Google Chrome on PATH to check both pages.
The test opens the files in headless Chrome, checks the rendered example,
local links, language metadata, sitemap entries and the original logo digest.
The site and these checks require no deployment credentials.

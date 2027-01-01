# Qedran ∎

A systems programming language with formal verification.

The [Qedran website](https://glebvmx.github.io/qedran.dev/) is English-only.
GitHub Pages serves `docs/` from the main branch without a build step.
Open `docs/index.html` locally to preview the site. The former language-specific
address redirects to the homepage and is excluded from the sitemap.

Qedran is an independent research project derived from Anthropic’s Rattle.
It has no official affiliation with Anthropic. The [language repository](https://github.com/glebvmx/rattler)
and the linked historical articles still use the name Rattler.

The [logo](https://github.com/glebvmx/rattler/blob/85628351e7898becb679b33a164eec7535bf0a24/docs/brand/rattler.png)
is preserved byte for byte. The [example](https://github.com/glebvmx/rattler/blob/85628351e7898becb679b33a164eec7535bf0a24/rattle/tests/programs/separate/a/src/lib.rt#L23-L29)
is © 2026 Anthropic PBC. The slider illustrates the conditional in JavaScript.
The proof is linked separately. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

Run `go test site_test.go` with Google Chrome on PATH to check the site.
The tests check the rendered example in headless Chrome,
local links, the legacy redirect, the sitemap and the original logo digest.
The site and these checks require no deployment credentials.

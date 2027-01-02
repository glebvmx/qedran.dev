<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/brand/vertical-dark.svg">
    <img src="docs/brand/vertical-light.svg" width="224" alt="QEDRAN — Quod Erat Demonstrandum.">
  </picture>
</p>

# Designed for AI. Verified by mathematics.

AnTT checks specific properties under stated assumptions. Full compiler correctness remains open.

The [Qedran website](https://qedran.dev/) is English-only.
Cloudflare Pages publishes the static files in `docs/` from `main`. The site needs no build step.
Open `docs/index.html` locally to preview the site. The former language-specific
address redirects to the homepage and is excluded from the sitemap.

Qedran is an independent research project derived from Anthropic’s Rattle.
It has no official affiliation with Anthropic. The [language repository](https://qedran.dev/source) contains the compiler and proof assistant.
The [Qedran language guide](https://qedran.dev/guide) lives in `docs/guide.html`. Its interactive queue models the example in JavaScript. The site also covers
networking libraries, pinned proofs and articles about language design.

The [original logo](docs/original-logo.png) is preserved byte for byte.

The [IP Prefix example](https://github.com/glebvmx/ip-prefix/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/forward/src/lib.rt#L8-L12) is © 2026 glebvmx,
licensed under Apache-2.0 and reformatted for the web. The JavaScript
slider illustrates the counter rule for all 256 byte values. The
[AnTT lemmas](https://github.com/glebvmx/ip-prefix/blob/397571a1da4f6f0c2d7cf5c7e5502a5d9ded92d0/forward/specs/Lib.antt#L44-L48) describe expiry and decrement.
The browser performs no proof checks. See [LICENSE](LICENSE) and [NOTICE](NOTICE).

Run `go test site_test.go` with Google Chrome on PATH to check the site.
The tests check the rendered example in headless Chrome,
local links, the legacy redirect, the sitemap and the original logo digest.
The site and these checks require no deployment credentials.

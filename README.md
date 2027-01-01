# Qedran ∎

A systems programming language with formal verification.

The [Qedran website](https://qedran.dev/) is English-only.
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

## HTTPS renewal

[GitHub Pages](https://docs.github.com/en/pages/getting-started-with-github-pages/securing-your-github-pages-site-with-https)
manages certificate issuance and renewal. Keep the apex and `www` records
in Cloudflare set to DNS only so that both names reach Pages directly.

The [Pages TLS workflow](https://github.com/glebvmx/qedran.dev/actions/workflows/tls.yml)
checks both live endpoints on Mondays at 04:23 UTC and on manual dispatch.
It reports the issuer and expiry after each successful handshake. The first
weekly check with 30 days or less remaining posts a warning in Actions.
An invalid certificate, a failed connection or 14 days or less remaining
fails the run. A warning alone does not mean renewal failed.

On failure, check both records and the domain status in **Settings → Pages**.
After resolving the issue, rerun **Pages TLS** or run `go test -count=1 -v tls_test.go`.
The check has read-only access and needs no Cloudflare credentials.

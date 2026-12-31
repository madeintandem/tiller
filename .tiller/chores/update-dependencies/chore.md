# Update dependencies and clear open security advisories

## What

Bring every dependency this repository pins up to the newest release that has cleared the project's ten-day release-age window, as of 2026-12-31:

- the Go modules in `go.mod`
- the console packages in `ui/`, with `ui/dist` and the third-party notices rebuilt
- the docs site packages in `site/`, and the screenshot tooling in `site/screenshots/`
- the video pipeline packages in `videos/`
- the [GitHub Actions](https://docs.github.com/en/actions) the workflows pin, and the [GoReleaser](https://goreleaser.com/) version the release workflow and the dry-run recipe share

Clear every open advisory in those packages. Where a direct dependency still asks for a vulnerable version of something beneath it, override that one package to a patched release, scoped to the dependency that needs it.

[Pagefind](https://pagefind.app/) stays at 1.5.2. Its search WebAssembly carries GPL-covered code, so a newer version needs its own corresponding-source archive published as a release before the site can build with it. That is separate work.

## Why

`npm audit` reports 8 vulnerable packages in `site/` (6 high, 2 moderate) and 13 in `videos/` (1 critical, 9 high, 3 moderate). The critical one is remote code execution through a network-exposed [Vite](https://vite.dev/) development server. [Dependabot](https://docs.github.com/en/code-security/dependabot) has opened PRs 44 to 47 for three of these packages, but none of them reaches the `domutils` advisories in `site/` or the `ws` and `zod` advisories in `videos/`.

The GoReleaser update redacts fine-grained GitHub tokens from its output, and the release job handles one. It also changes the generated [Homebrew](https://brew.sh/) cask to write `zap :not_required`, which raises the oldest Homebrew that can install Tiller from 5.1.14 to 7.0.11.

## Done when

- `npm audit` reports no vulnerabilities in `ui/`, `site/`, `site/screenshots/`, and `videos/`, and `govulncheck ./...` reports none for the Go module.
- No updated package was published after 2026-12-21, and Pagefind is still 1.5.2.
- The build, tests, and lint gates pass, and the console and `videos/` test suites pass.
- Rebuilding `ui/` and `site/` on Node 22 leaves the committed bundle, notices, and fonts unchanged.
- A GoReleaser snapshot release succeeds on the pinned version, and `.goreleaser.yaml` states the new minimum Homebrew.

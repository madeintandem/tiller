# Copy does not name Tiller as a human-centered software factory

## What

Adopt the positioning line "Tiller - a human-centered software factory"
wherever copy identifies Tiller in a line, and define the phrase once on the
homepage and once in the README.

Three pieces of copy carry it:

- Tagline: "Tiller - a human-centered software factory".
- Description: "Tiller is a human-centered software factory: a team of people
  and coding agents shipping high-quality software fast, with a person making
  every call that matters."
- Defining passage: "A factory, because every piece of work moves through the
  same steps and the same checks. Human-centered, because a person signs off
  at each one." Its wording is matched to the real workflow steps when it is
  written.

By developer ruling on 2026-11-30 the tagline sits with the existing headline
and does not replace it. The homepage h1 stays "Your team and your agents,
shipping software you'd put your name on.", with "A human-centered software
factory" as a small label above it and in the title tag. The README keeps its
lead the same way, with the tagline under the logo.

"Factory" is used as a noun only, with no assembly-line imagery, since the
site already carries a nautical metaphor.

Out of scope: the generated agent orientation (`internal/gen/orientation.go`),
which is instruction rather than marketing and costs a generation bump; the
specs under `docs/spec/`; the homepage section headlines; re-rendering the v1
video; and the GitHub About text and topics, which the developer sets by hand.

## Why

The developer avoided "software factory" because the label is everywhere, and
ruled on 2026-11-30 that avoiding it costs more than it saves: the phrase is
the familiar name for this category, and a reader who does not see it has to
work out what Tiller is. "Human-centered" states what sets Tiller apart inside
that category, that a person makes the calls. The phrase is absent from the
repo today, and the current one-liner ("Tiller helps a team of people and
coding agents deliver high-quality software fast, with the confidence to ship
it") names no category at all.

Left bare, "factory" reads as lights-out automation, which contradicts
"gatekeeper, not an orchestrator". The defining passage exists to turn that
reading into the pitch.

## Done when

- `site/src/pages/index.astro`: the `<title>` and `og:title` carry the
  tagline; the meta description and lede carry the new description; the
  social image alt text matches; "A human-centered software factory" shows as
  a small label above the unchanged h1; the defining passage appears in the
  "How it fits together" section. Text and one label only, no layout change.
- `site/screenshots/social-preview.html` carries the same line and the link
  preview PNG is re-rendered from it.
- The Starlight description in `site/astro.config.mjs` is the new description.
- `site/src/content/docs/concepts.md` opens with one sentence naming the
  category before the existing mental model.
- `README.md` has the tagline under the logo, the new description as its first
  paragraph, and the defining passage in "Where it fits".
- `AGENTS.md` describes Tiller with the new framing in place of "opinionated
  SDLC workflow tool".
- The root command's Short and Long help in `internal/cli/root.go` use the new
  framing, and `docs/tiller-commands.md`, the generated site CLI page, and any
  test that echoes the help text agree with it.
- The cask description in `.goreleaser.yaml` reads "Human-centered software
  factory for teams and AI coding agents".
- `docs/tiller-overview.html` and `CONTRIBUTING.md` are checked, and any line
  there that identifies Tiller uses the new framing.
- No remaining copy in the surfaces above identifies Tiller with the old
  one-liner.
- The site builds and the Go tests pass.

# Give walkthrough output an ignored, unserved home

## Approach

Make `.tiller/walkthroughs/` a place generated files can sit without reaching git, search, or the console. Nothing here creates the directory.

1. In `internal/cli/gitignore.go`, append a fifth group to `tillerIgnoreGroups` with a one-line comment saying the directory holds generated walkthrough output that is local and never committed, and the pattern `/.tiller/walkthroughs/`. Append it. Do not insert it among the first three groups, because `tiller init` seeds exactly those.
2. In `internal/corpus/corpus.go`, skip the directory in `WalkLimited` the way the `usage` directory is skipped, and make `Servable` return false for `.tiller/walkthroughs` and any path beneath it. Keep one small unexported helper that both call, so the name is written once.
3. Update `docs/spec/artifact-schema.md` to describe the directory beside the other local files, and add its row to the table in `docs/spec/distribution.md`, section "What Tiller places on a machine".

## Reuses

- `tillerIgnoreGroups` at `internal/cli/gitignore.go:19` and `upsertIgnoreGroups` in the same file already add missing patterns without rewriting existing lines. `internal/cli/project_refresh.go:124` applies them for join, upgrade, and migrate, so no caller changes.
- `seededGitignore` at `internal/cli/init.go:485` renders `tillerIgnoreGroups[:3]`, which is why the new group is appended.
- The `usage` skip at `internal/corpus/corpus.go:127` is the pattern for a named directory the walk never enters.
- `Servable` at `internal/corpus/corpus.go:45` is the single admission policy for what the console may serve, and its comment says the walk applies the same rule.
- `Retired` at `internal/corpus/corpus.go:31` shows the existing shape for a named coordinate and everything beneath it.

Searched `internal/corpus`, `internal/serve`, and `internal/search` for a second walker over `.tiller`: none found. `internal/corpus` is the one reader.

## Surfaces

- `internal/cli/gitignore.go`
- `internal/corpus/corpus.go`
- `docs/spec/artifact-schema.md`
- `docs/spec/distribution.md`

## Tests

- In `internal/cli/gitignore_test.go`, named with the prefix `TestWalkthroughIgnore` for criterion C4: upserting into a `.gitignore` that lacks the pattern appends the group's comment and pattern and leaves every existing line as it was; upserting twice equals upserting once; a `.gitignore` that already ignores `.tiller/walkthroughs/` gains nothing; the seeded init file does not contain the pattern.
- In `internal/corpus/corpus_test.go`, named with the prefix `TestWalkthroughOutput` for criterion C5: a Markdown file under `.tiller/walkthroughs/<key>/` is not visited by `Walk`; `Servable` is false for that file, for the directory itself, and true for a sibling such as `.tiller/reviews/x.md`; a file under the directory whose bytes the walk would otherwise reject as not displayable does not fail the walk.

Run each criterion's command from the repository root and confirm it selects only its tests.

## Edge cases

- The walk fails the whole read on a symlink, a non-regular Markdown file, or undisplayable bytes. Generated output is the most likely place for such a file, so the skip must happen before those checks, at the directory, as the `usage` skip does.
- `Servable` is lexical and answers the same whether or not a file exists. Keep it that way: no filesystem read.
- A file named `walkthroughs.md` directly under `.tiller/`, or a `walkthroughs` directory deeper in the tree such as under an epic, is not the output home and must stay servable. Match the top-level directory only.
- A developer who already ignores `.tiller/walkthroughs` without the trailing slash or leading slash is covered by `gitignoreCovers`. Confirm with a test case and do not add a second line.
- Open fact for this task to determine: whether any drift check or working-tree fingerprint enumerates untracked files under `.tiller/` by walking the directory instead of asking git. Read `internal/vcs` for `DirtyUnder` and the fingerprint used by `check`. If one walks the directory, it must skip this path too, and that change belongs in this task.

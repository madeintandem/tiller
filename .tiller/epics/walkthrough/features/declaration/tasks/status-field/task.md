# Report the walkthrough declaration in status

## Approach

Carry the declaration into the project summary so the walkthrough skill can read one object.

1. In `internal/views/summary.go`, add a `WalkthroughInfo` type with JSON fields `up`, `down`, `environments`, `shared_store`, `valid`, and `problems` (omitted when empty). Add `Walkthrough *WalkthroughInfo` to `ProjectSummary` with tag `walkthrough,omitempty`.
2. In `Summary`, fill it from `t.Manifest.Walkthrough` when that pointer is non-nil. `Environments` is always a non-nil slice so it marshals as `[]`. `Valid` is true when `Problems()` returns none, and `Problems` carries those messages unchanged.
3. In `renderStatusHuman` in `internal/cli/status.go`, print one line when the summary carries the object: `Walkthrough: declared`, or `Walkthrough: declared but invalid; run tiller check readiness`. Print nothing when it is absent, following the show-only-what-is-there rule the function already applies to its other optional lines.
4. Update `docs/spec/cli-surface.md` where status JSON is described, and `docs/tiller-commands.md` under status.

`internal/views` performs no I/O, and this stays true: the summary reads the already-loaded manifest.

## Reuses

- `ProjectSummary` at `internal/views/summary.go:15` and `Summary` at line 284 are the one place the status payload is built. `runStatusSummary` at `internal/cli/status.go:291` emits it for the CLI, and `internal/serve/serve.go:69` returns the same summary from the console's status endpoint, so both gain the field with no further change.
- `WalkthroughBlock.Problems` from `walkthrough/declaration/manifest-block` (T-7k4vsp) supplies validity and the messages. This task depends on it and does not validate anything itself.
- `renderStatusHuman` at `internal/cli/status.go:323` already prints optional lines only when their data is present, for example the order line and the uncommitted-state line.
- The `Order` field's comment at `internal/views/summary.go:35` documents the additive, omitted-when-absent convention this field follows.

## Surfaces

- `internal/views/summary.go`
- `internal/cli/status.go`
- `docs/spec/cli-surface.md`
- `docs/tiller-commands.md`

## Tests

All named with the prefix `TestWalkthroughStatus`, since criterion C3 selects by it:

- In `internal/views/summary_test.go`: a tree whose manifest declares a valid block yields the object with every field and `valid` true; an invalid block yields `valid` false and the problems; a manifest with no block yields a nil field; the marshalled JSON of an undeclared summary contains no `walkthrough` key; `environments` marshals as `[]` when none are declared.
- In `internal/cli`: the human rendering prints each of the two lines for the matching summary and no walkthrough line for an undeclared one, and `status --json` on a scratch project with a declared block carries the object.

Run the criterion's command from the repository root and confirm it selects only these tests.

## Edge cases

- The summary must not print the `up` and `down` commands in human output. They are in the JSON for the agent, and a long command would crowd the status block.
- An undeclared project's JSON envelope must be byte-identical to before. A struct value instead of a pointer would emit an empty object, so the field stays a pointer.
- The site's CLI reference is generated from `docs/tiller-commands.md`. Open fact for this task to determine: whether the generated page is committed and must be regenerated in this change, or is built at publish time. Read `site/AGENTS.md` and the site's build script to tell.

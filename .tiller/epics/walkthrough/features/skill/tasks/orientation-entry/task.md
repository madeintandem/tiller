# Name the walkthrough skill in orientation at generation 65

## Approach

Change the generated orientation text so every managed project's front door knows the skill, and move the generation.

In `internal/gen/orientation.go`:

1. Set `orientationSchemaGen` to 65 and add a history comment line above it: generation 65 adds the walkthrough skill, an explicitly requested walkthrough of built work on throwaway data that records nothing.
2. Change "serves eleven skills" to "serves twelve skills" and add a `walkthrough` entry to the list between `code-review` and `upgrade`, in the list's existing style: the trigger, what it does, and where it stops.
3. Add a paragraph after the code-review routing paragraph: an explicit request for a walkthrough of one feature, epic, bug, or tweak, to set up the walkthrough harness, or to take a walkthrough down goes directly to `tiller guide walkthrough`, outside the ranked list. It authorizes only that request. A normal next-work request or completed step does not trigger it.
4. In the Readout rule, add the sentence that `walkthrough` is not a lifecycle seam, its reply ends with its stops, and there is no `tiller readout walkthrough`, matching the three sentences already there.
5. In the rule that lifecycle reasoning ends by recording through a command, add the walkthrough's exception: it writes only under `.tiller/walkthroughs/`, and at setup only the project's own harness, and records nothing in Tiller.
6. In "Where things live", add `walkthroughs/` as local, gitignored, generated output.

Then update the skill so its pointers may use the new text, if the previous task left any pointer waiting on it.

## Reuses

- `orientationSchemaGen` at `internal/gen/orientation.go:56` and the history comments above it are where the generation and its one-line reason live.
- The three request-routing paragraphs beginning at `internal/gen/orientation.go:447` (design-brief), line 458 (code-review), and line 464 (upgrade) are the pattern for the new paragraph.
- The skill list beginning at `internal/gen/orientation.go:707` is where the entry goes.
- `refuseNewerOrientation` in `internal/cli/project_refresh.go` and `staleOrientationGap` in `internal/core/readiness/readiness.go` read the generation through `gen.OrientationGeneration()`, so they follow the constant with no change.

## Surfaces

- `internal/gen/orientation.go`
- `internal/gen/orientation_test.go`
- `internal/skills/walkthrough/SKILL.md`, only if a pointer was left waiting

## Tests

In `internal/gen/orientation_test.go`:

- `TestOrientationGeneration65` (criterion C4), following `TestOrientationGeneration64` at line 348: the stamp reads 65. Keep the older generation tests that assert text still present, and change the one that asserts the number 64 so it no longer pins the current generation.
- `TestOrientationWalkthrough...` (criterion C4): the text says twelve skills, lists `walkthrough`, carries the routing paragraph, names it in the Readout rule, and names the directory under "Where things live".
- Update the two assertions of "serves eleven skills" at lines 54 and 73.

Run the criterion's command from the repository root and confirm it selects only these tests. Then run the whole `internal/skills` and `internal/gen` packages, because the skills tests read orientation.

## Edge cases

- The header's literal prefix is a parse contract across generations. Change only the number.
- A managed project on generation 64 will report stale orientation after its developer installs the new binary, until they run `tiller upgrade --project-only`. That is the designed behavior and needs no code.
- Tests elsewhere that build an orientation fixture at "the current generation minus one" derive it from `gen.OrientationGeneration()` and keep working. Open fact to determine by running the suite: whether any test hard-codes 64 outside `internal/gen`. A search found none in `internal/cli` or `internal/core`, and the full run confirms it.
- This repository's own `.tiller/orientation.md` is written by the released binary. Do not regenerate it here with a locally built binary.
- If another change has already taken generation 65 by the time this task starts, take the next free number and rename the test to match.

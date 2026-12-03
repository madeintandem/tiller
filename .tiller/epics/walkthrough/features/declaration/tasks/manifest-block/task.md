# Parse and validate the walkthrough manifest block

## Approach

Add an optional `walkthrough` block to the manifest and a validation that reports problems without refusing a load.

1. Create `internal/store/walkthrough.go`. `manifest.go` is 698 lines, so the new type gets its own file. Define `WalkthroughBlock` with `Up` and `Down` strings, `Environments []string`, and `SharedStore bool`, with YAML tags `up`, `down`, `environments`, `shared_store`.
2. Add `Walkthrough *WalkthroughBlock` with tag `walkthrough,omitempty` to `Manifest`. A pointer distinguishes an absent block from an empty one.
3. Add `(b *WalkthroughBlock) Problems() []string`. It returns one plain message per problem, in a fixed order: blank `up`, blank `down`, then each offending environment in list order. A nil receiver returns nil. An environment is refused when, after `strings.TrimSpace` and `strings.ToLower`, it is empty, `production`, or `prod`.
4. Add the reason constant `ReasonInvalidWalkthrough = "invalid_walkthrough"` beside the existing reasons.
5. In `Manifest.Gaps`, append one `*EnvError` per problem with code 3 and that reason, after the events check, so `tiller check readiness` lists them.
6. Do not validate in `ParseManifest`. Loading must succeed with an invalid block.
7. In `internal/cli/init.go`, add a commented example of the block to the manifest template, after the `drift` block, in the template's existing comment style.
8. Update `docs/spec/artifact-schema.md`, section "The root manifest: `tiller.yml`": the block, its four fields and which are required, the production refusal, that it is reported through readiness and status and refuses no command, and that it needs no schema migration. Add `invalid_walkthrough` wherever `docs/spec/cli-surface.md` lists readiness gaps.

## Reuses

- `EventsBlock.Validate` at `internal/store/manifest.go:135` is the pattern for an optional block that validates itself and returns an `*EnvError` with a reason constant. This task follows its shape but returns every problem, since the status field needs the full list.
- `Manifest.Gaps` at `internal/store/manifest.go:537` already collects readiness gaps in a stable order and appends the events check at line 592. The new gaps are appended the same way.
- The reason constants near `internal/store/manifest.go:61` are where `ReasonInvalidWalkthrough` belongs.
- `ParseManifest` at `internal/store/manifest.go:313` unmarshals with `yaml.Unmarshal` at line 340, which is not strict, so the new field needs no parser change and an older binary ignores the block.
- The manifest template in `internal/cli/init.go` (the `fmt.Sprintf` beginning at line 416) already carries commented optional settings such as `requires_tiller` at line 426.

Searched for an existing walkthrough or smoke-test setting in `internal/store` and `internal/cli`: none found.

## Surfaces

- `internal/store/walkthrough.go` (new)
- `internal/store/manifest.go`
- `internal/cli/init.go`
- `docs/spec/artifact-schema.md`
- `docs/spec/cli-surface.md`

## Tests

In a new `internal/store/walkthrough_test.go`, all with names beginning `TestWalkthroughBlock` or `TestWalkthroughValidation`, since criteria C1 and C2 select tests by those prefixes:

- `TestWalkthroughBlock...`: a manifest with a full block loads and exposes each field; a block with only `up` and `down` loads with empty environments and `shared_store` false; a manifest with no block loads with a nil `Walkthrough`.
- `TestWalkthroughValidation...`: table-driven over blank `up`, blank `down`, a blank environment, and `production`, `Production`, ` PROD ` as environments, asserting the exact problem list; a valid block yields no problems; `Gaps` carries one `invalid_walkthrough` entry per problem; `LoadManifest` returns no error for an invalid block.
- In `internal/core/readiness`, one `TestWalkthroughValidation...` test showing the gap reaches `tiller check readiness` output, using that package's existing fixtures.
- An init test asserting the written manifest carries the commented example and still parses.

Before relying on the criteria commands, run each from the repository root and confirm the output lists only the tests named for it.

## Edge cases

- `walkthrough:` with no value unmarshals to a nil pointer and reads as undeclared. That is correct: nothing was declared.
- `walkthrough: {}` is a present, invalid block with two problems. It must not read as undeclared.
- `environments: staging` as a scalar, or `shared_store: yes-please`, fails the manifest parse with the YAML library's own error, as any wrongly typed field does today. Do not add a custom decoder to soften it.
- An environment such as `production-eu` is accepted. The check refuses two exact names, and the feature narrative says so.
- Open fact for this task to determine: whether the readiness package's fixtures load a manifest from disk or construct one in memory, which decides whether the readiness test writes a `tiller.yml` or builds a `Manifest`. Read `internal/core/readiness/readiness_test.go` before writing it.

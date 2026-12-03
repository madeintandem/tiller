# Write the walkthrough skill and add it to the catalog

## Approach

Write the skill text and register it. The behavior it must state is the whole of the Behavior section of `feature.md` except the Orientation subsection, which belongs to `walkthrough/skill/orientation-entry` (T-zgs8sg).

1. Create `internal/skills/walkthrough/SKILL.md`. Frontmatter: `name: walkthrough` and a single-line plain-scalar `description` that begins "Use only when the developer explicitly asks" and names the three requests. The body opens with the same orientation-assumption paragraph every skill opens with.
2. Sections, in this order: Trigger, Reasoning, Choreography, Recovery, Hand-off. No Readout section.
   - **Trigger**: the three explicit requests, what does not trigger the skill, and that it authorizes nothing else.
   - **Reasoning**: subsections for the two parts (harness and scenario) and why the split exists, the harness contract, deriving stops from the contract, the scenario rules, the stops, and findings. State each refusal as a rule with its reason, in the house style of the other skills.
   - **Choreography**: one fenced block per request showing the exact commands in order. The walkthrough block starts with `tiller status --json` and the refusal, then `tiller show` and `tiller status <noun> <node>` reads to resolve the node and its contract, then the harness commands with their appended arguments.
   - **Recovery**: point at **Recovery protocol** in orientation for Tiller refusals. For the harness: a failed `up` is reported in full with no walkthrough, and the skill does not retry by changing the harness during a walkthrough request.
   - **Hand-off**: what each request ends with, that attest and every approval stay the human's, and that findings go out to `capture`.
3. In `internal/skills/skills.go`, add `walkthrough/SKILL.md` to the embed directive and `"walkthrough"` to `order` between `"code-review"` and `"upgrade"`. Update the package comment's count and add one sentence describing the skill.
4. Update the tests that enumerate the catalog or the request-only skills (see Tests).

Write the text plainly: concrete, direct, no em dashes, and no harness-specific tool names. Point at orientation labels for shared rules and do not restate them.

## Reuses

- `internal/skills/design-brief/SKILL.md` and `internal/skills/code-review/SKILL.md` are the two existing request-only skills with their own deliverable and no Readout section. Follow their Trigger wording for "does not trigger" and "authorizes only", and `code-review`'s handling of a deliverable that ends the reply.
- `internal/skills/capture/SKILL.md` owns the shelf contract shapes. The Findings rules point at `tiller guide capture` and restate none of it.
- The embed directive at `internal/skills/skills.go:39` and `order` at line 45 are the only registration points. `Lookup` panics on a listed skill whose file is missing, so the two must change together.
- `gen.SkillShim` in `internal/gen/join.go` builds the shim from the catalog name and description. No shim code changes.
- `skillStages` in `internal/usage/markers.go` maps some skills to a report stage. `design-brief` and `upgrade` are absent from it, and `walkthrough` is left absent too.

Searched `internal/skills` for an existing statement of the harness contract or of synthetic-data rules: none found.

## Surfaces

- `internal/skills/walkthrough/SKILL.md` (new)
- `internal/skills/skills.go`
- `internal/skills/skills_test.go`
- `internal/skills/instruction_contract_test.go`

## Tests

In `internal/skills`, in a new `walkthrough_test.go` unless a test must sit beside the table it extends:

- `TestWalkthroughSkillCatalog...` (criterion C1): `Names()` has twelve entries with `walkthrough` between `code-review` and `upgrade`; the skill has the five sections and no `## Readout`; `gen.SkillShim` for it parses as valid YAML frontmatter and `gen.OwnsSkillShim` recognizes it.
- `TestWalkthroughSkillRules...` (criterion C2): one assertion per rule listed in C2, each pinning a short phrase that carries the rule, not a whole paragraph, so a rewording that keeps the rule does not fail.
- `TestWalkthroughSkillMatchesTheBinary...` (criterion C3), in `instruction_contract_test.go` beside the other contract tests: marshal a `views.ProjectSummary` built from a manifest with a walkthrough block and assert the JSON keys the skill names (`walkthrough`, `valid`, `problems`, `environments`, `shared_store`) are present; assert the output path the skill names equals the pattern the binary ignores.
- Update `TestNamesAreTheShippedSkills` at `internal/skills/skills_test.go:27` for the twelfth name.
- The existing whole-catalog tests (`TestSkillsHaveFivePartAnatomy`, `TestSkillsAreNeutralProse`, `TestEverySkillAssumesOrientation`, `TestSkillPointersNameOrientationLabels`, `TestGuidePointersNameExistingHeadings`, `TestSkillFrontmatterAndGeneratedShimsAreValidYAML`) loop over `Names()` and must pass for the new skill unchanged.

Run each criterion's command from the repository root and confirm it selects only its tests.

## Edge cases

- The ignored pattern lives in `internal/cli` as an unexported variable, and `internal/cli` imports `internal/skills` (`internal/cli/guide.go:9`), so a skills test cannot import it. Open fact for this task to determine: whether to move the path into a small package both can import, or to assert the literal path in both places with a comment tying them. Prefer the second unless a third place needs it.
- `TestSkillPointersNameOrientationLabels` fails a skill that points at an orientation label that does not exist. Point only at labels present in generation 64, since the orientation change lands in the next task.
- Any other test that lists the request-only skills by name, or asserts which skills lack a Readout section, needs the new name. Open fact to determine by reading: search `skills_test.go` for `"upgrade"` and `design-brief` in slice literals and update each list that enumerates request-only skills.
- The skill must not name a store technology, a web framework, or a language. Examples in the text stay generic ("the application's database or on-device store").
- Question Q-d1afnt is open. Write the harness contract without assuming a web application: `address` is "what the developer opens". If the answer arrives before this task starts, fold it into this text.
- The skill tells the agent to read `<up> --help`. A harness written before this contract existed may not answer it. The skill treats a harness that does not document its scenario format as not set up, and points to the setup request.

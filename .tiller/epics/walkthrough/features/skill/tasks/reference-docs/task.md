# Document the walkthrough skill and correct the skill counts

## Approach

Bring the specs, the command reference, the README, and the site into agreement with the catalog and orientation once both have changed.

1. `docs/spec/skill-set.md`:
   - Add a `### walkthrough` section under "The skills", between `code-review` and `upgrade`, in the shape of its neighbors: the trigger, the three requests, what it refuses, the harness contract in brief, and its deliverable.
   - In "The anatomy of a skill", the sentence listing the three skills that run only on request and replace the readout becomes four, naming the walkthrough's deliverable.
   - Update the catalog sentence under "The skills" that counts dispatch, seam, and request-only skills.
   - Add the walkthrough's durable decisions to "Decisions settled so far": on demand and uncommitted, safety in a committed per-project harness, isolation as the rule with shared-store tagging by human opt-in, data stores guaranteed and side effects not, no gate and no recorded state, synthetic data only.
   - Update the Status line's count and generation.
2. `docs/spec/distribution.md`, `docs/spec/cli-surface.md`, and `docs/tiller-commands.md`: change the current skill count to twelve and the orientation generation to 65 wherever they state current values, and add `walkthrough` to the list of named guides.
3. `README.md`, `site/src/content/docs/skills.md`, `site/src/content/docs/quickstart.md`, `site/src/content/docs/source-quickstart.md`, and `site/src/pages/index.astro`: change the count, and on the site skills page describe `walkthrough` among the skills that run only when asked.

Leave sentences that record history as they are, such as the settled decision that `upgrade` was the eleventh skill.

## Reuses

- The `design-brief`, `code-review`, and `upgrade` subsections of `docs/spec/skill-set.md` under "The skills" are the pattern for a request-only skill's section.
- The feature's `feature.md` Behavior section is the source for the walkthrough section. Summarize it. The spec should not grow a second copy of the skill text.
- The count appears at these places, found by searching the repository for "eleven": `README.md:60`, `docs/spec/distribution.md:5`, `:315`, `:348`, `:418`, `docs/spec/skill-set.md:5`, `:600`, `docs/spec/cli-surface.md:1076`, `docs/tiller-commands.md:3`, `site/src/content/docs/skills.md:14`, `site/src/content/docs/quickstart.md:7` and `:46`, `site/src/content/docs/source-quickstart.md:9`, and `site/src/pages/index.astro:660` and `:680`. `docs/spec/skill-set.md:654` is history and stays.

## Surfaces

- `docs/spec/skill-set.md`
- `docs/spec/distribution.md`
- `docs/spec/cli-surface.md`
- `docs/tiller-commands.md`
- `README.md`
- `site/src/content/docs/skills.md`
- `site/src/content/docs/quickstart.md`
- `site/src/content/docs/source-quickstart.md`
- `site/src/pages/index.astro`

## Tests

This task adds no Go tests. Criterion C7 is a rubric graded against these files.

Run `make test` and `make lint` regardless: the repository has checks that read the documents, including the release version check on documented versions and tests that name spec headings.

After editing, search the repository again for "eleven" and for "generation 64" and account for every remaining match as either history or out of scope.

## Edge cases

- The line numbers above were read before the two earlier tasks changed anything. Search again before editing and do not trust them.
- Several of these files state the current version stamp beside the count. Do not change a version number here. The release stamps it.
- The site home page says how many commands the binary has. This feature adds no command, so that number does not move.
- The as-is page `.tiller/design/as-is/skills-and-orientation.md` also says eleven skills and generation 64. It is a confirmed baseline doc and is not edited here. After this feature crosses to done, `tiller drift` reports it as `stale_design`, and `mend-drift` corrects it for the human to confirm again.
- Open fact for this task to determine: whether the site has generated pages committed alongside their sources that must be rebuilt in this change. Read `site/AGENTS.md` and `site/README.md`. If the site build rewrites unrelated files such as license notices, leave those rewrites out of the commit.
- If the open amendment for the shelved execute-with-review design has landed first and taken the twelfth place, every "twelve" here becomes "thirteen".

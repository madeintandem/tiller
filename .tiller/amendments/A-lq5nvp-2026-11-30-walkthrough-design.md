# Walkthrough: on-demand manual smoke-test skill

## Why

The source is a design settled on 2026-11-30, with fourteen rulings. It answers a need that first showed up on a managed project: after building features, the developer wants to click through the live screens on realistic records without maintaining a standing set of test data, and without stale records producing false bugs.

The design asks for one outcome: a developer names a node and is handed a walkthrough against a throwaway store. Everything in it serves that outcome, so it maps to one epic. The tree had no epics before this amendment, so there was no existing bounded outcome for the work to extend.

## What changes

One epic and two features, all held as drafts, and one question created at approval.

- **`walkthrough` (E-jh5ldi)**, a new epic. It is a distinct outcome, not an extension of existing work.
- **`walkthrough/declaration` (F-dgfk95)**. The `walkthrough:` manifest key, its validation, its field in `tiller status --json`, and the ignored output directory. This is the part of rulings 6, 12, and 13 that lives in the binary.
- **`walkthrough/skill` (F-zonir2)**. The twelfth skill and its three requests. It carries rulings 1 to 5, 7 to 11, and 14, and the skill half of 6 and 13.
- **A question**, on whether the first version covers mobile and local application targets. It blocks `walkthrough/skill` (F-zonir2).

Why two features and not one: the declaration has a crisp contract the binary can test (a key is accepted, production is refused, the field is reported, the directory is ignored), while the skill's contract is about guidance text and agent behavior. They are reviewed differently and the first is useful to land alone.

Source coverage:

| Section of the design | Carried by |
|---|---|
| The problem, the idea, what it does and refuses | `walkthrough` (E-jh5ldi), `walkthrough/skill` (F-zonir2) |
| The two parts (harness and scenario) | `walkthrough/skill` (F-zonir2) |
| Rulings 1 to 5, 7 to 11, 14 | `walkthrough/skill` (F-zonir2) |
| Rulings 6, 12, 13 | split: the key, validation, status field and ignored directory in `walkthrough/declaration` (F-dgfk95), the skill's use of them in `walkthrough/skill` (F-zonir2) |
| The declaration | `walkthrough/declaration` (F-dgfk95) |
| Left for the build: harness command interface | deferred to specify, named in `walkthrough/skill` (F-zonir2) |
| Left for the build: shared-store mechanics | deferred to specify, named in both features |
| Left for the build: mobile and local targets | the question |
| What building it would touch | surfaces recorded on both features. Spec and site documentation ride with each feature, not as separate work |

Nothing in the design is unmapped. No bug, chore, or tweak was filed from it.

Prerequisite and order: `walkthrough/skill` (F-zonir2) depends on `walkthrough/declaration` (F-dgfk95), recorded as a hard edge, because the skill reads the declaration to decide whether to refuse and writes into the directory that feature adds. The sibling order records the same sequence. There are no edges to other work.

Existing work is untouched. The other open amendment, for the shelved execute-with-review design, also proposes a twelfth skill. Whichever lands second becomes the thirteenth, and its narrative needs that correction then.

## What to watch

- **Two of the three items the design left open were not turned into questions.** The harness command interface and the shared-store mechanics are interface detail, so they are deferred to specify. Mobile scope became a question because it changes what the skill must promise. Reverse either call if you disagree.
- **Two details in the design go slightly past the rulings.** The key names in the declaration example are illustrative, and "orient never suggests it" was carried over from `code-review`. Both are named in the feature narratives as specify detail.
- **The skill's contract will be hard to bind to tests.** The catalog's tests pin wording. Whether a walkthrough is safe and correct shows only when an agent runs the skill against a real project with a real harness. Specify has to say how that is evidenced.
- **Tiller cannot verify a harness.** The safety of the whole design rests on a human reading each project's harness before declaring it. The skill's guidance has to make that review step impossible to skip.
- **Managed-project independence.** A harness is the project's own script. It must run without Tiller installed and must never call Tiller back.

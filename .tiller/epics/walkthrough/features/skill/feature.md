# The walkthrough skill

## Summary

A developer names a feature, epic, bug, or tweak and asks for a walkthrough. When this feature is done, the agent has a skill that tells it how to build synthetic records for that node's acceptance criteria in a throwaway store, start the application against it, and hand back an ordered list of stops, each with who to sign in as, a direct link, the state the record is in, what to look for, and the criteria it covers.

The skill is the twelfth in the catalog. It is explicitly invoked, in the family of `code-review` and `design-brief`: it ends with its own deliverable and is not a lifecycle seam. It writes no Tiller state.

## Behavior

In this increment the skill carries three requests.

**Set up the harness.** A separate explicit request. The skill reads the project's stack, writes a harness that provisions a prefixed store per checkout, refuses production and undeclared environments, runs a scenario it is handed, starts the application, and drops the store on teardown. It proves the harness by bringing an empty store up and down, lists the side effects it found in the project as information, and stops with the diff. It does not add the manifest declaration. The human adds it after reading the harness.

**Walk through a named node.** The skill refuses when the project has no declaration and directs the developer to setup. Otherwise it derives stops from the node's contract: a feature's criteria, every built feature under an epic in dependency order, or a bug's or tweak's fixed-when statement with its attached node's prose. A task, chore, or batch is refused. It runs against the current checkout and never switches branches. Records are synthetic, built through the application's own write paths, and never copied from an existing store unless the developer names one and authorizes it for that one walkthrough. The scenario creates throwaway accounts for real sign-in and reports the ids that make the links real. Output goes to the ignored walkthrough directory, stamped with the commit it was written against: the same commit reruns the scenario, a different commit rewrites it, and the data is rebuilt from nothing either way.

**Take it down.** One store per checkout stays up until the developer says so. A new request replaces the previous one.

The skill also carries the honesty rules. Criteria with no screen are listed with a reason. A state the application cannot legally reach is reported as unreachable, never forced. A stop that will visibly trigger a side effect says so. A problem the developer finds goes through `capture`, and the skill never fixes code.

Left out by ruling: any gate or record, a verb, a console surface, and isolation of side effects beyond data stores.

## Notes

Existing code this touches: a new directory under `internal/skills`, the catalog order and embed list in `internal/skills/skills.go`, the orientation text and its generation in `internal/gen/orientation.go`, and the tests that pin the catalog, the skill anatomy, and the orientation wording. `docs/spec/skill-set.md` gains the skill's section and settled decisions. The shim follows from the catalog.

Prerequisite: `walkthrough/declaration`. The skill reads the declaration from `tiller status --json` to decide whether to refuse, and writes into the ignored directory that feature adds.

Deferred to specify:

- The harness command interface: how the up command is handed the scenario file, and how it reports the application's address and the record ids back.
- How tagged records work under the shared-store opt-in, and how teardown shows it removes only its own.
- Whether orient may ever suggest the skill. The design says it never does, following `code-review`, and that point was carried over without a separate ruling.
- How the skill's instructions are verified, given that the catalog's tests pin wording and the behavior only shows when an agent runs it against a real project.

An open question holds this feature: whether the first version covers mobile and local application targets or web applications only. The answer changes what the harness contract in this skill has to promise.

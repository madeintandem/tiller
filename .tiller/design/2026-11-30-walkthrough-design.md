# Walkthrough (design)

Status: DESIGNED 2026-11-30. Not built. Fourteen decisions were opened in a design grill and all fourteen are ruled. Three build-time details are left open and listed at the end.

## The problem

A developer builds a set of features with Tiller. The tests are green and the evals pass. They now want to click through the screens they just built or changed, as a manual smoke test.

To do that they need records in particular states: a claim returned twice for correction, a reviewer with an empty queue, an account one day from expiry. Keeping a standing set of test records in all those states is more mental overhead than it is worth, and standing data goes stale. A screen that looks wrong because its records predate a migration costs an investigation and turns out not to be a bug.

The need first showed up on a client project. It applies to any project with screens.

## The idea

A skill, `/tiller-walkthrough`. The developer names a node. The agent reads that node's acceptance contract, invents records that put the application into the states the criteria describe, builds them in a throwaway data store, starts the application against that store, and returns an ordered list of stops.

A stop tells the developer who to sign in as, gives a direct link to the screen, names the state the record is in, says what to look for, and cites the acceptance criteria it lets them see.

When the developer is finished the store is dropped. Nothing is kept, so nothing has to be maintained.

## What it does and what it refuses

It does:

- Build synthetic records for one named feature, epic, bug, or tweak, drawn from that node's contract.
- Rebuild the data from nothing on every run.
- Run only through a harness the project committed and a human reviewed.
- Hand the developer real sign-in details and direct links.
- Say plainly which criteria got no stop, and why.

It refuses:

- To run in production, in any form.
- To write to a data store the harness did not create.
- To run at all on a project that has not declared a harness.
- To read from an existing data store, unless the developer names one and authorizes it for that one walkthrough.
- To add a sign-in shortcut to the application.
- To force a record into a state the application cannot legally reach.
- To record anything in Tiller. It is not a gate, writes no event, and attests nothing.
- To fix code. Findings go to the shelf through `capture`.

## The two parts

The design rests on separating what is durable from what is disposable.

**The harness** is committed once per project and read by a human. It is stack-specific code, such as a `bin/walkthrough` script. It does four things:

1. Provisions a data store whose name starts with a fixed prefix and ends with the checkout's directory name. The prefix is written in the harness and never taken from the environment.
2. Refuses when the environment is production, when the environment is not one the project named, or when the connected store does not carry the prefix.
3. Runs a scenario file it is handed, with the connection already pointed at that store.
4. Starts the application against that store, and drops the store on teardown.

**The scenario** is generated on demand and never committed. It contains only record building. It has no connection setup, no environment handling, and no cleanup, so it cannot run without the harness.

This split is the answer to the main safety concern, which is an agent following generated instructions and running over someone else's data. Generated code is unreviewed. If each scenario carried its own safety checks, those checks would be unreviewed too, and rewritten on every request. With the harness holding them, the unreviewed code can be wrong in one way only: it builds the wrong records, in a store that exists for nothing else.

Tiller cannot verify that a harness is correct. It states what a harness must do and refuses to proceed without a declared one. The human's review of the harness is the check.

## Rulings

**1. The unit is one walkthrough per review unit, tied to the acceptance contract.** Not a standing demo dataset, and not a catalogue of fixtures per screen. A walkthrough never runs in production.

**2. Isolation is the rule.** A scenario writes only to a store the harness created for it. Idempotence and reversibility follow from that: a rerun drops and rebuilds the store, and teardown is dropping it. Where a project cannot give the harness its own store, records tagged in a shared store are allowed only as an explicit human opt-in, declared in the project's configuration. An agent may never choose that mode.

**3. On demand and uncommitted.** An earlier ruling had the walkthrough written at specify and committed with the feature. That was withdrawn: not every feature needs a walkthrough, and a committed scenario is reviewed, rides the pull request, and rots. The generated scenario is stamped with the commit it was written against. A request at the same commit reruns it. A request at a different commit rewrites it from the contract against current code. The data is rebuilt from nothing either way, at any time, before or after the merge, so a stale record can never be the cause of what the developer sees.

**4. Safety lives in a committed harness.** See "The two parts" above. The harness is optional. A project without one simply has no walkthroughs.

**5. No gate.** A walkthrough records nothing. `tiller attest --criterion` stays the only record that a human looked, and stays human-typed. A stop that covers a `manual` criterion shows the attest command to copy. Nothing waits on a walkthrough being run.

**6. The switch is a `walkthrough:` entry in `.tiller/tiller.yml`.** With no entry, the skill refuses and directs the developer to set up the harness. It does not search for scripts by convention, because an undeclared script is not a reviewed harness. Setup is a separate explicit request to the same skill: it reads the project's stack, writes the harness, proves it by bringing an empty store up and down, lists the side effects it found in the project, and stops with the diff. It does not add the `walkthrough:` entry. The human adds it after reading the harness, and that edit is what turns walkthroughs on.

**7. Nodes: feature, epic, bug, and tweak.** A feature's stops come from its `feature.eval.md` criteria, with `feature.md` as context. An epic's come from every built feature under it, in dependency order, in one store, so the developer can click across features as a user would. A bug's or tweak's come from its fixed-when statement and the attached node's prose. A task, chore, or batch is refused. A stop exists only for a criterion with a screen, and criteria without one are listed with a one-line reason. `preserve` criteria get stops too. The skill runs against the code in the current checkout and never switches branches. If the node's work is not in the checkout, it refuses and says where the work is. Unbuilt features under an epic are skipped and named.

**8. Synthetic data only.** Records are invented from the spec, the contract, the design docs, the application's validations and enumerations, and the project's existing factories and seed files. Realistic means plausible in the domain and internally consistent, with dates in order and reasons that read like real ones. Email addresses sit on a reserved domain and no real person's name or identifier is used. The scenario builds just enough around each stop. Baseline reference data the application needs to boot is loaded by the harness, not the scenario. An existing data store is never read from, with one exception: the developer points to a specific store and authorizes its use for one walkthrough. That authorization is not remembered, the named store is only read from, and the copies still land in the walkthrough store. In that case the reply says plainly that actions in the walkthrough can now reach real people.

**9. Throwaway accounts, real sign-in, direct links.** The scenario creates one user per role the stops need, with a password generated for that run. It ends by writing a small file of named records and their ids, and the skill turns those into links using the address the harness reported. Stops are ordered as a path and grouped by role. The skill never adds a walkthrough-only route, a "log in as" parameter, or disabled authentication to the application. For a project with single sign-on or an outside identity provider, local sign-in is the harness's business, settled once at setup.

**10. One store per checkout, up until the developer says down.** Two worktrees can each hold a walkthrough without touching each other. Within a checkout, a new request replaces the previous one, and `up` always begins by dropping that checkout's previous store. There is no timeout. `down` succeeds when nothing is up, and the harness offers a command that drops every store carrying the prefix, for cleaning up after deleted worktrees. Changes the developer makes while clicking are disposable.

**11. Data stores are guaranteed, side effects are not.** The dividing line is whether stale state can produce a false bug on a later run of the same code. A web application's database, a mobile or local application's on-device store, and any second store that feeds what a screen shows fall inside the line, and the harness isolates them. Emails, downloads, generated files, and calls to outside services fall outside it. They may be annoying, they do not corrupt a later run, and understanding them is the engineer's responsibility. The skill informs and does not enforce: setup lists the side effects it found, and a stop that will visibly trigger one says so. A proposal that the harness isolate or disable every side effect was rejected as more than a harness can deliver.

**12. Environments are named, not assumed local.** The rule is a store the harness created, in an environment the project named in the `walkthrough:` entry. Local is the default. Production is always refused and cannot be named.

**13. A pure skill plus one config key.** `/tiller-walkthrough` is the twelfth skill, explicitly invoked, in the family of `code-review` and `design-brief`: it ends with its own deliverable and is not a lifecycle seam. Orient never suggests it. The binary gains two small things. The `walkthrough:` entry becomes a known key, validated for shape and reported in `tiller status --json`, so the skill can read it to decide whether to refuse. And `.tiller/walkthroughs/` joins the managed ignore entries. Each request writes a directory named for the node key there, holding the scenario, the reported ids, the list of stops, and the commit stamp. There is no `tiller walkthrough` verb, since the agent runs the harness as it runs every other host operation, and no console surface, since a walkthrough is transient and local to one checkout.

**14. Partial and honest, with findings through capture.** When a validation rejects a record, the agent fixes its scenario and retries. When a state cannot be reached through the application's own write paths, the stop is listed as unreachable with the reason. The scenario never uses raw SQL or skips validations to get there, because that would show a screen no user can reach. An unreachable state is often a finding in itself, and the skill says so without deciding whether it is a bug. If the store cannot come up, there is no walkthrough and the harness output is reported in full. When the developer finds a problem while clicking, the agent investigates against the store while it is up, and a real defect goes through `/tiller-capture` as a bug or tweak attached to the node, with the role, record state, and steps written into its contract. The scenario file is not attached as evidence. A fault in the walkthrough itself is corrected and brought up again, and nothing is captured.

## The declaration

The exact shape is for the build to settle. The intent:

```yaml
walkthrough:
  up: "bin/walkthrough up"        # provision the store, run the scenario it is handed, start the app
  down: "bin/walkthrough down"    # stop the app, drop the store
  environments: [development]     # where a walkthrough may run; production is refused
  shared_store: false             # true is the human opt-in to tagged records in a shared store
```

## Left for the build

These do not change the approach.

- **The harness command interface.** How `up` is handed the scenario file, and how it reports the application's address and the record ids back to the skill.
- **The mechanics of the shared-store opt-in.** How records are tagged, and how teardown proves it removes only its own.
- **Mobile and local targets.** What starting the application means when the store lives on a simulator or in a local application's data directory.

## What building it would touch

- A new skill, with its shim and its `tiller guide` text, and one line in the generated orientation. A guidance generation bump.
- Manifest parsing and validation for the `walkthrough:` key, and the field in `status --json`. The key is optional, so no migration.
- The managed ignore entries, for `.tiller/walkthroughs/`.
- `docs/spec/skill-set.md` for the skill, `docs/spec/artifact-schema.md` for the key and the ignored directory, and `docs/spec/cli-surface.md` for the status field.
- The site's skill and CLI reference pages.

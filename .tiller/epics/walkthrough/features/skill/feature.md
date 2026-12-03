# The walkthrough skill

## Summary

A developer names a feature, epic, bug, or tweak and asks for a walkthrough. When this feature is done, the agent has a skill that tells it how to build synthetic records for that node's acceptance criteria in a throwaway store, start the application against it, and hand back an ordered list of stops, each with who to sign in as, a direct link, the state the record is in, what to look for, and the criteria it covers.

The skill is the twelfth in the catalog, named `walkthrough`, with the shim `tiller-walkthrough`. It is explicitly invoked, in the family of `code-review` and `design-brief`: it ends with its own deliverable and is not a lifecycle seam. It writes no Tiller state.

## Behavior

### Placement in the catalog

`walkthrough` sits after `code-review` and before `upgrade` in catalog order. It carries Trigger, Reasoning, Choreography, Recovery, and Hand-off sections and no Readout section. Its reply ends with the list of stops for a walkthrough, the harness diff for setup, or a one-line confirmation for take-down. There is no `tiller readout walkthrough`.

Orient never suggests it, and the ranked list never names it. Entering a project, finishing a feature, or reaching a review does not trigger it. An explicit request can be served whatever the ranked list's top move is, and it authorizes nothing else: the skill never claims, starts, approves, attests, or records.

### The three requests

**Set up the harness.** Triggered only by an explicit request to set up the walkthrough harness. The skill:

1. Reads the project's stack, its existing seed data and factories, how the application is started locally, and how it signs users in.
2. Writes a harness in the project's own language and conventions that meets the contract below.
3. Proves it by bringing an empty store up and taking it down, and reports the commands it ran and their output.
4. Lists the side effects it found in the project (outbound email, file generation, outside services, background jobs) as information, with no claim to have isolated them.
5. Stops with the diff. It does not add the `walkthrough:` entry to `.tiller/tiller.yml`. It prints the exact block for the developer to add after reading the harness, and says that adding it is what turns walkthroughs on.

By default the harness isolates: it creates its own store. The skill writes a harness that tags records in a shared store only when the developer says, in that request, that the project cannot give the harness a store of its own. The reply then says the developer must set `shared_store: true` to record that choice.

Setup is ordinary project code. It is reviewed and merged the way the project reviews code, and the harness must run with no Tiller installed and must never call Tiller.

**Walk through a named node.** The skill:

1. Reads `tiller status --json`. With no `walkthrough` object, or one whose `valid` is false, it refuses: it says walkthroughs are not set up, names the problems when there are any, and points to the setup request. It does nothing else.
2. Resolves the node. A feature, epic, bug, or tweak is accepted by key or id. A task, chore, or batch is refused with the reason: a task is not a review unit, a chore has no screen, a batch is a container.
3. Confirms the node's work is in the current checkout. It never switches branches. If the work is not built or is on another branch, it refuses and says where the work is. Under an epic, unbuilt features are skipped and named.
4. Derives stops from the contract. A feature's stops come from its `feature.eval.md` criteria with `feature.md` as context. An epic's come from every built feature under it, in dependency order, in one store. A bug's or tweak's come from its fixed-when statement and its attached node's prose. `preserve` criteria get stops. A stop exists only for a criterion with a screen, judged by reading the built code. Every criterion without a stop is listed with a one-line reason.
5. Decides whether to reuse the previous scenario. If the node's output directory holds a scenario stamped with the current HEAD commit and the working tree has no uncommitted changes outside `.tiller/`, it reruns that scenario. Otherwise it writes a new one from the contract against the current code.
6. Writes the scenario in the format the harness documents, runs `up`, reads the result file, and builds the stops.
7. Replies with the stops and writes the same list beside the scenario. The application is left running.

**Take it down.** On the developer's word, the skill runs `down` and confirms. A new walkthrough request in the same checkout replaces the previous one. Nothing times out.

### The harness contract

The skill runs the declared commands exactly as written, from the repository root, with arguments appended:

- `<up> --scenario <file> --result <file>` provisions the store, loads any baseline reference data the application needs to boot, runs the scenario, starts the application detached, writes the result file, and exits 0. With neither argument it provisions an empty store and starts the application, which is how setup proves the harness.
- `<down>` stops the application and drops the store. It succeeds when nothing is up.
- `--environment <name>` is appended to both only when the developer asks for a walkthrough in a named environment. The skill refuses a name the declaration's `environments` does not list.
- `<up> --help` prints how a scenario is written for this project, how it names the records it reports, and whether the harness isolates or tags.

The result file is JSON with `address` (what the developer opens to reach the application), `store` (the store's name), and `records` (an object mapping each name the scenario gave a record to its id). The skill builds every link from `address` and `records`.

What a harness must guarantee, stated in the skill so setup builds to it:

- The store name is a fixed prefix written in the harness plus the checkout's directory name. Neither comes from the environment.
- It refuses when the application's environment is production, and when the connected store does not carry the prefix.
- `up` always drops that checkout's previous store first, so every run starts from nothing.
- It only ever creates or drops stores carrying the prefix, and offers a way to drop every store with the prefix.
- The guarantee covers data stores: the application's database or on-device store and any second store that feeds what a screen shows. It does not cover side effects.

When the declaration sets `shared_store`, the skill checks that `<up> --help` says the harness tags, and refuses on a mismatch in either direction. Every reply for a shared-store walkthrough says that isolation is by tag and not by a separate store.

### The scenario

A scenario only builds records. It opens no connection, reads no environment, and cleans nothing up. It builds through the application's own write paths, with validations on. It never uses raw SQL or a path that skips validations.

- Data is synthetic, invented from the spec, the contract, the design docs, the application's validations and enumerations, and the project's existing factories and seeds. It is plausible in the domain and internally consistent. Email addresses sit on a reserved example domain and no real person's name or identifier appears.
- It builds just enough around each stop.
- It creates one throwaway user per role the stops need, each with a password generated for the run.
- It never reads from an existing data store. The one exception is a developer who names a specific store and authorizes it for this walkthrough. That authorization is not carried to the next request, the named store is only read from, and the reply says that actions in the walkthrough can now reach real people.

When a validation rejects a record, the skill fixes the scenario and retries. When a state cannot be reached through valid writes, the stop is reported as unreachable with the reason, and the skill says that this may itself be a finding without deciding whether it is a bug.

### The stops

Stops are ordered as a path, grouped by role so the developer signs in as few times as possible, and in dependency order within a role. Each stop gives:

- the role, and the account and password to sign in with,
- a direct link,
- the state the record is in,
- what to look for,
- the criterion ids it covers,
- for a `manual` criterion, the `tiller attest` command to copy,
- a note when the stop will visibly trigger a side effect.

After the stops the reply lists criteria with no stop and why, unreachable stops, skipped features, and the take-down request. The skill never runs `attest`.

The skill never adds a sign-in shortcut to the application: no walkthrough-only route, no log-in-as parameter, no disabled authentication.

### Output

Everything the skill writes for a walkthrough goes under `.tiller/walkthroughs/<node key path>/`: the scenario, the result file, the stops as Markdown, and a stamp file holding the commit the scenario was written against. The directory is gitignored and unserved by the declaration feature. The skill never stages or commits anything there.

### Findings

When the developer reports a problem, the agent investigates against the running store. A defect goes through `capture` as a bug or tweak attached to the node, with the role, record state, and steps in its contract. The scenario file is not attached as evidence. A fault in the walkthrough itself is corrected and brought up again, with nothing captured. The skill never fixes application code.

### Orientation

Orientation moves to generation 65. It says `tiller guide` serves twelve skills and lists `walkthrough`. It gains a paragraph routing an explicit walkthrough request straight to `tiller guide walkthrough`, outside the ranked list, beside the three that already exist for `design-brief`, `code-review`, and `upgrade`. The Readout rule names `walkthrough` as not a lifecycle seam. The rule that lifecycle reasoning ends by recording through a command names the walkthrough's exception: it writes only under `.tiller/walkthroughs/`, and at setup only the project's own harness. "Where things live" names the directory.

## Notes

Existing code this touches: a new `internal/skills/walkthrough/SKILL.md`, the embed directive and catalog order in `internal/skills/skills.go`, the tests that pin the catalog and the skill anatomy, and the orientation text, its generation, and its tests in `internal/gen`. The shim follows from the catalog with no code change.

The documents that count the skills change with it: `docs/spec/skill-set.md`, `docs/spec/distribution.md`, `docs/spec/cli-surface.md`, `docs/tiller-commands.md`, `README.md`, and the site's skills, quickstart, and home pages.

Prerequisite: `walkthrough/declaration` (F-dgfk95). The skill reads the `walkthrough` object from `tiller status --json` and writes into the directory that feature ignores.

Points the design left open, settled here and yours to change before approving:

- **The harness command interface.** The `--scenario`, `--result`, `--environment`, and `--help` arguments and the three-key result file.
- **Shared-store mechanics.** The harness states its mode in `--help`, the declaration records the human's opt-in, and the skill refuses when they disagree.
- **Reuse.** A stamped scenario is rerun only at the same commit with a clean working tree outside `.tiller/`.
- **Orient never suggests the skill.** Carried from `code-review`.

Not in this feature:

- This repository's own `.tiller/orientation.md` and shims are refreshed by a released binary, so they move when the release that carries this work is installed, not in this change.
- Usage capture maps some skills to a stage for the Agent use report. `design-brief` and `upgrade` are unmapped today, and `walkthrough` stays unmapped too.
- No harness is added to this repository. Tiller has no screens of its own that a walkthrough would serve better than the existing `verify` skill.

An open question holds this feature: Q-d1afnt, whether the first version covers mobile and local application targets or web applications only. The contract above is written without assuming either. The answer decides whether setup must also know how to provision a simulator's or a local application's store and what `address` means there.

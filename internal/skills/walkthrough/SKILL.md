---
name: walkthrough
description: Use only when the developer explicitly asks to set up the walkthrough harness, walk through a named feature, epic, bug, or tweak on throwaway data, or take a running walkthrough down.
---

# walkthrough

This skill assumes `.tiller/orientation.md`. Read `.tiller/orientation.md` first if it is not in context. If it lacks a section this skill names, it is stale: tell the developer the project needs `tiller upgrade --project-only`.

## Trigger

This skill serves three explicit developer requests, and nothing else triggers it:

1. **Set up the harness.** The developer explicitly asks to set up the walkthrough harness for this project.
2. **Walk through a named node.** The developer explicitly names one feature, epic, bug, or tweak and asks to walk through it on throwaway data.
3. **Take it down.** The developer explicitly asks to stop the running walkthrough and drop its throwaway store.

Entering a project, asking what to do next, finishing a feature, or reaching a review never triggers this skill. Orient never suggests it, and the ranked next list never names it. An explicit request can be served whatever the ranked list's top move is, and it authorizes only the walkthrough request named: never claim, start, specify, approve, attest, resolve, cancel, or record anything in Tiller.

## Reasoning

### Why the work splits into two parts

A walkthrough separates what is durable from what is disposable so unreviewed generated code can never harm real data:

- **The harness** is committed once per project, reviewed by a human, and written in the project's own language and conventions. It owns all safety checks, store provisioning, baseline reference data, scenario execution against the isolated store, application launch, and teardown.
- **The scenario** is generated on demand and never committed. It only builds records against the store connection the harness already points it at. It opens no connection, reads no environment, and cleans nothing up, so it cannot run without the harness.

Because safety lives in the committed harness, an unreviewed scenario can fail in one way only: building the wrong records inside a throwaway store that exists for nothing else.

Tiller never searches for an undeclared script by convention, because an undeclared script is not a human-reviewed harness. The `walkthrough:` block in `.tiller/tiller.yml` is the switch: adding it is how a developer records that they read the harness and judged it safe.

### The harness contract

The skill invokes the declared `up` and `down` commands exactly as written in `tiller status --json`, from the repository root, with arguments appended:

- `<up> --scenario <file> --result <file>` drops that checkout's previous walkthrough store first, provisions a fresh store, loads any baseline reference data the application needs to boot, runs the scenario against that store, starts or prepares the application detached, writes the result file, and exits `0`. With neither argument, `<up>` provisions an empty store and starts or prepares the application so setup can prove the harness.
- `<down>` stops the running application and drops that checkout's walkthrough store. It succeeds when nothing is up.
- `--environment <name>` is appended to both `up` and `down` only when the developer asks for a walkthrough in a named environment. Refuse any environment name not listed in `walkthrough.environments`. Local (the harness's own default) is used when omitted. Production is always refused in any form and can never be declared.
- `<up> --help` prints how a scenario is written for this project, how it names the records it reports, and whether the harness isolates in its own store or tags records in a shared store. If `<up> --help` does not document its scenario format and isolation mode, treat the harness as not set up, refuse, and point to the setup request.

The result file is JSON with three keys:

- `address`: what the developer opens to reach the running application, whether a web URL, a deep link, a simulator or device target, or a local application launch target.
- `store`: the name or path of the throwaway store.
- `records`: an object mapping each name the scenario gave a record to its identifier.

The skill builds every stop's direct link or navigation target from `address` and `records`.

Every harness must guarantee all of the following, across web, mobile, and native or local desktop applications:

- **Prefix and per-checkout store.** The store name or path uses a fixed prefix written directly in the harness plus the checkout's directory name. Neither comes from the environment, so two worktrees hold separate walkthroughs without colliding.
- **Hard refusals.** The harness refuses when the application's environment is production, when a requested environment is not one the project allows, or when the connected store does not carry the fixed prefix.
- **Fresh every run.** `up` always drops that checkout's previous walkthrough store first so every run starts from nothing.
- **Prefix-only cleanup.** The harness only ever creates or drops stores carrying its fixed prefix, and offers a command or flag to drop every store carrying that prefix for cleaning up after deleted worktrees.
- **Data stores guaranteed, side effects not.** Isolation covers every data store that feeds what a screen shows: the application's database, a mobile simulator or on-device store, a local application's data directory, and any secondary store feeding screens. For mobile and local native targets, `up` provisions that isolated simulator, on-device, or local data directory store and launches or prepares the application against it, and `down` stops the application and removes that store. Side effects such as outbound email, downloads, generated files, background jobs, and calls to outside services are outside this guarantee: they are not isolated, and understanding them is the engineer's responsibility.

**Isolation is the rule; shared-store tagging is a human-only opt-in.** By default, a scenario writes only to a store the harness created for it. Tagged records in a shared store are allowed only when the developer explicitly declared `shared_store: true` in `.tiller/tiller.yml`. An agent never chooses shared-store mode on its own. When `shared_store` is true or false, check that `<up> --help` reports the matching mode (tagging versus isolated store) and refuse on a mismatch in either direction. Every reply for a shared-store walkthrough states plainly that isolation is by tag and not by a separate store.

### Setup request

Apply **Managed-project independence** and **Developer authorship** in `.tiller/orientation.md` when writing a harness: setup writes ordinary project code that must run with no Tiller installed and must never call Tiller back.

1. Read the project's stack, data stores, existing seed data and factories, how the application boots and launches locally (whether web, mobile, or local native), and how it signs users in. For single sign-on or an external identity provider, settle local sign-in inside the harness at setup without altering application authentication.
2. Write a harness in the project's own language and conventions that meets the contract above. Write a harness that tags records in a shared store only when the developer explicitly says, in this setup request, that the project cannot give the harness a store of its own; in that case the harness must also prove on teardown that it removes only records carrying its own tag.
3. Prove the harness by running `<up>` with no arguments (empty store) and then `<down>`, and report the exact commands run and their output.
4. List every side effect found in the project (outbound email, downloads, file generation, outside services, background jobs) as information, with no claim to have isolated them.
5. Stop with the diff. Never add the `walkthrough:` block to `.tiller/tiller.yml`. Print the exact YAML block for the developer to add after reading and reviewing the harness, noting that adding it is what turns walkthroughs on. If the developer asked for a shared-store tagging harness, include `shared_store: true` in the printed block and state that setting it records their opt-in.

### Walkthrough request

#### Check the declaration first

Run `tiller status --json` and inspect `data.walkthrough`. If `walkthrough` is absent, or `valid` is `false`, refuse immediately: state that walkthroughs are not set up for this project, list every entry in `problems` when present, point to the setup request, and do nothing else.

#### Resolve the node and checkout

Accept one `feature`, `epic`, `bug`, or `tweak`, addressed by key path or id. Refuse every other kind with its reason:

- `task`: a task is not a review unit; walk through its feature or epic instead.
- `chore`: a chore has no screen to walk through.
- `batch`: a batch is a container; name one of its bugs or tweaks instead.

Never switch branches. Confirm the node's built work is present in the current checkout. If the work is not built yet or sits on another branch or worktree, refuse and say where the work is. Under an epic, walk through every built feature in dependency order inside one store so the developer can click across features as a user would; skip unbuilt features and name each skipped feature in the reply.

#### Derive stops from the contract

The unit of a walkthrough is one review unit tied to its acceptance contract, never a standing demo dataset or a fixture catalogue:

- **Feature:** derive stops from `feature.eval.md` criteria, using `feature.md` as context.
- **Epic:** derive stops from every built feature under the epic, in dependency order, in one store.
- **Bug or tweak:** derive stops from its fixed-when or done-when statement and, when `attached_to` is set, its attached node's prose.

Include `preserve` criteria as well as `introduce` criteria. Create a stop only for a criterion with a visible screen or user-facing interface, judged by reading the built code. Every criterion without a stop is listed after the stops with a one-line reason why it has no stop.

#### Output home and scenario reuse

Write all generated walkthrough files under `.tiller/walkthroughs/<node key path>/`: the scenario file, the result JSON file, the rendered stops Markdown file, and a stamp file holding the `HEAD` commit the scenario was written against. Create the directory on first use. Never stage or commit anything under `.tiller/walkthroughs/` (it is local, gitignored, and excluded from `tiller search` and the console).

Check reuse before writing a new scenario: if `.tiller/walkthroughs/<node key path>/` already holds a scenario whose stamp matches the current `HEAD` commit AND the working tree has no uncommitted changes outside `.tiller/`, reuse and rerun that scenario. Otherwise write a fresh scenario from the contract against the current code and update the stamp. Either way, `up` rebuilds the data from nothing on every run.

#### Scenario rules

- **Valid write paths only, no forced writes.** Build records strictly through the application's own write paths with validations enabled. Never use direct store writes, bypasses, or any path that skips validations, because a screen no user can legally reach is misleading.
- **Synthetic data only.** Invent records from the spec, acceptance contract, design docs, application validations and enumerations, and existing factories or seeds. Make them plausible in the domain and internally consistent, with dates in order and realistic text. Use reserved example domains for email addresses and never include a real person's name or identifier. Build just enough around each stop; baseline reference data the application needs to boot is loaded by the harness, not the scenario.
- **No reading from an existing data store.** Never read from an existing data store unless the developer explicitly names a specific store and authorizes reading from it for this one walkthrough. That authorization applies to this request only and is never carried to the next request; the named store is read-only; and the reply must warn that actions in the walkthrough can now reach real people.
- **Throwaway accounts and real sign-in.** Create one throwaway user per role the stops need, each with a password generated for this run. Never add a sign-in bypass to the application: no walkthrough-only route, no log-in-as parameter, and no disabled authentication.
- **Partial and honest.** When an application validation rejects a record, fix the scenario and retry. When a state cannot be reached through valid write paths, do not force it: list that stop as unreachable with the exact reason, and note that an unreachable state may itself be a finding without deciding whether it is a bug.

#### Ordering and format of stops

Order stops as a path, grouped by role so the developer signs in as few times as possible, and in dependency order within each role. Name nodes by key path with the id in parentheses per **Node references** in `.tiller/orientation.md`. Each stop gives:

- the role, and the throwaway account and password to sign in with,
- a direct link or navigation target built from `address` and `records`,
- the state the record is in,
- what to look for,
- the criterion ids it covers,
- for a `manual` criterion, the exact `tiller attest feature <feature> --criterion <C-id> --status pass|fail` command to copy (never run `attest`),
- a note whenever the stop will visibly trigger a side effect.

After the stops, list:

- criteria with no stop and a one-line reason for each,
- unreachable stops with their reasons (noting each may itself be a finding),
- any skipped unbuilt features (for an epic),
- the shared-store tag warning or existing-store read warning when applicable,
- how to ask for take-down when finished (the application stays running with no timeout until the developer asks to take it down or starts a new walkthrough in this checkout).

Write the same stop list to `.tiller/walkthroughs/<node key path>/stops.md` and return it in the reply.

### Take-down request

Run `<down>` (with `--environment <name>` when taking down a named environment). Confirm in one line that the application is stopped and the throwaway store is dropped. A new walkthrough in the same checkout replaces the previous one without needing a separate take-down first.

### Findings while clicking through

When the developer reports a problem during a walkthrough, investigate against the running throwaway store while it is still up:

- If the problem is a real defect in the application, load `tiller guide capture` and capture it as a `bug` or `tweak` attached to the walked-through node, recording the role, record state, and reproduction steps in its contract. Never attach the generated scenario file as evidence.
- If the fault is in the walkthrough scenario itself, fix the scenario and bring the walkthrough up again, with nothing captured.
- Never fix application code during a walkthrough.

## Choreography

### Set up the harness

```sh
# 1. Inspect the project stack, stores, seeds/factories, local launch, and sign-in paths.
# 2. Write the harness in the project's own language and conventions (no Tiller dependency).
# 3. Prove it on an empty store:
<up>
<down>
# 4. Report commands, output, discovered side effects, diff, and the YAML block for .tiller/tiller.yml.
#    Do not edit .tiller/tiller.yml.
```

### Walk through a named node

```sh
# 1. Check the manifest declaration first; refuse if absent or valid is false:
tiller status --json

# 2. Inspect the harness contract and mode:
<up> --help

# 3. Resolve the target node and read its contract and prose (never switch branches):
tiller show <feature|epic|bug|tweak> <node>
tiller status <feature|epic|bug|tweak> <node>

# 4. Check current HEAD and clean working tree outside .tiller/ for reuse:
git rev-parse HEAD
git status --porcelain

# 5. Write or reuse the scenario under .tiller/walkthroughs/<node key path>/ and bring it up:
<up> --scenario .tiller/walkthroughs/<node key path>/<scenario-file> \
  --result .tiller/walkthroughs/<node key path>/result.json
# Append --environment <name> only when the developer requested a declared environment.

# 6. Read result.json (address, store, records), write stops.md beside it, and reply with the stops.
```

### Take down a walkthrough

```sh
tiller status --json
<down>
# Append --environment <name> only when taking down a declared environment.
```

## Recovery

Follow **Recovery protocol** in `.tiller/orientation.md` for any Tiller command refusal.

When `<up>` fails, report the exact command and full harness output with no walkthrough. Do not edit the harness to work around a failure during a walkthrough request; repairing the harness is a separate developer-directed change. When a scenario record is rejected by application validations, correct the scenario and retry `<up>`; if the target state cannot be reached through valid writes, mark that stop unreachable rather than bypassing validations.

## Hand-off

This skill is not a lifecycle seam, writes no Tiller state, records no gate or event, and has no `tiller readout walkthrough`:

- **Setup** ends with the harness diff, empty-store proof output, side-effects list, and the exact `walkthrough:` block for the developer to add to `.tiller/tiller.yml` after review.
- **Walkthrough** ends with the ordered list of stops (also written under `.tiller/walkthroughs/<node key path>/`) while the application stays running. Human attestation (`tiller attest`) and every approval stay the developer's. Findings go out to `tiller guide capture`.
- **Take-down** ends with a one-line confirmation that the application is stopped and the store is dropped.

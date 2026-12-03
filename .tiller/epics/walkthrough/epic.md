# Walk through built work on throwaway data

## Intent

A developer who has built work with Tiller wants to click through the screens they just built or changed, as a manual smoke test. They need records in particular states to do that, and keeping a standing set of test records costs more than it is worth. Standing data also goes stale, and a screen that looks wrong because its records predate a schema change costs an investigation and turns out not to be a bug.

This epic gives the developer a walkthrough on demand. They name a feature, epic, bug, or tweak. The agent reads that node's acceptance contract, invents records that put the application into the states the criteria describe, builds them in a throwaway data store, starts the application against that store, and returns an ordered list of stops. When the developer is finished the store is dropped, so nothing has to be maintained.

The developers served are the ones running a managed project. This repository gains the skill and the configuration. It does not gain a harness of its own, because a harness is each managed project's stack-specific code.

## Scope

In scope:

- A `walkthrough:` entry in `.tiller/tiller.yml` that declares a project's harness, validated by the binary and reported by `tiller status --json`.
- A gitignored home for generated output under `.tiller/walkthroughs/`.
- A twelfth skill, `walkthrough`, explicitly invoked, with three requests: set up the harness, walk through a named node, and take the store down.
- The rules the skill carries: isolation to a store the harness created, synthetic data only, never production, real sign-in with throwaway accounts, and honest partial results.

Out of scope, by ruling:

- Any gate, event, or evidence record. A walkthrough records nothing in Tiller, and `tiller attest --criterion` stays the only record that a human looked.
- A `tiller walkthrough` verb. The agent runs the harness, as it runs every other host operation.
- A console surface. A walkthrough is transient and local to one checkout.
- Isolating side effects such as email, downloads, and generated files. The harness guarantees data stores only, and the rest is the engineer's to understand.
- Writing walkthroughs at specify, or committing them.

## Definition of done

The epic is done when both features under it are done: a project can declare a harness and have that declaration validated and reported, and a developer on such a project can ask for a walkthrough of a named node and receive stops against a store that exists only for that walkthrough. A project with no declaration is refused and told how to set one up.

## Dependencies

`walkthrough/skill` cannot start until `walkthrough/declaration` lands. The skill decides whether to refuse by reading the declaration from `tiller status --json`, and it writes its output into the ignored directory, so both must exist first. That edge is recorded. The epic depends on no other work.

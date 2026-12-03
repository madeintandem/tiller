# Declare a walkthrough harness in the manifest

## Summary

A project turns walkthroughs on by declaring its harness in `.tiller/tiller.yml`. When this feature is done, the binary knows the `walkthrough:` entry, validates it, and reports it, and generated walkthrough output has an ignored place to live. The entry is a human edit to a committed file, and making it is how a developer records that they have read the harness and judged it safe.

Nothing in this feature runs a harness. Tiller holds the declaration and the agent runs the commands.

## Behavior

In this increment:

- `walkthrough:` becomes a known optional key in the manifest. A project without it is valid and simply has no walkthroughs.
- The entry names the command that brings a walkthrough up and the command that takes it down, the environments a walkthrough may run in, and whether the project has opted in to tagged records in a shared store.
- Validation refuses a malformed entry, and refuses an entry that names production as an environment. Production can never be declared.
- `tiller status --json` reports the declaration, so the skill can read one field to decide whether to proceed or refuse.
- `.tiller/walkthroughs/` joins the ignore entries Tiller manages, placed by the same refresh that manages the others.

Left to a later increment: nothing is planned beyond the skill that consumes this.

## Notes

Existing code this touches: manifest parsing and validation in `internal/store/manifest.go`, the status output in `internal/cli/status.go`, and the managed ignore groups in `internal/cli/gitignore.go`. The key is optional, so no schema migration is expected. Specify should confirm that against how the manifest treats unknown and new keys today.

The owning specs change with the code: `docs/spec/artifact-schema.md` for the key and the ignored directory, and `docs/spec/cli-surface.md` for the status field. The site's CLI reference is generated from `docs/tiller-commands.md` and follows.

Deferred to specify:

- The exact key names and shape. The design shows `up`, `down`, `environments`, and `shared_store` as an illustration and says the shape is for the build to settle.
- How the shared-store opt-in is expressed, and whether it is declared per environment. The design rules that it is a human opt-in and leaves the mechanics open.
- Whether the declaration appears in human-readable `tiller status` output as well as the JSON.

This feature has no prerequisite.

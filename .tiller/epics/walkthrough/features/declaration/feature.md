# Declare a walkthrough harness in the manifest

## Summary

A project turns walkthroughs on by declaring its harness in `.tiller/tiller.yml`. When this feature is done, the binary knows the `walkthrough:` entry, validates it, and reports it, and generated walkthrough output has an ignored place to live. The entry is a human edit to a committed file, and making it is how a developer records that they have read the harness and judged it safe.

Nothing in this feature runs a harness. Tiller holds the declaration and the agent runs the commands.

## Behavior

### The entry

`walkthrough:` is an optional top-level block in `.tiller/tiller.yml`. A manifest without it is valid, loads exactly as before, and means the project has no walkthroughs.

```yaml
walkthrough:
  up: "bin/walkthrough up"        # required: provision the store, run a scenario, start the app
  down: "bin/walkthrough down"    # required: stop the app, drop the store
  environments: [staging]         # optional: environments a walkthrough may be asked to run in
  shared_store: false             # optional, default false: opt in to tagged records in a shared store
```

- `up` and `down` are the two commands the agent runs, as written, from the repository root. Both are required once the block exists.
- `environments` names the environments a developer may ask a walkthrough to run in, beyond the harness's own default. Omitted or empty means the default only. Each entry is a name the project chose.
- `shared_store` is the human opt-in to tagged records in a store the harness did not create. It is one setting for the project. A per-environment form is not built.

Tiller does not interpret `up` or `down`, does not run them, and does not hand the block to the harness. The harness is the project's own script and carries its own refusals. The entry is what the agent reads.

### Validation

The block is valid when `up` and `down` are both non-blank and every `environments` entry is a non-blank name that is not production. An entry is production when, trimmed and compared without regard to case, it equals `production` or `prod`. Production can never be declared.

An invalid block is reported, not enforced:

- `tiller check readiness` lists it as a gap with reason `invalid_walkthrough`, with one message per problem.
- `tiller status --json` carries the problems (below).
- No lifecycle command refuses because of it. An invalid declaration stops walkthroughs and nothing else.

A block that is not a YAML mapping, or a field of the wrong YAML type, fails the manifest parse the way any other malformed block does today. That behavior is unchanged.

The key needs no schema migration. A binary older than this feature ignores the block, because the manifest is parsed without strict key checking, and every command that rewrites the manifest edits its bytes in place and leaves unknown blocks alone.

### Reporting

`tiller status --json` gains a `walkthrough` object when the block is present, and omits the key when it is absent, so an undeclared project's output is byte-identical to before.

```json
"walkthrough": {
  "up": "bin/walkthrough up",
  "down": "bin/walkthrough down",
  "environments": ["staging"],
  "shared_store": false,
  "valid": true
}
```

`environments` is always an array. An invalid block reports `"valid": false` and a `problems` array holding the same messages readiness prints. The walkthrough skill reads this one object: no key, or `valid: false`, means refuse.

Human-readable `tiller status` adds one line when the block is present: `Walkthrough: declared`, or `Walkthrough: declared but invalid; run tiller check readiness`. An undeclared project prints nothing new. The console's status endpoint returns the same summary, so it carries the object too. No console screen shows it.

`tiller init` adds a commented example of the block to the manifest it writes, so a new project can find the setting.

### The output home

Generated walkthrough output lives under `.tiller/walkthroughs/`, one directory per node key. It is local, uncommitted, and transient, and it can hold throwaway passwords. Two things follow.

- `/.tiller/walkthroughs/` joins the ignore entries Tiller manages. `tiller join` and `tiller upgrade --project-only` add it to an existing `.gitignore` without touching the developer's own lines. `tiller init` does not seed it in a fresh `.gitignore`. The join that follows adds it, as it adds the skill shim entry.
- `tiller search` and the console never read it. The directory is not hidden by a leading dot, so the existing rule that skips dot-prefixed entries does not cover it. The corpus walk skips it by name and the console refuses to serve a path inside it.

Nothing creates the directory in this feature. The skill creates it on first use.

## Notes

Existing code this touches: the manifest structure and readiness gaps in `internal/store`, the status summary in `internal/views/summary.go` and its human rendering in `internal/cli/status.go`, the managed ignore groups in `internal/cli/gitignore.go`, the corpus walk and serve policy in `internal/corpus/corpus.go`, and the manifest template in `internal/cli/init.go`.

The owning specs change with the code: `docs/spec/artifact-schema.md` for the key and the ignored directory, `docs/spec/distribution.md` for the directory's row in what Tiller places on a machine, and `docs/spec/cli-surface.md` for the status field and the readiness gap. `docs/tiller-commands.md` carries the status change, and the site's CLI reference is generated from it.

Three points the design left open are settled here and are yours to change before approving:

- **Key names and shape.** `up`, `down`, `environments`, `shared_store`, as the design's illustration had them.
- **`prod` is refused beside `production`.** The ruling was that production can never be declared. Refusing the common short form closes the obvious way around it. Any other name is accepted, so a project that calls production something else is not protected by this check. The harness's own refusal is the real guard.
- **`shared_store` is one project-wide setting**, not per environment. The design said the opt-in is declared per environment "where an environment cannot give the harness its own store". One boolean is the smallest thing that records the human choice.

One point departs from a literal reading of the design: an invalid block does not make Tiller commands refuse. The design says the binary validates the key. Reporting through readiness and status, and leaving the refusal to the skill, keeps a typo in an optional block from stopping unrelated work.

This feature has no prerequisite.

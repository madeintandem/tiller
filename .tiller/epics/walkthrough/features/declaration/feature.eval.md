---
node: F-dgfk95
criteria:
  - id: C1
    statement: A manifest carrying a well-formed walkthrough block loads with its up command, down command, environments, and shared-store setting readable, and a manifest without the block loads as it did before
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/store -run 'TestWalkthroughBlock'" }
    required: true
  - id: C2
    statement: A walkthrough block with a blank up or down command, a blank environment name, or an environment named production or prod in any letter case is reported as an invalid_walkthrough readiness gap naming each problem, and loading the project still succeeds
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/store ./internal/core/readiness -run 'TestWalkthroughValidation'" }
    required: true
  - id: C3
    statement: The status summary reports a declared walkthrough block with its fields, its validity, and its problems, renders one human-readable line for it, and carries nothing for a project that declares none
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/views ./internal/cli -run 'TestWalkthroughStatus'" }
    required: true
  - id: C4
    statement: Join and project refresh add the walkthrough output directory to an existing .gitignore without rewriting the lines already there, and a second run changes nothing
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/cli -run 'TestWalkthroughIgnore'" }
    required: true
  - id: C5
    statement: Markdown under the walkthrough output directory is never visited by the corpus walk and is never servable by the console
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/corpus -run 'TestWalkthroughOutput'" }
    required: true
  - id: C6
    statement: The specs describe the walkthrough block, its validation, its status field, and its ignored output directory as built
    polarity: introduce
    binding: { type: eval, run: "Pass only if all hold. docs/spec/artifact-schema.md, in its section on the root manifest, names the walkthrough block, each of its four fields with which are required, the refusal of production and prod, and says the block needs no schema migration. docs/spec/artifact-schema.md or docs/spec/distribution.md names .tiller/walkthroughs/ as gitignored, local, and excluded from search and the console. docs/spec/cli-surface.md names the walkthrough object in status JSON, says it is absent when undeclared, and names the invalid_walkthrough readiness gap. docs/tiller-commands.md mentions the walkthrough field under status. None of these four files contains an em dash in the added text. Otherwise fail, naming the first condition that does not hold." }
    required: true
---

# Acceptance

Five criteria are proven by Go tests the tasks add, each selected by a test name prefix so the command runs only those tests. The tests gate runs the whole suite with `make test`, which takes no selector, so every binding carries its own complete command.

C1 and C2 cover the manifest block and its validation, including the rule that an invalid block is reported and never stops a load. C3 covers what the skill will read. C4 and C5 cover the two halves of the output home: git must ignore it, and search and the console must not read it.

C6 is graded against the spec text by the agent and attested by a human. It exists because this repository treats a spec that no longer matches the code as a defect, and no test reads the specs for this content.

No criterion is `preserve`. The behavior at risk is that an undeclared project is unaffected, and C1 and C3 each assert that directly for the path they cover.

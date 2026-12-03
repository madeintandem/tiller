---
node: F-zonir2
criteria:
  - id: C1
    statement: The catalog serves twelve skills with walkthrough between code-review and upgrade, the skill carries Trigger, Reasoning, Choreography, Recovery, and Hand-off sections and no Readout section, and its generated shim is valid
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/skills -run 'TestWalkthroughSkillCatalog'" }
    required: true
  - id: C2
    statement: The skill text states each rule the feature specifies, namely the refusal without a valid declaration, the accepted and refused node kinds, isolation to a store the harness created, the refusal of production, synthetic data with the single-walkthrough exception, real sign-in with no bypass, no forced writes, no recorded state and no attest, findings through capture, and a setup that stops before the declaration
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/skills -run 'TestWalkthroughSkillRules'" }
    required: true
  - id: C3
    statement: Every status field and output path the skill tells the agent to read or write is one the binary produces or ignores
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/skills -run 'TestWalkthroughSkillMatchesTheBinary'" }
    required: true
  - id: C4
    statement: Orientation is at generation 65, says the guide serves twelve skills, lists walkthrough, routes an explicit walkthrough request outside the ranked list, and names it as not a lifecycle seam
    polarity: introduce
    binding: { type: command, run: "go test -count=1 ./internal/gen -run 'TestOrientationGeneration65|TestOrientationWalkthrough'" }
    required: true
  - id: C5
    statement: The skill text is faithful to the design's fourteen rulings and contradicts none of them
    polarity: introduce
    binding: { type: eval, run: "Read internal/skills/walkthrough/SKILL.md beside .tiller/design/2026-11-30-walkthrough-design.md. Pass only if all hold. Each of the fourteen numbered rulings in the design is carried by a statement in the skill, or is a ruling about what is absent (no gate, no verb, no console surface, not written at specify, not committed) and the skill does nothing that contradicts it. No sentence in the skill permits writing to a store the harness did not create, running in production, reading an existing store without a per-walkthrough authorization, adding a sign-in bypass, skipping validations, running attest, or fixing application code. The setup request ends before the manifest declaration is added. The skill names no harness-specific tool and contains no em dash. Otherwise fail, naming the ruling number or the forbidden permission that fails first." }
    required: true
  - id: C6
    statement: A developer using a build that carries this feature sets up a harness in a project with a web application, walks through one feature, reaches every stop with the sign-in details and links given, and finds no walkthrough store left after take-down
    polarity: introduce
    binding: { type: manual }
    required: true
  - id: C7
    statement: The specs, the command reference, the README, and the site describe twelve skills and the walkthrough skill as built
    polarity: introduce
    binding: { type: eval, run: "Pass only if all hold. docs/spec/skill-set.md has a walkthrough section stating its trigger, its three requests, what it refuses, and its deliverable, counts twelve skills wherever it counts them, and names four skills that run only on request. docs/spec/distribution.md, docs/spec/cli-surface.md, and docs/tiller-commands.md give the skill count as twelve and the orientation generation as 65 wherever they state the current values. README.md, site/src/content/docs/skills.md, site/src/content/docs/quickstart.md, site/src/content/docs/source-quickstart.md, and site/src/pages/index.astro give the count as twelve, and the site skills page describes walkthrough among the skills that run only when asked. A sentence recording history, such as a settled decision that upgrade was the eleventh skill, is left as written. None of the added text contains an em dash. Otherwise fail, naming the first file and condition that does not hold." }
    required: true
---

# Acceptance

C1 to C4 are Go tests the tasks add, each selected by a test name so the command runs only those tests. The tests gate runs the whole suite with `make test`, which takes no selector, so every binding carries its own complete command.

C1 and C4 pin the catalog and orientation, the way the existing skills are pinned. C2 pins the wording of the safety rules, because a later edit that drops one should fail a test. C3 ties the skill to the binary: the `walkthrough` object and its `valid` key in status JSON, and the output path.

Tests can show that the words are present. They cannot show that an agent following the words produces a safe and useful walkthrough. Two criteria cover that gap. C5 is a rubric graded against the design, attested by a human. C6 is a hands-on trial, and it is the only evidence that the skill works on a real application. It needs a build carrying this feature and the declaration feature, and a project with a web application. It does not need a release.

C6 says a web application. Question Q-d1afnt asks whether mobile and local targets are in the first version. If the answer brings them in, C6 gains a second trial or a second criterion.

C7 is graded against the documents by the agent and attested by a human.

No criterion is `preserve`. The existing skills' text is not changed by this feature, and the catalog tests already fail if one goes missing.

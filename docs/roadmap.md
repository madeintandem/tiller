# Roadmap

What Tiller does today, what is designed but not built, and what it deliberately leaves out. The [specs](spec/) describe some surfaces ahead of the code; this page is how to tell which. The [design history](design-history.md) explains why the built parts took their shape.

## Built

- **Work and gates.** One epic, feature, and task tree with just-in-time feature planning. Independent bugs, chores, and tweaks, and batches that put several of them under one review. Required command and eval gates, optional human reviews, and review grain at task, feature, or epic. A human merge backs task and shelf completion; feature and epic completion are recomputed.
- **Contributors and routing.** A registered contributor roster, per-checkout identity, claims and guarded transfer of tasks and shelf items, question holds, hard dependencies and soft order, and the ranked list of next legal moves (`tiller next`, guide, and every readout).
- **Questions.** Recorded questions that hold plans and work, answered or cancelled by the human, with links that widen or narrow what they block.
- **Plan changes.** Reviewed amendments, with one door for documents (`tiller intake` lands a file or a folder under `design/` and opens a draft amendment; `--no-amendment` lands a founding design), new work staged as inert held drafts that one approval promotes, a `propose` hand-over, revision, cancellation, and supersession lineage, eval-binding corrections on done features, and identity-preserving moves of never-started feature subtrees.
- **Existing code and drift.** Code-root and reference protection, baseline derivation and confirmation, work-node and baseline drift, and read-only repair guidance.
- **Agent guidance.** Embedded skills for every stage of the workflow, a generated orientation file, gitignored skill shims written by `join`, and deterministic lifecycle readouts.
- **Walkthroughs.** On-demand manual smoke tests on throwaway data through a project-declared harness (`walkthrough:` in `tiller.yml`), with local generated scenarios and stops under gitignored `.tiller/walkthroughs/`, status reporting, and the `walkthrough` skill. Runs across web, mobile, and local native targets, refuses production, and records no gate, event, or state in Tiller.
- **Console.** A read-only local console (`tiller serve`) with Home, Explore (tree, map, search, filters, relationships), Build, Fix, Report (Project and Agent use tabs), History, and node detail. Pages reread on navigation, on the manual refresh, and when the window regains focus after 30 seconds, keeping what they show until the new answer lands.
- **Agent usage.** Opt-in capture of coding-agent token usage from Claude Code, Codex, and Pi or OhMyPi session logs, by `tiller usage` and best effort inside `sync`, into committed per-session files credited to work items and workflow stages, with no metric on a person. The Report's Agent use tab draws it, with partial coverage shown as partial.
- **Event compaction.** Old loose event files fold into immutable, content-named JSONL day segments, by `tiller compact`, best effort inside `sync`, and the schema 14 upgrade. Writes still produce one YAML file per event.
- **Storage and distribution.** Journaled, lock-guarded mutation batches, schema migrations, checksum-verified `tiller upgrade`, release automation, an installer, a Homebrew cask, and the documentation site.

## Not built yet

These are retained scope, not a promised sequence.

- **Console writes and live updates.** Write actions that map one-to-one onto CLI commands, an explicit state-commit action, a filesystem watcher or polling refresh, separate tree and host freshness, and a general uncommitted-state indicator. Report export as Markdown and static HTML (printing from the browser is built) and an executive summary. Map filters and export, and layouts that hold up at narrow widths.
- **CLI commands.** `doctor`, `block` and `unblock`, `commit state`, and `add design`, `add adr`, and `add evidence`. [The command reference](tiller-commands.md) marks which verbs ship.
- **Distribution.** A launcher with a per-project engine cache and version pin, an upgrade path that fetches the engine a project pins into that cache (a separate design from the shipped `upgrade --project-only`), update nudges, more harness discovery adapters, and lossless preservation of unknown YAML fields.
- **Baseline coverage.** Automatic baseline routing for uncovered code roots, accepted-basis drift sweeps for shelf items, and completion fingerprints for submodules.
- **Amendments and intake.** Automatic splitting of large intakes into several proposals, staged `order` and `link` operations, and the remaining [amendment input validation](spec/artifact-schema.md#deferred-amendment-input-validation). Designed, with no decision asked for: editing or dropping a staged cancel, supersede, revise, move, or eval correction (they keep the withdraw-and-restage rule); re-intake of a changed document (a name already landed is still refused); approving one held piece ahead of its amendment; and removing the approval path kept for amendments staged before schema 15, once no project carries one. Known gap: re-approving after a partial apply finishes a cancel, a correct-eval, or a move only when the interrupted run recorded that operation's event; a process killed after the node files were written and before the event files were still refuses and needs a hand repair. Nothing records which founding documents were decomposed; the empty-tree rule is enough.
- **Search and reads.** Ranked prose search and Explore filters by activity phase or unowned work.
- **More agent usage readers.** OpenCode and Gemini CLI are the likely next harnesses; Cursor's logs showed no usable token data. OpenTelemetry ingestion could become another reader. Token costs in dollars are not designed.
- **Hardening questions.** Repair of merge-produced duplicate ids, evidence garbage collection, and bulk reaffirmation of stale criteria. These are open questions, not known regressions.
- **Event compaction follow-ups.** Designed but not built: a local index or cache for very large histories, loose events written as JSON, and splitting a very large day across segments.
- **Guided discovery.** Tiller covers execution, from specs and a plan to merged and done. Covering discovery, from the first meeting to a plan, is a later goal.

## Out of scope

- **An MCP server or vendor integration.** The agent surface is the CLI, files, and skills.
- **Orchestrating agents or running review tools.** Tiller records gates; the agent reasons and the human decides.
- **A CI emitter or any Tiller step in a managed project's CI.** Managed projects never depend on Tiller.
- **Global, user, or machine configuration.** Everything lives in the repo.
- **A usage metric on a person.** Agent usage is summed across the team and stays with the work; no view, filter, or ranking is cut by person.
- **A model call inside Tiller.** Ranking, routing, and readouts are deterministic.

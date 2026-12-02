---
name: development-workflow
description: Use when building a feature, an improvement or a non-trivial bug fix, which is any change that needs a design decision or changes behaviour in more than one place. Defines the user's build process (grill, an approved plan file, a slice-by-slice build with tests, a full automated test round, a dogfood run in a real browser with screenshots, a final report). Also use when creating, expanding, labelling or updating issues in any tracker (GitHub Issues, Linear, or other): issue templates, type labels, statuses. Skip the build process for a small change, or when the user says "quick" or "just do it". Also when the user says "build this", "implement this", "dev workflow", "dogfood", "make a ticket", "file a bug" or "write a story".
---

# Development workflow

Six phases, in order. Do not start a phase before the one before it is complete.

| Phase | Result |
|-------|--------|
| 1. Grill | Shared understanding of what to build |
| 2. Plan | A plan file that the user approved |
| 3. Build | One commit for each slice, with its tests |
| 4. Test round | Every automated check passes |
| 5. Dogfood | The change used in a real browser, with screenshots |
| 6. Report | What was built, what was checked, what was not |

Related skills: `tech-stack` for library choices, `api-standards` for endpoints, `o11y-standards` for wide-event fields, `pipeline-standards` for CI, `agent-browser` for the dogfood run. Issues: see "Issues" at the end.

## When it applies

- **Use it** for a feature, an improvement, or a bug whose cause or fix is not obvious.
- **Skip it** for a small change: a typo, a copy change, a config value, a dependency update, a one-line fix with an obvious cause. Also skip it when the user says "quick" or "just do it".
- When you are not sure, use it.

The user's policies stay in force in every case: a confirmed bug gets a failing test before its fix, and each finished unit of work gets its own commit.

## 1. Grill

- Load `grilling` and `decision-diagrams`, and interview the user in rounds.
- Also load `domain-modeling` (the two together are `grill-with-docs`) when the repository has a `CONTEXT.md` or ADRs, or when the change adds a domain term or an architecture decision.
- Look up facts yourself: the code, existing issues, the docs. Ask the user only for decisions.
- When an issue exists, read it first, with its comments. Do not ask again about decisions it already records. Grill on the gaps and on how to build it.
- A bug needs a short grill: how to reproduce it, and what the correct behaviour is.

## 2. Plan

Write the plan to `.plans/<YYYY-MM-DD>-<slug>.md` in the repository root. The plan is a working file and is never committed. `.plans/` is in the user's global Git ignore file. Run `git check-ignore .plans/` first. When it is not ignored, write the plan to the session scratch directory instead.

The issue holds what and why. The plan holds how. An agent in a different checkout cannot see the file, so put the plan text in its brief.

```markdown
# <title>

Issue: <issue ID or "none">

## Goal
## Non-goals

## Decisions
- <decision>. Why: <reason>. Rejected: <options>.

## Slices
- [ ] 1. <slice name>
  - Files:
  - API and data changes:
  - Wide-event fields:
  - Tests:

## Acceptance criteria
1. <observable behaviour>

## Dogfood script
| Step | Action | Screenshot must show |
|------|--------|----------------------|

## Risks and open questions
```

Rules:

- Each slice is vertical: a working change through every layer it touches, which can be shown alone. No layer-only slices.
- Each acceptance criterion is something a user can observe. The dogfood script covers every one.
- Write "None." in a section that is empty. Do not delete it.
- **Gate:** show the plan to the user. Write no product code until the user approves it.

## 3. Build

- Build one slice at a time, in plan order.
- Each slice includes its tests, written before or with the code. For a bug, the failing test comes first.
- Run the checks for the packages you touched before each commit. One commit for each slice, with checks passing.
- Tick the slice in the plan file.
- When the build must differ from the plan, change the plan file and tell the user what changed and why. When the difference changes a decision from the grill, stop and ask first.

## 4. Test round

After the last slice, run every automated check on the whole repository, not only the packages you touched:

1. Everything `ci.yml` runs: Biome, typecheck, Vitest.
2. Playwright E2E, when the project has it.
3. The `a11y-test` skill, when the change has UI.

Rules:

- Every check must pass before the dogfood run.
- Fix a failure that your change caused.
- Report a failure that your change did not cause, with its output. Never skip, delete or weaken a test to get a pass.

## 5. Dogfood

Use the change as a user would. This step finds what the tests do not: wrong layout, confusing flow, missing states.

- Start the app locally, the way the project documents.
- Drive the browser with agent-browser: load the `agent-browser` skill and run `agent-browser skills get dogfood`. Use the harness's own browser tools only when the user asks to watch in the harness panel.
- Run `agent-browser dashboard start` first and give the user `http://localhost:4848` to watch live. Run `agent-browser dashboard stop` after the report, unless the user asks to keep it.
- Follow the dogfood script. Do every acceptance criterion, and one unhappy path for each feature: bad input, an empty state, or a failed request.
- Watch the browser console and the network for errors during the run.
- Take a screenshot of each new or changed screen and state:
  - at desktop width and at mobile width,
  - in dark mode also, when the app has one.
- Save screenshots outside the repository (the session scratch directory or the system temp directory). Never commit them.
- Look at each screenshot before you use it. A screenshot of an error page or a loading spinner is not evidence.
- A change with no UI is dogfooded on its real surface: call the running API, or run the CLI, and keep the output.

When the run finds a bug: write a failing test, fix it, run the test round again, and repeat the affected part of the script.

## 6. Report

Report to the user:

- What was built, by slice.
- The test round: each command and its result.
- The dogfood run: each acceptance criterion, pass or fail, with its screenshots embedded.
- Bugs that the dogfood run found, and their fixes.
- Differences from the approved plan.
- What was not done or not checked.

Then delete the plan file. Lasting decisions are already in ADRs or in the issue.

Attach the screenshots to the pull request when one is opened. Do not push or open a pull request unless the user asks.

## Issues

Tracker-neutral. Use the tracker the project already uses: GitHub Issues for a repository with no other tracker, or whatever tracker tool the harness provides. Ask when it is unclear.

### Before creating

1. Search the tracker first. Do not create duplicates. If one exists, update it, or close the new one as a duplicate.
2. Grill (phase 1 rules).
   - Feature, Bug, Improvement: up to 3 rounds. Continue past 3 only if the user says "keep going".
   - Chore, Spike: 1 round.
   - Skip when the user says "quick ticket" or "no grill".
   - Anything still unresolved goes in Open questions.
3. Check the slice. Propose a split if needed.
4. Show the full draft, or the split plan, to the user. Create nothing until they confirm.
5. Create it with the template for its type.

Every decision from the grill goes in the Decisions section with its reason and rejected options. Do not post the Q&A transcript as a comment.

### Templates

Source of truth: `templates/*.md` next to this file. Any copies in a tracker follow these files.

| Type | File |
|------|------|
| Feature | `templates/user-story.md` |
| Bug | `templates/bug.md` |
| Improvement | `templates/improvement.md` |
| Chore | `templates/chore.md` |
| Spike | `templates/spike.md` |

- Fill every section. Keep section order and headings.
- Write "None." in Open questions rather than deleting it. Drop another section only when it is truly empty.
- Agent notes go last. Make them collapsible when the tracker supports it: `<details><summary>Agent notes</summary>` on GitHub, a `+++ Agent notes` block on Linear.

### Slices

- Every Feature, Improvement and Bug is a vertical slice, demoable and shippable alone. Never write layer-only issues ("add DB column", "build endpoint").
- Chores and Spikes are exempt. When one unblocks a slice, link it as blocking. Pure maintenance needs no link.
- Propose a split when there are more than about 6 acceptance criteria, or when parts could ship on their own. Never split without the user's OK.
- Split shape: a parent issue keeps the story, Context and shared Decisions. Each slice is a sub-issue with its own template body. When the tracker has no sub-issues, use a task list of linked issues in the parent.

### Expanding an existing issue

Read it with its comments, grill on the gaps against its type's template, show the draft, then update it. Keep facts already in the body.

### Labels and fields

- Exactly one type label: Feature, Bug, Improvement, Chore or Spike. Add `Security` when the issue touches security, privacy or PII.
- Never create new labels. If one seems missing, ask the user.
- Priority: leave empty unless the user states one. It is set at triage.
- Estimate: never set or suggest one.
- Blocked: use the tracker's blocking relation, or a "Blocked by #N" line when it has none. Not a label.

### Statuses

Backlog, Todo, In Progress, In Review, Ready for Release, Done. Off-path: Canceled, Duplicate. Map these to the tracker's own states (on GitHub: open, a linked PR, closed as completed or not planned).

- New issues go to Backlog unless the user says otherwise.
- Move to In Progress when work starts, In Review when a PR is open.

### Writing issues

- Title: short and descriptive, not "As a user, I want…". The story sentence goes in the body.
- Body: short sentences for a human reader. Same term for the same thing throughout.
- Acceptance criteria: plain checklist, not Given/When/Then.
- Plans, file lists, commands and logs go in Agent notes.
- Bugs: quote the exact error. The fix starts with a failing test that reproduces the bug.

---
name: development-workflow
description: Use when building a feature, an improvement or a non-trivial bug fix, which is any change that needs a design decision or changes behaviour in more than one place. Defines the user's build process (grill, an approved plan file, a slice-by-slice build with tests, a full automated test round, a dogfood run in a real browser with screenshots, a final report). Skip the build process for a small change, or when the user says "quick" or "just do it". Also when the user says "build this", "implement this", "dev workflow" or "dogfood".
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

Related skills: `tech-stack` for library choices, `api-standards` for endpoints, `o11y-standards` for wide-event fields, `pipeline-standards` for CI, `formal-verification` for specs of risky flows, `agent-browser` for the dogfood run.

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
- When a flow matches the risk list in `formal-verification` (money, auth, concurrency, retries, sagas, state machines), ask: "Spec <flow> in Quint?" The user decides.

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

## Verification
- <spec file>: invariants <names>. Consumers: <paths>.

## Acceptance criteria
1. <observable behaviour>

## Dogfood script
| Step | Action | Screenshot must show |
|------|--------|----------------------|

## Risks and open questions
```

Rules:

- Each slice is vertical: a working change through every layer it touches, which can be shown alone. No layer-only slices.
- A spec from the Verification section is slice 1. Its `test` and `verify` scripts pass before any implementation slice starts, and each implementation slice includes its replay test.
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

1. Everything `ci.yml` runs: Biome, typecheck, Vitest, and `verify` when the change touched `packages/specs`.
2. Playwright E2E, when the project has it.
3. The `a11y-test` skill, when the change has UI.
4. The affected `ci.yml` jobs under `act`, when the change touched a file that triggers a local run (see `pipeline-standards`, Local runs).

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

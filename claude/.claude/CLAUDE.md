# Skills

Load the matching skill when the task fits. Skills live under `~/.agents/skills` (linked into `~/.claude/skills`).
Source of truth for what should be installed: Dotfiles `manifest.yaml` `skills.packages` + `skills/custom/*` + `CLAUDE_PLUGINS` in `install` (plugin skills are namespaced `plugin:skill`). Keep this list matched when those change.

## Process

- `caveman` — terse compressed communication (Claude plugin `caveman@caveman`, always-on; `/caveman lite|full|ultra`, `stop caveman`)
- `grilling` — stress-test a plan/decision/idea (mattpocock grill triggers); always load `decision-diagrams` with it
- `decision-diagrams` — rendered HTML diagram per option for each non-trivial grill question (ASCII fallback)
- `grill-with-docs` — design interview while writing ADRs/glossary
- `domain-modeling` — sharpen domain model; CONTEXT.md + ADRs
- `development-workflow` — build process for features/non-trivial bugs: grill → approved plan file → slices with tests → full test round → browser dogfood with screenshots; also tracker-neutral issues (templates, type labels, statuses)
- `writing-whip` — kill AI writing tropes/behaviours at generation; replies, docs, outbound copy (tropes.fyi/whip)
- `ponytail` — laziest solution that works (Claude plugin `ponytail@ponytail`, always-on; `/ponytail lite|full|ultra|off`)

## Secrets

- `proton-pass` — Proton Pass via `pass-cli` (`run`/`inject`/`pass://`; never dump secrets)

## Docs / discovery

- `find-docs` — current library/API docs (prefer over training data)
- `find-skills` — discover skills on skills.sh when a capability is missing

## JS / tooling

- `tech-stack` — default TS stack for new apps/deps (TanStack Router SPA, Effect 4 HttpApi+Schema, Postgres+Drizzle, Better Auth, Expo, OTel)
- `api-standards` — API conventions: REST/WebSocket/SSE/webhooks, Effect HttpApi contracts + OpenAPI, problem+json, HttpApiClient
- `architecture-standards` — backend architecture on Effect 4 as a menu (prefer/consider): modules + layers, `packages/contracts`, ports as services, Layers DI, typed errors, dependency-cruiser
- `o11y-standards` — observability via wide events: one OTel root span per unit of work, field registry, privacy allowlist, SLOs + burn-rate alerts
- `pipeline-standards` — GitHub Actions pipeline: PR checks, label-gated review envs, Release Please, prod deploy by tag, optional UAT
- `effect-ts` — Effect 4 work: services/Layers, typed errors, Schema, Config, `@effect/vitest`, `effect/sql`; verifies APIs against installed source
- `pnpm` — pnpm workspaces, catalogs, filters, CLI usage
- `turborepo` — Turborepo tasks, caching, monorepo config
- `shadcn` — add, search, compose shadcn/ui components and registries (+ `shadcn` MCP, user scope)

## Design

- `impeccable` — design craft (Claude plugin `impeccable@impeccable`; `/impeccable polish|audit|critique|…`); PRODUCT.md/DESIGN.md
- `web-design-guidelines` — audit UI vs Vercel Web Interface Guidelines

## Platforms

- `posthog:*` — PostHog analytics, flags, experiments, errors (Claude plugin `posthog@claude-plugins-official`; bundles PostHog MCP)

## Reverse engineering / automation

- `agent-browser:agent-browser` — drive a real browser via the `agent-browser` CLI (snapshot refs, screenshots, dogfood/QA); live dashboard `agent-browser dashboard start` → localhost:4848 (Claude plugin `agent-browser@agent-browser`)
- `rea:reverse-engineer-anything` — binaries, packages, Electron, firmware, browser targets (Claude plugin `rea@rea` + `rea` MCP from install)
- `agent-desktop` — drive native desktop apps via the `agent-desktop` CLI (snapshot, click, type)

## Accessibility

- `wcag-audit` — WCAG 2.2 AA page/HTML audit + contrast numbers (static; published eval)
- `a11y-planner` — design accessibility before coding
- `a11y-critic` — review a11y plan or implementation
- `a11y-test` — Playwright keyboard + axe-core loop
- `perspective-audit` — deep review when planner/critic escalate perspectives

# Policy

- Confirmed bug → failing test that reproduces it, then the fix. No fix without that test.
- Atomic commits when a unit of work is done; do not wait to be asked.
- Narrow edits; follow project conventions; never commit secrets or `.env`.
- Unknown local files/symbols → built-in `Explore` agent. Skip if path already known.
- Dotfiles repo is source of truth for stowed config; apply with `./install`. Do not hand-edit stowed `$HOME` targets.

# References

- Personal Obsidian vault at `~/Obsidian`. Use when looking up personal notes or knowledge not in the current project.

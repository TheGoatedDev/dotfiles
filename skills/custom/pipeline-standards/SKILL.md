---
name: pipeline-standards
description: Use when creating, reviewing, fixing or migrating GitHub Actions workflows, CI checks, deployment pipelines, review environments, UAT, production releases, rollbacks or Release Please configuration. Defines the user's pipeline conventions (PR checks, label-gated review environments, Release Please versioning, production deploys by tag, optional persistent UAT, reusable deploy and teardown workflows). Also when the user says "pipeline", "CI/CD", "deploy workflow" or "release process".
---

# Pipeline standards

Defaults for new repositories on GitHub Actions. In an existing project, follow the conventions it already has, unless the user asks you to migrate it.

The flow:

1. A pull request runs the checks. A label gives it a temporary review environment.
2. A merge to `main` updates the Release Please pull request. It also deploys UAT, when the project has UAT.
3. Merging the Release Please pull request creates a tag and a GitHub Release. Production deploys that tag.
4. A rollback is a production deploy of an older tag.

The deploy target is a per-project choice (see `tech-stack`). This skill fixes the workflow files, their triggers, their gates and the job order. The commands that build, provision and deploy belong to the project.

Never commit directly to `main`.

## Modes

Choose from the request:

1. **Review:** audit only. Read `.github/workflows/` and classify each required workflow as compliant, non-compliant or missing. Report. Do not write files.
2. **Apply** (the default when the user wants files created or fixed): edit the current branch. Do not create a branch or open a pull request unless asked.
3. **Migrate:** only when the user asks to migrate a repository. Create `chore/migrate-pipeline` from `main`, commit only there, and open a pull request.

## UAT decision

UAT is an extra, not part of the baseline. A project gets it only when it has a real need for a persistent acceptance environment.

If the user says to add, keep, remove or omit UAT, that is the decision. Otherwise ask before you classify, write or report, in every mode:

> Does this repository need a persistent UAT environment?

Ask even when UAT files exist. Their presence does not prove that the need remains.

- **Yes:** `deploy-uat.yml` and the UAT environment configuration must exist.
- **No:** both must be absent. In Apply and Migrate, delete them. In Review, report them as a mismatch.

Deleting workflow files does not destroy the deployed environment. Say this each time you remove UAT. The teardown of the real resources is a manual step.

## Before you write

1. Make the UAT decision.
2. Read `.github/workflows/` and list what exists.
3. Classify each required workflow: compliant, non-compliant or missing.
4. Keep the project's own deployment logic: bootstrap steps, builds, deploy commands, waits, database migrations, teardown steps. Move it into the reusable workflows below. Do not replace its commands or tools.
5. Keep the action pinning style that the repository already has. Otherwise use major version tags.
6. Read the branch protection of `main` and note which checks are required. The docs-only rule in `ci.yml` depends on it.

## Minutes

GitHub bills each job separately and rounds it up to a whole minute. Standard runners are free on public repositories, so these rules matter most on private ones. Priority: fewest billed minutes for CI and review, shortest wall-clock time for production deploys.

- **Few jobs:** a job pays for checkout, setup and rounding each time. Put work in one job unless parallel jobs save real time on a production deploy.
- **Runner:** every job uses `runs-on: ${{ vars.RUNNER || 'ubuntu-latest' }}`. A repository or organisation variable then moves it to another runner (for example Blacksmith) with no workflow edit. A runner service can need its own cache actions. Change those in the same step. Never put a self-hosted runner on a public repository: a pull request from a fork can run code on it.
- **Timeouts:** every job sets `timeout-minutes`: 10 for checks, versioning and infrastructure previews, 30 for a deploy, 15 for a teardown. The default is 360.
- **Caches:** `actions/setup-node` with `cache: pnpm`. Turbo's task cache (`.turbo/cache`) in `actions/cache`, keyed by commit SHA with a prefix restore key. Docker builds with the GitHub Actions layer cache (`type=gha`). See the `turborepo` skill for the details.
- **Storage:** `retention-days: 7` on every uploaded artifact. Upload Playwright traces and reports only when a test fails.
- **Dependency updates:** Renovate groups all non-major updates into one weekly pull request. Major updates stay separate. Set `rangeStrategy: "pin"`, so Renovate keeps the exact pins from `folder-structure` (Version pinning).

  ```json
  { "extends": ["config:recommended", "schedule:weekly", "group:allNonMajor"] }
  ```

- **No sharding** of tests across jobs. It buys speed with minutes.

## Required workflows

| File | Trigger | Purpose |
|------|---------|---------|
| `ci.yml` | `pull_request` | Quality checks |
| `preview-infra.yml` | `pull_request` on infrastructure paths | Infrastructure plan against production. Only when the repository has infrastructure as code. |
| `deploy-review.yml` | `pull_request` (`labeled`, `synchronize`, `closed`, `unlabeled`) | Review environment for a labelled pull request |
| `deploy-uat.yml` | Push to `main`, `workflow_dispatch` | Persistent UAT. Only when the UAT decision is Yes. |
| `versioning.yml` | Push to `main` | Release Please, then start the production deploy |
| `deploy-prod.yml` | `release: published`, `workflow_dispatch` | Deploy a tag to production |
| `_deploy.yml` | `workflow_call` | The one deployment implementation |
| `_teardown.yml` | `workflow_call` | The one cleanup implementation |
| `verify-nightly.yml` | `schedule`, `workflow_dispatch` | Deep model checking and random-seed simulation of `packages/specs`. Only when the repository has specs (template in `formal-verification`). |

A library or CLI that deploys nothing needs only `ci.yml` and `versioning.yml`. Its publish step runs in `versioning.yml` when a release is created.

### Release Please pull requests

No `pull_request` workflow runs on a Release Please pull request. `on:` cannot filter by head branch, so put this on each job, joined with `&&` to the job's other conditions:

```yaml
if: ${{ !startsWith(github.head_ref, 'release-please--') }}
```

Do not test for a bot author. That also skips other bots.

### `ci.yml`

- Checks only: Biome (`ultracite check`), typecheck and Vitest, plus the Go, Rust and Python checks below when the repository has them. No deployment. Read-only permissions.
- One job. Install once, then `turbo run lint typecheck test --affected`, then `pnpm audit --prod --audit-level high` and `turbo run audit` on every package (not `--affected`: a new advisory can hit unchanged code). Turbo runs the tasks in parallel on the runner. Check out with enough history to compare with the base branch (`fetch-depth: 0`).
- When the project has an API, the same job also runs the two checks from `api-standards`: the generated client matches the code, and `oasdiff breaking` passes.
- Every repository also runs `typos` and `actionlint`, and the version pin checks from `folder-structure` (Version pinning) for each language it has.
- When the repository has Go, Rust or Python, the same job installs their toolchains before `turbo run`: `actions/setup-go` with `go-version-file`, a Rust toolchain action that reads `rust-toolchain.toml` with a Cargo cache, and `astral-sh/setup-uv` (v10, cache on) then `uv sync --locked` with `UV_MALWARE_CHECK=1`. The language checks (`golangci-lint`, `govulncheck`, `clippy`, `cargo-deny`, `ruff`, `ty`, `pip-audit`) run as Turbo tasks, listed in `go-stack`, `rust-stack` and `python-stack`.
- When more than one language queries Postgres, start a Postgres service container and run these in order:
  1. The owner has no pending migration: `drizzle-kit generate` shows no diff (TS) or `alembic check` passes (Python). Migrations are generated locally, because a rename needs an interactive answer.
  2. `db:migrate` against the service container.
  3. `pg_dump --schema-only --no-owner --no-privileges` matches the committed `packages/db/schema.sql`.
  4. Go: `sqlc diff`, then `sqlc vet`.
  5. Rust: `cargo sqlx prepare --check`.
  6. Python, when it is not the owner: `sqlacodegen` output matches the committed models.
- When the repository has `packages/specs`, the same job installs `actions/setup-java` (Temurin 21), caches `~/.quint`, and runs `turbo run verify --affected` after the other tasks. With Kani proofs it also installs Kani and runs `turbo run kani --affected`. Versions and cache paths are in `formal-verification`.
- No E2E tests here. They run against a deployed environment (see `deploy-review.yml` and `deploy-uat.yml`).
- Draft pull requests do not run CI. It starts when the pull request is marked ready. `workflow_dispatch` runs it by hand on any branch.

  ```yaml
  on:
    pull_request:
      types: [opened, synchronize, reopened, ready_for_review]
    workflow_dispatch:

  jobs:
    ci:
      if: ${{ github.event_name == 'workflow_dispatch' || (!github.event.pull_request.draft && !startsWith(github.head_ref, 'release-please--')) }}
  ```

- A change to only Markdown or `docs/**` does not run the checks:
  - `main` has no required checks: use `paths-ignore` on the trigger. The workflow does not start.
  - `main` has required checks: do not use `paths-ignore`, because a check that never starts blocks the merge. Make the first step a `dorny/paths-filter` and skip the other steps when only docs changed. The job reports success.
- Concurrency group `ci-${{ github.event.pull_request.number || github.ref }}`, `cancel-in-progress: true`.

### `preview-infra.yml`

- Path filter: the infrastructure directory, its lockfiles and this workflow file.
- Run the tool's plan or preview command against production with production credentials, in the `prod` GitHub Environment. Never apply.
- Draft pull requests do not run it. Use the same `types` and draft condition as `ci.yml`.
- Concurrency group `preview-infra-${{ github.event.pull_request.number }}`, `cancel-in-progress: true`.

### `deploy-review.yml`

- The label `deploy-review` controls it.
- Deploy when the action is not `closed` or `unlabeled` and the pull request has the label.
- Destroy when the pull request closes, or when that label is removed.
- Environment name: `pr-<number>`.
- Deploy calls `_deploy.yml` with the `dev` credentials and the pull request's base and head as comparison refs. Destroy calls `_teardown.yml`.
- The label is an explicit request, so a draft pull request with the label deploys.
- After a successful deploy, an `e2e` job runs Playwright against the URL of the review environment. Chromium only, one job.
- A review environment takes its configuration from the committed `dev` configuration. `dev` is a template for review environments, not a deployed environment. Generated configuration is never committed.
- Concurrency group `deploy-review-${{ github.event.pull_request.number }}`, `cancel-in-progress: false`.

### `deploy-uat.yml`

- One persistent environment named `uat`. No matrix and no per-client variants.
- A push to `main` that merges the Release Please pull request does not deploy. Put the condition on the first job, and keep `workflow_dispatch` unconditional:

  ```yaml
  if: ${{ github.event_name != 'push' || !(startsWith(github.event.head_commit.message, 'chore(main): release') || contains(github.event.head_commit.message, 'release-please--')) }}
  ```

  Do not use `paths-ignore` for this. It hides the run.
- Create the environment when it does not exist. Never change an existing one outside `_deploy.yml`.
- Call `_deploy.yml` once with the `dev` credentials. On push, the comparison refs are `github.event.before` and `github.sha`. On `workflow_dispatch`, treat everything as changed.
- After a successful deploy, an `e2e` job runs Playwright against UAT with the full browser matrix, in one job.
- UAT is never torn down by a workflow.
- Concurrency group `deploy-uat`, `cancel-in-progress: false`.

### `versioning.yml`

- Run `googleapis/release-please-action` with `release-please-config.json` and `.release-please-manifest.json`. Give the step an `id`.
- Permissions: `contents: write`, `pull-requests: write`, `actions: write`.
- Do not auto-merge the release pull request.
- A release that `GITHUB_TOKEN` creates does not trigger `release: published` workflows. So this workflow starts production itself when a release was created:

  ```yaml
  - name: Start production deploy
    if: steps.release.outputs.release_created == 'true'
    env:
      GH_TOKEN: ${{ github.token }}
    run: >
      gh workflow run deploy-prod.yml
      --repo "$GITHUB_REPOSITORY"
      --ref "$GITHUB_REF_NAME"
      -f tag="${{ steps.release.outputs.tag_name }}"
      -f reason="Release ${{ steps.release.outputs.tag_name }}"
  ```

- The `--ref` is `main`, never the tag. The workflow file then comes from current `main`, and the tag is only what gets deployed. A dispatch on the tag would run old workflow code and break rollbacks.
- No personal access token. No second job.
- Concurrency group `versioning`, `cancel-in-progress: false`.

### `deploy-prod.yml`

- `workflow_dispatch` inputs: `tag` (required, the release tag to deploy; an older tag is a rollback) and `reason` (optional).
- Job `resolve-release`: take the tag from the release event or from the input, check it out, and find the previous tag. Write the actor, the tag and the reason to the job summary. Do not validate the tag format or compare versions. A tag that does not exist fails at checkout.
- Call `_deploy.yml` with the `prod` credentials, the previous tag and the selected tag as comparison refs, and `checkout_ref` set to the selected tag. The build must come from the tag, not from the tip of `main`.
- On `workflow_dispatch`, treat everything as changed. A path comparison against the previous tag is wrong for a rollback.
- Keep the `release: published` trigger. It only fires if a token other than `GITHUB_TOKEN` publishes a release.
- Concurrency group `deploy-prod`, `cancel-in-progress: false`.

### `_deploy.yml`

Inputs: the target GitHub Environment, the environment name (`pr-12`, `uat`, `production`), the comparison refs `base` and `ref`, an optional `checkout_ref`, and an optional `created` flag for a first deploy. Callers own the triggers and the concurrency.

Output: the URL of the deployed environment, for the caller's `e2e` job.

A repository with one app uses one job. The phases below are its steps, in the same order, with the same skip conditions as step-level `if`. A repository with two or more apps uses the job graph, because parallel builds then save real time.

Leave out a phase that the repository does not have. Do not add jobs to match the picture.

```text
detect-changes
      |
 deploy-infra
   /       \
migrate-db  build-*   (one job per app, in parallel)
   \       /
   deploy-*           (one per app, only if that app changed)
```

- **Change detection:** use `dorny/paths-filter` with inline filters for each app, the infrastructure and the migrations. Do not write `git diff` scripts. On a pull request the job needs `pull-requests: read`. When there is no reliable baseline, treat everything as changed.
- **Skipping:** skip an unchanged phase with a job-level `if`. Do not add steps that only print "nothing to do". A job that must run after a skipped job accepts `success` or `skipped` from it.
- **Infrastructure:** `deploy-infra` only provisions. It runs when the infrastructure changed or `created` is true. It never waits for a build.
- **Builds:** one build job per app, all after `deploy-infra`, in parallel with each other and with the migration. Each build produces one immutable artifact or image, named with the deploy commit SHA. When `checkout_ref` is set, every checkout uses it, and the SHA is the SHA of that ref.
- **Reuse:** before it builds a container image, the build checks the registry for the tag of that SHA (`docker manifest inspect`). When the image exists, skip the build and deploy that image. A rollback or a re-run then builds nothing. A build that is a workflow artifact belongs to one run, so it always builds.
- **Deploys:** a deploy job downloads the artifact of its build and never builds again. It runs after the migration and its own build.
- **Migrations:** run after the infrastructure. A migration must be backward-compatible with the running version and safe to run twice. Two migrations for one database never run at the same time.
- **Verification:** the workflow succeeds only after the deployed app answers `GET /ready` (see `api-standards`).
- **Version:** pass the deploy commit SHA to the app as `service.version` (see `o11y-standards`).
- **Failure:** stop the later phases. No automatic rollback of infrastructure or database. A failed first deploy keeps its resources and state for repair. Never delete resources that could be live.
- **Outputs:** pass only non-secret values between jobs. A job reads a secret from the secret store, not from the output of another job.

### `_teardown.yml`

- Inputs: the target GitHub Environment and the environment name.
- First check that the environment exists. Many review environments never did, because the label was never set. When it does not exist, finish with success and run nothing else.
- When it exists, destroy it completely with the project's tool, then remove its state or registration.
- It can destroy only review environments. It refuses `uat` and `production`.

## Local runs

Run workflows locally with `act` (Docker), so they are checked before they reach GitHub.

When to run, without asking:

- The change touches a file that CI depends on. Run the affected `ci.yml` jobs:
  - `.github/workflows/*`
  - `turbo.json`
  - Lockfiles: `pnpm-lock.yaml`, `go.sum`, `Cargo.lock`
  - Toolchain pins: the `toolchain` line in `go.mod`, `rust-toolchain.toml`, `.node-version`, `packageManager`
  - A Dockerfile
  - Root `package.json` scripts
- A matrix changed. Run one cell with `--matrix <key>:<value>`.
- A reusable workflow (`_deploy.yml`, `_teardown.yml`) was added or changed. Run its caller with `-n`, to check the inputs and the job wiring.
- An `if:` or a `paths` filter changed. Run `act pull_request -n` and `act push -n`, and check which jobs fire.
- CI is red on GitHub. Read `gh run view <run-id> --log-failed` first. Run `act -j <job>` when the log does not show the cause, or the failure happens only on the runner (Linux paths, a missing tool, an env var).

When Docker is not running, say so and skip. Never add a git hook for `act`.

```bash
act -l                                    # list jobs per event
act pull_request -W .github/workflows/ci.yml -j <job> \
  -P ubuntu-latest=catthehacker/ubuntu:act-latest \
  --container-architecture linux/amd64 \
  -s GITHUB_TOKEN="$(gh auth token)"
act pull_request -n                       # dry run: plan only, no containers
```

- Run only check workflows (`ci.yml`) for real. Run deploy, teardown and release workflows with `-n` only, because their steps act on real environments.
- Secrets: `--secret-file .secrets` (git-ignored, dotenv format). Never pass a production credential.
- `act` cannot do OIDC cloud login, environment protection rules or the GitHub cache service. A job that needs them passes on GitHub only. Say so instead of faking it.
- `--container-architecture linux/amd64` matches GitHub's runners on Apple Silicon.

## Credentials

- Prefer OIDC federation to stored cloud keys when the provider supports it.
- Two GitHub Environments: `dev` (review and UAT) and `prod`. Put approval rules on `prod`.
- A job that calls a reusable workflow with `uses:` cannot set `environment:`. So the caller passes credentials as `workflow_call` secrets, from repository secrets with a `DEV_` or `PROD_` prefix. The reusable workflow declares them `required: true`.
- A job inside the reusable workflow can set `environment:` for the approval gate. It still takes its credentials from the secrets that the caller passed.
- Never use `vars.*` for a credential.
- No credentials in committed files, environment configuration files, job outputs or logs.

## Release Please configuration

The repository root has `release-please-config.json` and `.release-please-manifest.json`.

- Tags are `v1.2.3` with no component prefix: `"include-component-in-tag": false` and `"include-v-in-tag": true`.
- `release-type: node` for the root package. It also updates `package-lock.json` when there is one. `pnpm-lock.yaml` has no version field and needs nothing.
- List every other file that carries the release version as an extra file. Do not add version bumps for workspace packages that stay at `0.0.0`.
- Commits follow Conventional Commits, because Release Please reads them.
- A new manifest starts as `{ ".": "0.0.0" }`.

## Finish

Run `actionlint` on the changed workflows, then the changed check jobs with `act` (see Local runs), when they are available. In Review mode, also report each job that has no `timeout-minutes`, each check split across jobs that could be one job, and E2E tests that run in `ci.yml`. Report the classification of each workflow and what changed. State the UAT result each time: `UAT: enabled`, `UAT: absent (not needed)` or `UAT: mismatch`. In Migrate mode, open the pull request, list the created, changed and unchanged workflows and the deployment logic you kept, and give the pull request URL.

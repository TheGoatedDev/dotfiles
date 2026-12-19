---
name: formal-verification
description: Use when a flow handles money, auth or sessions, concurrency, retries and idempotency, sagas or cross-service protocols, or a state machine with more than three states, and when writing or changing a Quint spec, ITF trace replay tests, Kani proofs or property tests. Defines the user's verification approach (Quint specs in packages/specs, model-based trace replay in TS, Python, Go and Rust, Kani for Rust, property tests for pure logic, tiered CI). Also when the user says "formal verification", "spec this", "model check", "Quint", "TLA+" or "Kani".
---

# Formal verification

Check the design with a model checker, then check the code against the design. Quint holds the design. Its traces are JSON, so one spec drives conformance tests in every language. Kani and property tests cover code-level logic that has no protocol.

Related skills: `development-workflow` (when to propose a spec), `folder-structure` (where `packages/specs` sits), `pipeline-standards` (CI), and the stack skills for each language's test runner. Look up Quint, quint-connect and Kani docs with `find-docs` before you write setup code. The official model-based testing guide is https://quint-lang.org/docs/model-based-testing.

## When to spec

Propose a spec during the grill when a flow matches the risk list. The user decides.

- Money: credits, refunds, balances, invoicing.
- Auth and sessions: login, token refresh, revocation, role changes.
- Concurrency: locks, queues, workers that race on the same row.
- Retries and idempotency: webhooks, at-least-once delivery, outbox.
- Sagas and cross-service protocols: anything that spans two processes.
- A state machine with more than three states.

Do not spec CRUD, UI flows or glue code.

## Tools

| Layer | Tool | Scope |
|-------|------|-------|
| Design | Quint (`quint run`, `quint verify` via Apalache) | Protocols and state machines, across services |
| Code vs design | ITF trace replay | Every language that implements the spec |
| Rust code | Kani | `unsafe`, parsers, arithmetic in critical crates |
| Pure logic | fast-check, Hypothesis, `rapid`, proptest | Money maths, parsers, serialisation round trips in risk-list flows |

Verus (Rust proofs) and Lean (algorithm proofs) only when the user asks.

## Layout

```
packages/specs/
  <flow>.qnt          # one file per flow
  package.json        # quint scripts (templates/packages/specs/package.json)
  turbo.json
  traces/             # generated, gitignored
apps/<consumer>/
  ...<flow>.replay.test.ts | tests/test_<flow>_replay.py | <flow>_replay_test.go | tests/<flow>_replay.rs
```

- Add `packages/specs/traces/` and `_apalache-out/` (written by `quint verify`) to `.gitignore`.
- Every consumer lists `"@<project>/specs": "workspace:*"` in its `package.json` devDependencies, and its `test` task gets `"dependsOn": ["^traces"]` (merge with any existing `^generate`). A spec change then reruns every consumer's replay.
- Add `traces` (with `outputs: ["traces/**"]`), `verify` and `kani` to the root `turbo.json` tasks, so `turbo run` knows them in every package.

## Writing a spec

Start from `templates/packages/specs/webhook.qnt`. Rename it and replace the model. Keep its shape:

- A header comment: what the spec covers, its consumers by path, the invariant in one sentence.
- One parameterised module, then `module fixed` (the real design) and `module buggy` (a known-bad variant, usually one `const` flipped). CI requires `buggy` to fail. When it passes, the invariant checks nothing.
- Small domains: three ids, a bounded queue. Bugs show up at small sizes, and the checker stays fast.
- Every branch of `step` is a named action. Replayers dispatch on `mbt::actionTaken`, and an anonymous `all { }` branch cannot be replayed.
- Invariants are named `val`s, combined into one `safe`.
- Model the environment (provider, network, clock) as actions. The replay test plays the environment, and the real code plays the system.

The `package.json` scripts, with the seed pinned to `0x5eed`:

| Script | Runs | Where |
|--------|------|-------|
| `typecheck` | `quint typecheck` | Every PR |
| `test` | `quint run` on `fixed` must pass, on `buggy` must fail | Every PR |
| `traces` | `quint run --mbt --out-itf`, 50 traces | Before consumer tests |
| `verify` | `quint verify` (Apalache), bounded, `fixed` pass and `buggy` fail | PR that touches `packages/specs` |
| `verify:deep` | `quint verify` with more steps | Nightly |
| `simulate:random` | `quint run` with no seed, 100k samples | Nightly |

## Replayers

Copy the template for the consumer's language from `templates/replay/` and adapt it.

- TS (Vitest), Python (pytest) and Go (`testify/require`): hand-written. Each reads `packages/specs/traces/*.itf.json`, runs one test per trace, and needs no ITF library.
- Rust: `quint-connect`. It runs `quint run --mbt` itself, so `quint` must be on `PATH`. The crate's `package.json` lists `@informalsystems/quint` and Turbo puts `node_modules/.bin` on `PATH`. The `test` script sets the seed, which quint-connect reads at build time: `QUINT_SEED=0x5eed cargo nextest run --locked -p <crate>`. Dev-dependencies: `quint-connect`, `serde` and `anyhow`, which the `switch!` macro needs.

Adapting a template:

1. Replace the ledger import with the real code under test.
2. Map each spec action to a call into the real code. Unknown actions fail the test.
3. Compare only the spec variables the real code exposes (`balance`, `seen`). Spec-only bookkeeping such as `credits` stays out.
4. Variables arrive prefixed with the module path (`fixed::webhook::balance`). The TS, Python and Go templates strip the prefix. Rust names it with `#[serde(rename = "...")]`.
5. Spec paths are relative to the package root and assume a package at `apps/<name>` (`../../packages/specs`). Change them for another depth.

Prove the replayer can fail, once, when you write it: plant a bug in the real code (for example, dedupe only consecutive retries), run the replay, see it fail, revert. Put the failing output in your report. Never commit the planted bug or a switch for it.

## Kani

For pure functions in Rust crates on the risk list: arithmetic, parsers, bounds checks. Proofs sit next to the code:

```rust
/// Returns the new refunded total, or None when the refund would exceed the payment.
pub fn refund(paid: u64, refunded: u64, request: u64) -> Option<u64> {
    let total = refunded.checked_add(request)?;
    (total <= paid).then_some(total)
}

#[cfg(kani)]
mod proofs {
    use super::*;

    #[kani::proof]
    fn refund_never_exceeds_payment() {
        let (paid, refunded, request): (u64, u64, u64) = (kani::any(), kani::any(), kani::any());
        kani::assume(refunded <= paid);
        if let Some(total) = refund(paid, refunded, request) {
            assert!(total <= paid);
            assert!(total >= refunded);
        }
    }
}
```

- Keep std collections, env, IO and async out of the code a proof reaches. A proof over a `BTreeSet` ran for more than 10 minutes without finishing, and Kani 0.68.0 crashes compiling `std::env::var`. Protocol state belongs in the Quint spec, not in Kani.
- Allow the cfg, or `-D warnings` fails on `unexpected cfg condition name: kani`: `[lints.rust] unexpected_cfgs = { level = "warn", check-cfg = ["cfg(kani)"] }` in the crate's `Cargo.toml`.
- Script `kani`: `cargo kani -p <crate>`. Turbo task inputs are the same as `test`.
- Keep each proof bounded (`#[kani::unwind]`, `kani::assume`). An unbounded loop does not finish.
- Prove the proof can fail, once: break the function (drop the bound check), see `VERIFICATION:- FAILED`, revert.

## Property tests

Required for pure logic in risk-list flows. Pins follow each stack skill.

- TS: `fast-check` with Vitest.
- Python: `hypothesis`.
- Go: `pgregory.net/rapid`.
- Rust: `proptest`.

Test properties, not examples: a round trip returns the input, a sum never goes negative, an operation applied twice equals one application.

## CI

`ci.yml` (see `pipeline-standards`) already runs `turbo run lint typecheck test --affected`, which covers the spec `typecheck` and `test` scripts and every replay. Add:

- `actions/setup-java` (Temurin 21) and an `actions/cache` for `~/.quint`, where Quint keeps Apalache.
- `turbo run verify --affected`. It runs only when `packages/specs` changed.
- When the repo has Kani proofs: install `cargo install --locked kani-verifier@0.68.0 && cargo kani setup` (cache `~/.kani` and `~/.cargo/bin`), then `turbo run kani --affected`.
- `verify-nightly.yml` from `templates/ci/`, for `verify:deep` and `simulate:random`. A failing `simulate:random` prints its seed; reproduce with `quint run --seed=<seed>`.

## Pins

- `@informalsystems/quint` exact in the pnpm catalog: `0.35.0`. Quint pulls in `protobufjs`, whose build script pnpm blocks, and `pnpm install --frozen-lockfile` fails in CI with `ERR_PNPM_IGNORED_BUILDS`. Quint does not need that script: deny it with `pnpm approve-builds '!protobufjs'`, which writes `allowBuilds: { protobufjs: false }` to `pnpm-workspace.yaml`.
- Apalache: `--apalache-version=0.62.4` on every `quint verify`.
- `quint-connect` `=0.1.2`.
- Kani `0.68.0`.

When you bump Quint, regenerate the traces and run every replay. `--mbt` is still marked experimental, so its output format can change.

## Report

- Each spec, its invariants and its consumers.
- `test`, `verify`, and the negative (`buggy`) result.
- Each replay suite's result, and the planted-bug run that failed.
- What was not checked.

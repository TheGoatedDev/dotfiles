# SLOs and alerts

Every service has SLOs. All SLIs are queries over wide events, so they need no extra instrumentation.

## SLIs

| SLI | Good ÷ valid |
|-----|--------------|
| Availability | Requests with a status that is not `5xx` ÷ all requests except `/health` and `/ready`. A `4xx` is good, including `429`: the service worked as designed. |
| Latency | Non-`5xx` requests faster than the threshold of their class ÷ all non-`5xx` requests |
| Jobs | Jobs that succeed within `app.job.deadline_ms` of the first enqueue ÷ all finished jobs. A job is finished when a run succeeds or when `app.job.will_retry` is false. |
| Webhooks | Events delivered within 5 minutes of creation (`app.webhook.age_ms`) ÷ all finished deliveries |

Latency classes, set per route with `app.slo.class`:

| Class | Threshold | Use |
|-------|-----------|-----|
| `interactive` | 300 ms | Reads that block the UI |
| `standard` (default) | 1 s | Most routes |
| `heavy` | 5 s | Exports, reports, uploads |

## Targets

Defaults over a rolling 28 days. A project can raise them.

| SLI | Target | Error budget in 28 days |
|-----|--------|-------------------------|
| Availability | 99.5% | About 3.4 hours of full outage |
| Latency | 95% | 5% of requests |
| Jobs | 99.5% | |
| Webhooks | 99.5% | |

Use 28 days, not 30, so every window has the same number of weekends.

## Burn-rate alerts

Burn rate = observed bad share ÷ (1 − target). At a 99.5% target, a burn rate of 14.4 means 7.2% of requests fail.

| Burn rate | Long window | Short window | Budget used in the long window | Action |
|-----------|-------------|--------------|--------------------------------|--------|
| 14.4× | 1 h | 5 min | About 2% | Page |
| 6× | 6 h | 30 min | About 5% | Page |
| 3× | 1 d | 2 h | About 10% | Ticket |
| 1× | 3 d | 6 h | About 10% | Ticket |

- An alert fires only when both windows are above the rate. The short window makes it stop soon after the problem ends.
- Low traffic: an alert also needs 10 or more bad events in the long window. One failed request at night must not page.
- Each SLO gets all four alerts.
- Do not add other alerts on request paths. Cause-based alerts (disk full, certificate expiry, queue depth) are infrastructure alerts.

## Severities

- **Page:** act now. Where pages go is a per-project choice.
- **Ticket:** act this week. File it in the project's tracker (`development-workflow` skill).

There are no other severities.

## Error budget policy

- When the budget of a window is spent, reliability work for that service comes before new features, until the service is back in budget.
- An incident that uses more than 20% of the budget of a window gets a written postmortem.
- Budget that is left can be spent on risk: faster releases, migrations, experiments.

## Where it lives

SLO definitions are in the project repository. The alert configuration in the backend follows this file, not the reverse.

`docs/slo.md`:

```markdown
| Service | SLI | Target | Notes |
|---------|-----|--------|-------|
| api | Availability | 99.5% | |
| api | Latency | 95% | `interactive`: listOrders, getOrder. `heavy`: exportOrders |
| worker | Jobs | 99.5% | Deadlines: sendEmail 5 min, generateReport 1 h |
```

Every alert links to the query that fired it and to a runbook, `docs/runbooks/<alert-name>.md`:

```markdown
# <alert name>

## What it means
## First three queries
## Known causes and fixes
```

Review the targets each quarter, and after each postmortem.

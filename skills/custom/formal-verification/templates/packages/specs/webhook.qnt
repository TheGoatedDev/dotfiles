// Spec: payment webhook idempotency.
// Consumers: apps/api (TS), apps/worker-py (Python), apps/worker-go (Go), apps/engine (Rust).
// Invariant: a payment event is credited at most once, however often the provider redelivers it.
//
// `fixed` is the real design. `buggy` drops the dedupe and must violate `safe`;
// CI fails if it does not, because then `safe` checks nothing.
module webhook {
  const DEDUPE: bool
  pure val EVENTS = Set(1, 2, 3)
  pure val AMOUNT = 10

  var inbox: List[int]        // deliveries waiting for the service
  var seen: Set[int]          // event ids the service has recorded
  var credits: int -> int     // how many times each event was credited
  var balance: int

  action init = all {
    inbox' = [],
    seen' = Set(),
    credits' = EVENTS.mapBy(_ => 0),
    balance' = 0,
  }

  // Provider: deliver any event, new or a retry of an old one.
  action deliver(e: int): bool = all {
    inbox.length() < 4,
    inbox' = inbox.append(e),
    seen' = seen, credits' = credits, balance' = balance,
  }

  // Service: take the next delivery and credit it.
  action handle: bool = all {
    inbox.length() > 0,
    val e = inbox.head()
    val credit = not(DEDUPE) or not(seen.contains(e))
    all {
      inbox' = inbox.tail(),
      seen' = seen.union(Set(e)),
      credits' = if (credit) credits.setBy(e, n => n + 1) else credits,
      balance' = if (credit) balance + AMOUNT else balance,
    },
  }

  // Every branch of `step` is a named action, so replayers can dispatch on mbt::actionTaken.
  action step = any {
    nondet e = EVENTS.oneOf()
    deliver(e),
    handle,
  }

  val noDoubleCredit = EVENTS.forall(e => credits.get(e) <= 1)
  val balanceMatches = balance == AMOUNT * seen.size()
  val safe = noDoubleCredit and balanceMatches
}

module fixed {
  import webhook(DEDUPE = true).*
}

module buggy {
  import webhook(DEDUPE = false).*
}

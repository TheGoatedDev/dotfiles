//! Replays Quint traces of packages/specs/webhook.qnt against the real Ledger via quint-connect.
//! quint-connect runs `quint run --mbt` itself (`quint` must be on PATH: the crate's
//! package.json lists @informalsystems/quint, so Turbo puts node_modules/.bin on PATH).
//! Pin the seed at build time: `QUINT_SEED=0x5eed cargo nextest run`.
use quint_connect::*;
use rs::Ledger;
use serde::Deserialize;
use std::collections::{BTreeSet, VecDeque};

/// Only the spec variables listed here are compared; others are ignored.
/// Names carry the module path of `main` (`fixed` imports `webhook`).
#[derive(Eq, PartialEq, Deserialize, Debug)]
struct WebhookState {
    #[serde(rename = "fixed::webhook::balance")]
    balance: i64,
    #[serde(rename = "fixed::webhook::seen")]
    seen: BTreeSet<i64>,
}

impl State<WebhookDriver> for WebhookState {
    fn from_driver(d: &WebhookDriver) -> Result<Self> {
        Ok(Self { balance: d.ledger.balance, seen: d.ledger.seen.clone() })
    }
}

#[derive(Default)]
struct WebhookDriver {
    ledger: Ledger,
    inbox: VecDeque<i64>, // the test plays the provider
}

impl Driver for WebhookDriver {
    type State = WebhookState;

    fn step(&mut self, step: &Step) -> Result {
        switch!(step {
            init => *self = Self::default(),
            deliver(e) => self.inbox.push_back(e),
            handle => {
                let e = self.inbox.pop_front().expect("handle with empty inbox");
                self.ledger.handle(e, 10);
            }
        })
    }
}

#[quint_run(
    spec = "../../packages/specs/webhook.qnt", // relative to the crate, at apps/<name>
    main = "fixed",
    max_samples = 50,
    max_steps = 12
)]
fn webhook_conformance() -> impl Driver {
    WebhookDriver::default()
}

"""Replays every Quint ITF trace of packages/specs/webhook.qnt against the real Ledger.

Turbo runs `^traces` first, so the trace files exist and match the current spec.
"""

import json
from pathlib import Path
from typing import Any

import pytest

from ledger import Ledger

# Paths are relative to the package root (pytest runs there), for a package at apps/<name>.
TRACES = sorted((Path.cwd() / "../../packages/specs/traces").glob("*.itf.json"))


# ITF encodes ints as {"#bigint": "1"}, sets as {"#set": [...]}, maps as {"#map": [[k, v]]}.
def to_int(v: dict[str, str]) -> int:
    return int(v["#bigint"])


def to_ints(v: dict[str, list[Any]]) -> set[int]:
    return {to_int(x) for x in v["#set"]}


def strip(state: dict[str, Any]) -> dict[str, Any]:
    """Drop the module path prefix (`fixed::webhook::balance` -> `balance`)."""
    return {k.split("::")[-1]: v for k, v in state.items()}


def test_traces_exist() -> None:
    assert TRACES


@pytest.mark.parametrize("trace", TRACES, ids=lambda p: p.name)
def test_conforms(trace: Path) -> None:
    states = json.loads(trace.read_text())["states"]
    ledger = Ledger()
    inbox: list[int] = []  # the test plays the provider

    for raw in states[1:]:
        s = strip(raw)
        action = s["actionTaken"]
        match action:
            case "deliver":
                inbox.append(to_int(s["nondetPicks"]["e"]["value"]))
            case "handle":
                ledger.handle(inbox.pop(0), 10)
            case _:
                pytest.fail(f"unknown action {action}")

        at = f"state {raw['#meta']['index']} after {action}"
        assert ledger.balance == to_int(s["balance"]), at
        assert ledger.seen == to_ints(s["seen"]), at

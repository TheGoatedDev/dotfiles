// Replays every Quint ITF trace of packages/specs/webhook.qnt against the real Ledger.
// Turbo runs `^traces` first, so the trace files exist and match the current spec.
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, test } from "vitest";
import { Ledger } from "./ledger";

// Paths are relative to the package root (Vitest runs there), for a package at apps/<name>.
const TRACES = join(process.cwd(), "../../packages/specs/traces");

// ITF encodes ints as {"#bigint": "1"}, sets as {"#set": [...]}, maps as {"#map": [[k, v]]}.
type Itf = { "#bigint": string } | { "#set": Itf[] } | Itf[] | Record<string, unknown>;
const int = (v: Itf) => Number((v as { "#bigint": string })["#bigint"]);
const ints = (v: Itf) => (v as { "#set": Itf[] })["#set"].map(int).sort((a, b) => a - b);

// Variables are prefixed with the module path (`fixed::webhook::balance`); drop it.
const vars = (s: Record<string, Itf>) =>
  Object.fromEntries(Object.entries(s).map(([k, v]) => [k.split("::").at(-1), v]));

const files = readdirSync(TRACES).filter((f) => f.endsWith(".itf.json"));

describe("webhook spec conformance", () => {
  test("traces exist", () => expect(files.length).toBeGreaterThan(0));

  test.each(files)("%s", (file) => {
    const { states } = JSON.parse(readFileSync(join(TRACES, file), "utf8"));
    const ledger = new Ledger();
    const inbox: number[] = []; // the test plays the provider

    for (const raw of states.slice(1)) {
      const s = vars(raw);
      const action = s.actionTaken as unknown as string;
      const picks = s.nondetPicks as Record<string, { value: Itf }>;

      switch (action) {
        case "deliver":
          inbox.push(int(picks.e.value));
          break;
        case "handle":
          ledger.handle({ id: inbox.shift()!, amount: 10 });
          break;
        default:
          throw new Error(`unknown action ${action}`);
      }

      const at = `state ${raw["#meta"].index} after ${action}`;
      expect(ledger.balance, at).toBe(int(s.balance));
      expect(ledger.seenIds(), at).toEqual(ints(s.seen));
    }
  });
});

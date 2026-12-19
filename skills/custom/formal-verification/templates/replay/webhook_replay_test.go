// Replays every Quint ITF trace of packages/specs/webhook.qnt against the real Ledger.
// Turbo runs `^traces` first, so the trace files exist and match the current spec.
package ledger

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Relative to the package dir (go test runs there), for a package at apps/<name>.
const traceDir = "../../packages/specs/traces"

// ITF encodes ints as {"#bigint": "1"} and sets as {"#set": [...]}.
type itfInt struct {
	V string `json:"#bigint"`
}

func (b itfInt) Int() int { n, _ := strconv.Atoi(b.V); return n }

type itfIntSet struct {
	Set []itfInt `json:"#set"`
}

func (s itfIntSet) Ints() []int {
	out := make([]int, 0, len(s.Set))
	for _, b := range s.Set {
		out = append(out, b.Int())
	}
	sort.Ints(out)
	return out
}

type webhookState struct {
	Balance itfInt    `json:"balance"`
	Seen    itfIntSet `json:"seen"`
	Action  string    `json:"actionTaken"`
	Picks   struct {
		E struct{ Value itfInt } `json:"e"`
	} `json:"nondetPicks"`
}

// decodeState drops the module path prefix (`fixed::webhook::balance` -> `balance`).
func decodeState(t *testing.T, raw map[string]json.RawMessage) webhookState {
	t.Helper()
	flat := map[string]json.RawMessage{}
	for k, v := range raw {
		if i := strings.LastIndex(k, "::"); i >= 0 {
			k = k[i+2:]
		}
		flat[k] = v
	}
	b, err := json.Marshal(flat)
	require.NoError(t, err)
	var s webhookState
	require.NoError(t, json.Unmarshal(b, &s))
	return s
}

func TestWebhookConformance(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(traceDir, "*.itf.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files, "no traces: run the traces task")

	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			data, err := os.ReadFile(f)
			require.NoError(t, err)
			var trace struct {
				States []map[string]json.RawMessage `json:"states"`
			}
			require.NoError(t, json.Unmarshal(data, &trace))

			l, inbox := New(), []int{} // the test plays the provider
			for i, raw := range trace.States[1:] {
				s := decodeState(t, raw)
				switch s.Action {
				case "deliver":
					inbox = append(inbox, s.Picks.E.Value.Int())
				case "handle":
					l.Handle(inbox[0], 10)
					inbox = inbox[1:]
				default:
					t.Fatalf("unknown action %q", s.Action)
				}
				require.Equal(t, s.Balance.Int(), l.Balance, "state %d after %s: balance", i+1, s.Action)
				require.Equal(t, s.Seen.Ints(), l.SeenIDs(), "state %d after %s: seen", i+1, s.Action)
			}
		})
	}
}

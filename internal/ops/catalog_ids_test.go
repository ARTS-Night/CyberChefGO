package ops_test

import (
	"testing"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/ops"
)

// An implemented op whose ID differs from catalog.ID(name) would show up twice
// (once implemented, once as an unsupported stub) and break official recipes.
func TestImplementedOpsUseOfficialIDs(t *testing.T) {
	official := map[string]bool{}
	for _, o := range catalog.List() {
		official[o.Name] = true
	}
	for _, op := range ops.NewRegistry().List() {
		if op.Supported && official[op.Name] && op.ID != catalog.ID(op.Name) {
			t.Errorf("%q has ID %q, want %q", op.Name, op.ID, catalog.ID(op.Name))
		}
	}
}

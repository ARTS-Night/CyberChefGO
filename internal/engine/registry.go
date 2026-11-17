package engine

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

// Registry maps CyberChef operation IDs to definitions.
type Registry struct {
	mu sync.RWMutex
	op map[string]*Operation
}

func NewRegistry() *Registry {
	return &Registry{op: make(map[string]*Operation)}
}

func (r *Registry) Register(op Operation) {
	if op.ID == "" {
		panic("operation ID must not be empty")
	}
	if op.Supported && op.Runner == nil {
		panic("supported operation has no runner: " + op.ID)
	}
	if op.Ingredients == nil {
		op.Ingredients = []Ingredient{}
	}
	r.mu.Lock()
	r.op[op.ID] = &op
	r.mu.Unlock()
}

func (r *Registry) Get(id string) (*Operation, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	op, ok := r.op[id]
	return op, ok
}

// GetMust returns an operation or panics. Only used while registering
// built-in aliases whose targets are known to exist.
func (r *Registry) GetMust(id string) *Operation {
	op, ok := r.Get(id)
	if !ok {
		panic("unknown operation during registration: " + id)
	}
	return op
}

// List returns definitions sorted by category then name.
func (r *Registry) List() []*Operation {
	r.mu.RLock()
	out := make([]*Operation, 0, len(r.op))
	for _, op := range r.op {
		cp := *op
		cp.Ingredients = append([]Ingredient(nil), op.Ingredients...)
		out = append(out, &cp)
	}
	r.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Category != out[j].Category {
			return out[i].Category < out[j].Category
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// AddUnsupported adds an operation that is known from the official catalogue
// but has no implementation here. Executing it always returns a clear error.
func (r *Registry) AddUnsupported(id, name, category string, flowControl bool) {
	errMsg := ErrUnsupported
	if flowControl {
		errMsg = ErrFlowControl
	}
	r.Register(Operation{
		ID:          id,
		Name:        name,
		Category:    category,
		Description: "Not implemented in CyberChefGO. See OPERATIONS.md for the support matrix.",
		Supported:   false,
		InputType:   "bytes",
		OutputType:  "bytes",
		Mode:        "none",
		FlowControl: flowControl,
		Runner: func(_ context.Context, _ []any, _ *Stream, _ *Env) (*Stream, error) {
			return nil, fmt.Errorf("%w: %s", errMsg, name)
		},
	})
}

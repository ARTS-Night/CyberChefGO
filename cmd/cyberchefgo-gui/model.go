// Pure helpers: the Go counterpart of web/src/model.ts.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"cyberchefgo/internal/engine"
)

// defaultArg mirrors defaultArgs in web/src/model.ts.
func defaultArg(ing engine.Ingredient) any {
	if ing.Value != nil {
		return ing.Value
	}
	first := ""
	if len(ing.Options) > 0 {
		first = ing.Options[0]
	}
	switch ing.Type {
	case "boolean":
		return false
	case "number":
		if ing.Min != nil {
			return *ing.Min
		}
		return 0
	case "option":
		return first
	case "toggleString":
		return map[string]any{"option": first, "string": ""}
	case "structured":
		return map[string]any{}
	}
	return ""
}

// snapshot deep-copies the recipe with the JSON types the engine already expects from the web API.
func snapshot(steps []engine.Step) ([]engine.Step, error) {
	data, err := json.Marshal(steps)
	if err != nil {
		return nil, err
	}
	var out []engine.Step
	return out, json.Unmarshal(data, &out)
}

type recipeEntry struct {
	Op         string `json:"op"`
	ID         string `json:"id,omitempty"`
	Args       []any  `json:"args"`
	Disabled   bool   `json:"disabled,omitempty"`
	Breakpoint bool   `json:"breakpoint,omitempty"`
}

func serializeRecipe(steps []engine.Step) string {
	out := make([]recipeEntry, len(steps))
	for i, s := range steps {
		out[i] = recipeEntry{Op: s.ID, Args: s.Args, Disabled: s.Disabled, Breakpoint: s.Breakpoint}
		if out[i].Args == nil {
			out[i].Args = []any{}
		}
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(data)
}

// parseRecipe accepts [{op,args}], [{id,args}] and {"recipe":[...]}.
func parseRecipe(text string) ([]engine.Step, error) {
	var entries []recipeEntry
	if err := json.Unmarshal([]byte(text), &entries); err != nil {
		var wrapped struct{ Recipe []recipeEntry }
		if json.Unmarshal([]byte(text), &wrapped) != nil || wrapped.Recipe == nil {
			return nil, errors.New("recipe must be a JSON array of operations")
		}
		entries = wrapped.Recipe
	}
	if len(entries) > engine.MaxRecipeSteps {
		return nil, fmt.Errorf("recipe has more than %d steps", engine.MaxRecipeSteps)
	}
	steps := make([]engine.Step, len(entries))
	for i, e := range entries {
		id := cmp.Or(e.Op, e.ID)
		if id == "" {
			return nil, fmt.Errorf("step %d has no operation id", i+1)
		}
		steps[i] = engine.Step{ID: id, Args: e.Args, Disabled: e.Disabled, Breakpoint: e.Breakpoint}
	}
	return steps, nil
}

func isSubsequence(hay, needle string) bool {
	want := []rune(needle)
	i := 0
	for _, r := range hay {
		if i < len(want) && r == want[i] {
			i++
		}
	}
	return i == len(want)
}

// matching is the web UI's search: every token in name or description, best name match first.
func matching(ops []*engine.Operation, query string) []*engine.Operation {
	tokens := strings.Fields(strings.ToLower(query))
	if len(tokens) == 0 {
		return ops
	}
	whole := strings.Join(tokens, " ")
	rank := func(o *engine.Operation) int {
		name := strings.ToLower(o.Name)
		switch {
		case name == whole:
			return 0
		case strings.HasPrefix(name, whole):
			return 1
		case strings.Contains(name, whole):
			return 2
		case slices.ContainsFunc(tokens, func(t string) bool { return strings.Contains(name, t) }):
			return 3
		}
		return 4
	}
	var out []*engine.Operation
	for _, o := range ops {
		hay := strings.ToLower(o.Name + " " + o.Description)
		if !slices.ContainsFunc(tokens, func(t string) bool { return !strings.Contains(hay, t) && !isSubsequence(hay, t) }) {
			out = append(out, o)
		}
	}
	slices.SortStableFunc(out, func(a, b *engine.Operation) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.Name, b.Name))
	})
	return out
}

// hexDump renders the first limit bytes; total is the size of the whole data.
func hexDump(data []byte, total int64, limit int) string {
	shown := data[:min(len(data), limit)]
	var b strings.Builder
	for off := 0; off < len(shown); off += 16 {
		chunk := shown[off:min(off+16, len(shown))]
		fmt.Fprintf(&b, "%08x  %-48s ", off, fmt.Sprintf("% x", chunk))
		for _, c := range chunk {
			if c < 0x20 || c > 0x7e {
				c = '.'
			}
			b.WriteByte(c)
		}
		b.WriteByte('\n')
	}
	if total > int64(len(shown)) {
		fmt.Fprintf(&b, "... %d more bytes (%d total) — save for full data", total-int64(len(shown)), total)
	}
	return b.String()
}

func formatBytes(n int64) string {
	switch {
	case n < 1<<10:
		return fmt.Sprintf("%d B", n)
	case n < 1<<20:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
}

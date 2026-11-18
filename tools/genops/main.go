// Command genops regenerates the operation matrix inside OPERATIONS.md from the
// live registry, so the document cannot drift from what is really implemented.
//
//	go run ./tools/genops            (from the repository root)
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

const (
	begin = "<!-- BEGIN GENERATED OPERATIONS -->"
	end   = "<!-- END GENERATED OPERATIONS -->"
)

func ingredientSummary(op *engine.Operation) string {
	if len(op.Ingredients) == 0 {
		return "—"
	}
	parts := make([]string, 0, len(op.Ingredients))
	for _, ing := range op.Ingredients {
		v := fmt.Sprint(ing.Value)
		if len(v) > 24 {
			v = v[:24] + "…"
		}
		v = strings.NewReplacer("|", "\\|", "\n", " ", "`", "'").Replace(v)
		parts = append(parts, fmt.Sprintf("`%s: %s = %s`", strings.ReplaceAll(ing.Name, "|", "/"), ing.Type, v))
	}
	return strings.Join(parts, ", ")
}

func main() {
	list := ops.NewRegistry().List()
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Category != list[j].Category {
			return list[i].Category < list[j].Category
		}
		return list[i].Name < list[j].Name
	})
	done, flow, todo := 0, 0, 0
	var rows strings.Builder
	rows.WriteString("| CyberChef 操作名 | recipe ID | カテゴリ | 状態 | 処理方式 | ingredients (name: type = default) |\n|---|---|---|---|---|---|\n")
	for _, op := range list {
		status := "✅"
		switch {
		case op.Supported:
			done++
		case op.FlowControl:
			status, flow = "🚧", flow+1
		default:
			status, todo = "❌", todo+1
		}
		mode := op.Mode
		if mode == "" || mode == "none" {
			mode = "—"
		}
		fmt.Fprintf(&rows, "| %s | `%s` | %s | %s | %s | %s |\n", strings.ReplaceAll(op.Name, "|", "\\|"), op.ID, op.Category, status, mode, ingredientSummary(op))
	}
	section := fmt.Sprintf("%s\n\n全 %d 件: ✅ 実装済み %d 件 / 🚧 制御フロー未対応 %d 件 / ❌ 未実装 %d 件。この表は `go run ./tools/genops` が実際の登録状態から生成します（手で編集しないでください）。\n\n%s\n%s", begin, len(list), done, flow, todo, rows.String(), end)

	raw, err := os.ReadFile("OPERATIONS.md")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := string(raw)
	i, j := strings.Index(text, begin), strings.Index(text, end)
	if i < 0 || j < i {
		fmt.Fprintln(os.Stderr, "markers not found in OPERATIONS.md")
		os.Exit(1)
	}
	text = text[:i] + section + text[j+len(end):]
	if err := os.WriteFile("OPERATIONS.md", []byte(text), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("OPERATIONS.md updated: %d implemented, %d flow-control stubs, %d not implemented\n", done, flow, todo)
}

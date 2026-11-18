package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/PaesslerAG/jsonpath"
	"github.com/PuerkitoBio/goquery"
	"github.com/antchfx/xmlquery"
	"github.com/aymerick/raymond"
	"github.com/jsonata-go/jsonata"

	"cyberchefgo/internal/engine"
)

// extractorsMoreDelimiter decodes CyberChef's binaryShortString ingredient.
func extractorsMoreDelimiter(args []any, i int, def string) (string, error) {
	raw := engine.ArgString(args, i, def)
	if raw == "" {
		return "", nil
	}
	return parseEscapedChars(raw)
}

// ---------------------------------------------------------------------------
// XPath expression
// ---------------------------------------------------------------------------

func extractorsMoreXPath(data []byte, args []any) ([]byte, error) {
	query := engine.ArgString(args, 0, "")
	delimiter, err := extractorsMoreDelimiter(args, 1, `\n`)
	if err != nil {
		return nil, err
	}
	if query == "" || len(data) == 0 {
		return []byte{}, nil
	}
	doc, err := xmlquery.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid input XML: %w", err)
	}
	nodes, err := xmlquery.QueryAll(doc, query)
	if err != nil || len(nodes) == 0 {
		// Scalar XPath functions such as string() or count() do not select
		// nodes; try the single-value API as a fallback.
		if one, e2 := xmlquery.Query(doc, query); e2 == nil && one != nil {
			nodes = []*xmlquery.Node{one}
		} else if err != nil {
			return nil, fmt.Errorf("invalid XPath: %w", err)
		}
	}
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		switch n.Type {
		case xmlquery.TextNode, xmlquery.AttributeNode:
			out = append(out, n.InnerText())
		default:
			out = append(out, n.OutputXML(true))
		}
	}
	return []byte(strings.Join(out, delimiter)), nil
}

// ---------------------------------------------------------------------------
// JPath expression
// ---------------------------------------------------------------------------

func extractorsMoreJPath(data []byte, args []any) ([]byte, error) {
	query := engine.ArgString(args, 0, "")
	delimiter, err := extractorsMoreDelimiter(args, 1, `\n`)
	if err != nil {
		return nil, err
	}
	var obj any
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("invalid input JSON: %w", err)
	}
	result, err := jsonpath.Get(query, obj)
	if err != nil {
		return nil, fmt.Errorf("invalid JPath expression: %w", err)
	}
	values := extractorsMoreJSONPathValues(query, result)
	out := make([]string, 0, len(values))
	for _, v := range values {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		out = append(out, string(b))
	}
	return []byte(strings.Join(out, delimiter)), nil
}

// extractorsMoreJSONPathValues decides whether jsonpath.Get returned one
// value or a collection of results. CyberChef's JSONPath always returns an
// array, so wildcard/filter/recursive queries must be flattened here.
func extractorsMoreJSONPathValues(query string, result any) []any {
	multi := strings.Contains(query, "*") || strings.Contains(query, "..") ||
		strings.Contains(query, "?(") || strings.Contains(query, ",")
	if multi {
		if list, ok := result.([]any); ok {
			return list
		}
	}
	return []any{result}
}

// ---------------------------------------------------------------------------
// Jsonata Query
// ---------------------------------------------------------------------------

func extractorsMoreJsonata(data []byte, args []any) ([]byte, error) {
	query := engine.ArgString(args, 0, "string")
	var obj any
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("invalid input JSON: %w", err)
	}
	inst, err := jsonata.OpenLatest()
	if err != nil {
		return nil, err
	}
	expr, err := inst.Compile(query, false)
	if err != nil {
		return nil, fmt.Errorf("invalid Jsonata expression: %w", err)
	}
	expr.SetMaxDepth(100)
	expr.SetMaxTime(5000)
	expr.SetMaxRange(10000)
	out, err := expr.Evaluate(data, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid Jsonata expression: %w", err)
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return []byte(`""`), nil
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// CSS selector
// ---------------------------------------------------------------------------

func extractorsMoreCSS(data []byte, args []any) ([]byte, error) {
	query := engine.ArgString(args, 0, "")
	delimiter, err := extractorsMoreDelimiter(args, 1, `\n`)
	if err != nil {
		return nil, err
	}
	if query == "" || len(data) == 0 {
		return []byte{}, nil
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("invalid input HTML: %w", err)
	}
	selection := doc.Find(query)
	out := make([]string, 0, selection.Length())
	selection.Each(func(_ int, s *goquery.Selection) {
		if html, e := goquery.OuterHtml(s); e == nil {
			out = append(out, html)
		}
	})
	return []byte(strings.Join(out, delimiter)), nil
}

// ---------------------------------------------------------------------------
// Template (Handlebars / Mustache)
// ---------------------------------------------------------------------------

func extractorsMoreTemplate(data []byte, args []any) ([]byte, error) {
	templateStr := engine.ArgString(args, 0, "")
	var ctx any
	if err := json.Unmarshal(data, &ctx); err != nil {
		return nil, fmt.Errorf("invalid input JSON: %w", err)
	}
	tmpl, err := raymond.Parse(templateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid template: %w", err)
	}
	out, err := tmpl.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("template render failed: %w", err)
	}
	return []byte(out), nil
}

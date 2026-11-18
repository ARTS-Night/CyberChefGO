package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/itchyny/gojq"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/xml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
	"html"
	"io"
	"regexp"
	"strings"
)

func codetidyWhole(ctx context.Context, in *engine.Stream, fn func([]byte) ([]byte, error)) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		b, e := io.ReadAll(io.LimitReader(r, engine.MaxOutput+1))
		if e != nil {
			return e
		}
		if int64(len(b)) > engine.MaxOutput {
			return engine.ErrLimitExceeded
		}
		out, e := fn(b)
		if e != nil {
			return e
		}
		_, e = w.Write(out)
		return e
	})
}
func codetidyAdd(reg *engine.Registry, name string, ingredients []engine.Ingredient, fn func(context.Context, []any, []byte) ([]byte, error)) {
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Code tidy", Description: name, Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return codetidyWhole(ctx, in, func(b []byte) ([]byte, error) { return fn(ctx, args, b) }), nil
	}})
}
func codetidyHighlight(code, lang string) (string, error) {
	var l = lexers.Get(lang)
	if lang == "auto detect" || lang == "" {
		l = lexers.Analyse(code)
	}
	if l == nil {
		return "", fmt.Errorf("unknown language %q", lang)
	}
	it, e := l.Tokenise(nil, code)
	if e != nil {
		return "", e
	}
	var b bytes.Buffer
	e = chromahtml.New(chromahtml.WithClasses(true), chromahtml.WithPreWrapper(codetidyNoWrapper{})).Format(&b, styles.Fallback, it)
	return b.String(), e
}

type codetidyNoWrapper struct{}

func (codetidyNoWrapper) Start(code bool, style string) string { return "" }
func (codetidyNoWrapper) End(code bool) string                 { return "" }
func registerCodeTidyExtra(reg *engine.Registry) {
	codetidyAdd(reg, "Jq", []engine.Ingredient{{Name: "Query", Type: "string", Value: ""}, {Name: "Raw", Type: "boolean", Value: false}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		var v any
		if e := json.Unmarshal(b, &v); e != nil {
			return nil, e
		}
		q, e := gojq.Parse(engine.ArgString(a, 0, ""))
		if e != nil {
			return nil, e
		}
		it := q.RunWithContext(ctx, v)
		var last any
		found := false
		for {
			v, ok := it.Next()
			if !ok {
				break
			}
			if err, ok := v.(error); ok {
				return nil, err
			}
			last = v
			found = true
		}
		if !found {
			return []byte(""), nil
		}
		if s, ok := last.(string); ok && engine.ArgBool(a, 1, false) {
			return []byte(s), nil
		}
		return json.Marshal(last)
	})
	for _, x := range []struct{ name, mime string }{{"CSS Minify", "text/css"}, {"JavaScript Minify", "text/javascript"}, {"XML Minify", "text/xml"}} {
		x := x
		var ing []engine.Ingredient
		if x.name != "JavaScript Minify" {
			ing = []engine.Ingredient{{Name: "Preserve comments", Type: "boolean", Value: false}}
		}
		codetidyAdd(reg, x.name, ing, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			m := minify.New()
			m.AddFunc("text/css", css.Minify)
			m.AddFunc("text/javascript", js.Minify)
			m.AddFunc("text/xml", xml.Minify)
			if x.name != "JavaScript Minify" && engine.ArgBool(a, 0, false) {
				return codetidyPreserveMinify(m, x.mime, b)
			}
			return m.Bytes(x.mime, b)
		})
	}
	codetidyAdd(reg, "Syntax highlighter", []engine.Ingredient{{Name: "Language", Type: "option", Value: "auto detect", Options: append([]string{"auto detect"}, lexers.Names(false)...)}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		s, e := codetidyHighlight(string(b), engine.ArgString(a, 0, "auto detect"))
		return []byte(s), e
	})
	codetidyAdd(reg, "Render Markdown", []engine.Ingredient{{Name: "Autoconvert URLs to links", Type: "boolean", Value: false}, {Name: "Enable syntax highlighting", Type: "boolean", Value: true}, {Name: "Open links in new tab.", Type: "boolean", Value: false}}, codetidyMarkdown)
}

var codetidyCSSComments = regexp.MustCompile(`/\*[\s\S]*?\*/`)
var codetidyXMLComments = regexp.MustCompile(`<!--[\s\S]*?-->`)

func codetidyPreserveMinify(m *minify.M, mime string, b []byte) ([]byte, error) {
	re := codetidyCSSComments
	if mime == "text/xml" {
		re = codetidyXMLComments
	}
	prefix := "codetidycomment"
	for bytes.Contains(b, []byte(prefix)) {
		prefix += "x"
	}
	var comments [][]byte
	b = re.ReplaceAllFunc(b, func(v []byte) []byte {
		i := len(comments)
		comments = append(comments, append([]byte(nil), v...))
		if mime == "text/xml" {
			return []byte(fmt.Sprintf("<%s%d/>", prefix, i))
		}
		return []byte(fmt.Sprintf("/*!%s%d*/", prefix, i))
	})
	out, e := m.Bytes(mime, b)
	if e != nil {
		return nil, e
	}
	for i, v := range comments {
		var marker string
		if mime == "text/xml" {
			marker = fmt.Sprintf("<%s%d/>", prefix, i)
		} else {
			marker = fmt.Sprintf("/*!%s%d*/", prefix, i)
		}
		out = bytes.ReplaceAll(out, []byte(marker), v)
	}
	return out, nil
}
func codetidyMarkdown(ctx context.Context, a []any, b []byte) ([]byte, error) {
	opts := []goldmark.Option{}
	if engine.ArgBool(a, 0, false) {
		opts = append(opts, goldmark.WithExtensions(extension.Linkify))
	}
	if engine.ArgBool(a, 1, true) {
		opts = append(opts, goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(codetidyMarkdownRenderer{}, 100))))
	}
	var out bytes.Buffer
	if e := goldmark.New(opts...).Convert(b, &out); e != nil {
		return nil, e
	}
	s := out.String()
	if engine.ArgBool(a, 2, false) {
		s = strings.ReplaceAll(s, "<a href=", "<a target=\"_blank\" href=")
	}
	return []byte(`<div style="font-family: var(--primary-font-family)">` + s + `</div>`), nil
}

type codetidyMarkdownRenderer struct{}

func (codetidyMarkdownRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindFencedCodeBlock, codetidyRenderFence)
}
func codetidyRenderFence(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	lang := string(n.Language(source))
	var code strings.Builder
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		code.Write(line.Value(source))
	}
	s := html.EscapeString(code.String())
	if lang != "" {
		if h, e := codetidyHighlight(code.String(), lang); e == nil {
			s = h
		}
	}
	if lang != "" {
		fmt.Fprintf(w, "<pre><code class=\"language-%s\">%s</code></pre>\n", html.EscapeString(lang), s)
	} else {
		fmt.Fprintf(w, "<pre><code>%s</code></pre>\n", s)
	}
	return ast.WalkSkipChildren, nil
}

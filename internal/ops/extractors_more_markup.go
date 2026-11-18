package ops

import (
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

type extractorsMoreNode struct {
	name, raw, text string
	attrs           map[string]string
	children        []*extractorsMoreNode
	parent          *extractorsMoreNode
	start           int
}

func extractorsMoreXML(data []byte) (*extractorsMoreNode, error) {
	root := &extractorsMoreNode{}
	cur := root
	d := xml.NewDecoder(strings.NewReader(string(data)))
	for {
		start := int(d.InputOffset())
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &extractorsMoreNode{name: t.Name.Local, attrs: map[string]string{}, parent: cur, start: start}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			cur.children = append(cur.children, n)
			cur = n
		case xml.EndElement:
			cur.raw = string(data[cur.start:int(d.InputOffset())])
			cur = cur.parent
		case xml.CharData:
			cur.children = append(cur.children, &extractorsMoreNode{name: "text()", text: string(t), parent: cur})
		}
	}
	return root, nil
}
func extractorsMoreTextContent(n *extractorsMoreNode) string {
	if n.name == "text()" || strings.HasPrefix(n.name, "@") {
		return n.text
	}
	var s strings.Builder
	for _, c := range n.children {
		s.WriteString(extractorsMoreTextContent(c))
	}
	return s.String()
}
func extractorsMoreXPath(data []byte, args []any) ([]byte, error) {
	q := engine.ArgString(args, 0, "")
	if q == "" || len(data) == 0 {
		return []byte{}, nil
	}
	root, e := extractorsMoreXML(data)
	if e != nil {
		return nil, fmt.Errorf("invalid input XML: %w", e)
	}
	d, e := extractorsMoreDelimiter(args, 1, `\n`)
	if e != nil {
		return nil, e
	}
	nodes := []*extractorsMoreNode{root}
	for len(q) > 0 {
		desc := false
		if strings.HasPrefix(q, "//") {
			desc = true
			q = q[2:]
		} else if q[0] == '/' {
			q = q[1:]
		}
		if q == "" {
			return nil, fmt.Errorf("invalid XPath")
		}
		i, depth := 0, 0
		quote := byte(0)
		for i < len(q) {
			c := q[i]
			if quote != 0 {
				if c == quote {
					quote = 0
				}
			} else if c == '\'' || c == '"' {
				quote = c
			} else if c == '[' {
				depth++
			} else if c == ']' {
				depth--
			} else if c == '/' && depth == 0 {
				break
			}
			i++
		}
		if depth != 0 || quote != 0 {
			return nil, fmt.Errorf("invalid XPath")
		}
		step := q[:i]
		q = q[i:]
		name := step
		preds := []string{}
		if j := strings.IndexByte(step, '['); j >= 0 {
			name = step[:j]
			rest := step[j:]
			for len(rest) > 0 {
				if rest[0] != '[' {
					return nil, fmt.Errorf("invalid predicate")
				}
				end := strings.IndexByte(rest, ']')
				if end < 0 {
					return nil, fmt.Errorf("invalid predicate")
				}
				preds = append(preds, strings.TrimSpace(rest[1:end]))
				rest = rest[end+1:]
			}
		}
		if name == "" {
			return nil, fmt.Errorf("invalid XPath step")
		}
		next := []*extractorsMoreNode{}
		for _, n := range nodes {
			contexts := []*extractorsMoreNode{n}
			if desc {
				var walk func(*extractorsMoreNode)
				walk = func(x *extractorsMoreNode) {
					for _, c := range x.children {
						if c.name != "text()" {
							contexts = append(contexts, c)
							walk(c)
						}
					}
				}
				walk(n)
			}
			for _, ctx := range contexts {
				matches := []*extractorsMoreNode{}
				if strings.HasPrefix(name, "@") {
					if v, ok := ctx.attrs[name[1:]]; ok {
						matches = append(matches, &extractorsMoreNode{name: name, text: v})
					}
				} else {
					for _, c := range ctx.children {
						if name == c.name || name == "*" && c.name != "text()" {
							matches = append(matches, c)
						}
					}
				}
				for _, p := range preds {
					filtered := []*extractorsMoreNode{}
					for idx, c := range matches {
						ok, e := extractorsMoreXPathPredicate(c, p, idx+1)
						if e != nil {
							return nil, e
						}
						if ok {
							filtered = append(filtered, c)
						}
					}
					matches = filtered
				}
				next = append(next, matches...)
			}
		}
		nodes = next
	}
	out := []string{}
	for _, n := range nodes {
		if n.name == "text()" || strings.HasPrefix(n.name, "@") {
			out = append(out, n.text)
		} else {
			out = append(out, n.raw)
		}
	}
	return []byte(strings.Join(out, d)), nil
}

var extractorsMoreXPathAttr = regexp.MustCompile(`^@([\w:-]+)\s*=\s*['"]([^'"]*)['"]$`)
var extractorsMoreXPathContains = regexp.MustCompile(`^contains\(\s*(@[\w:-]+|text\(\)|\.)\s*,\s*['"]([^'"]*)['"]\s*\)$`)
var extractorsMoreXPathPosition = regexp.MustCompile(`^position\(\)\s*=\s*(\d+)$`)

func extractorsMoreXPathPredicate(n *extractorsMoreNode, p string, pos int) (bool, error) {
	if v, e := strconv.Atoi(p); e == nil {
		return pos == v, nil
	}
	if m := extractorsMoreXPathPosition.FindStringSubmatch(p); m != nil {
		v, _ := strconv.Atoi(m[1])
		return pos == v, nil
	}
	if m := extractorsMoreXPathAttr.FindStringSubmatch(p); m != nil {
		v, ok := n.attrs[m[1]]
		return ok && v == m[2], nil
	}
	if m := extractorsMoreXPathContains.FindStringSubmatch(p); m != nil {
		s := extractorsMoreTextContent(n)
		if strings.HasPrefix(m[1], "@") {
			s = n.attrs[m[1][1:]]
		}
		return strings.Contains(s, m[2]), nil
	}
	return false, fmt.Errorf("unsupported XPath predicate %s", p)
}

var extractorsMoreHTMLTag = regexp.MustCompile(`(?s)<!--.*?-->|<![^>]*>|</?[^>]+>`)
var extractorsMoreHTMLAttr = regexp.MustCompile(`([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?`)

func extractorsMoreHTML(data string) *extractorsMoreNode {
	root := &extractorsMoreNode{}
	cur := root
	void := map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true, "input": true, "link": true, "meta": true, "param": true, "source": true, "track": true, "wbr": true}
	for _, loc := range extractorsMoreHTMLTag.FindAllStringIndex(data, -1) {
		tag := data[loc[0]:loc[1]]
		if strings.HasPrefix(tag, "<!") {
			continue
		}
		if strings.HasPrefix(tag, "</") {
			name := strings.ToLower(strings.TrimSpace(tag[2 : len(tag)-1]))
			for n := cur; n != root; n = n.parent {
				if n.name == name {
					n.raw = data[n.start:loc[1]]
					cur = n.parent
					break
				}
			}
			continue
		}
		fields := extractorsMoreHTMLAttr.FindAllStringSubmatch(tag[1:len(tag)-1], -1)
		if len(fields) == 0 {
			continue
		}
		name := strings.ToLower(fields[0][1])
		n := &extractorsMoreNode{name: name, attrs: map[string]string{}, parent: cur, start: loc[0]}
		for _, a := range fields[1:] {
			val := a[2]
			if val == "" {
				val = a[3]
			}
			if val == "" {
				val = a[4]
			}
			n.attrs[strings.ToLower(a[1])] = val
		}
		cur.children = append(cur.children, n)
		if void[name] || strings.HasSuffix(tag, "/>") {
			n.raw = tag
		} else {
			cur = n
		}
	}
	for n := cur; n != root; n = n.parent {
		n.raw = data[n.start:]
	}
	return root
}

var extractorsMoreCSSPart = regexp.MustCompile(`^(\*|[\w-]+)?((?:[.#][\w-]+|\[[^\]]+\])*)$`)
var extractorsMoreCSSTest = regexp.MustCompile(`[.#][\w-]+|\[[^\]]+\]`)

func extractorsMoreCSSMatch(n *extractorsMoreNode, s string) (bool, error) {
	m := extractorsMoreCSSPart.FindStringSubmatch(s)
	if m == nil || s == "" {
		return false, fmt.Errorf("unsupported CSS selector %s", s)
	}
	if m[1] != "" && m[1] != "*" && n.name != strings.ToLower(m[1]) {
		return false, nil
	}
	for _, x := range extractorsMoreCSSTest.FindAllString(m[2], -1) {
		switch x[0] {
		case '#':
			if n.attrs["id"] != x[1:] {
				return false, nil
			}
		case '.':
			found := false
			for _, c := range strings.Fields(n.attrs["class"]) {
				if c == x[1:] {
					found = true
				}
			}
			if !found {
				return false, nil
			}
		case '[':
			p := strings.SplitN(x[1:len(x)-1], "=", 2)
			v, ok := n.attrs[strings.ToLower(strings.TrimSpace(p[0]))]
			if !ok {
				return false, nil
			}
			if len(p) == 2 && v != strings.Trim(strings.TrimSpace(p[1]), `"'`) {
				return false, nil
			}
		}
	}
	return true, nil
}
func extractorsMoreCSS(data []byte, args []any) ([]byte, error) {
	q := engine.ArgString(args, 0, "")
	if q == "" || len(data) == 0 {
		return []byte{}, nil
	}
	d, e := extractorsMoreDelimiter(args, 1, `\n`)
	if e != nil {
		return nil, e
	}
	root := extractorsMoreHTML(string(data))
	groups := strings.Split(q, ",")
	type selector struct{ parts, combs []string }
	sels := []selector{}
	for _, g := range groups {
		g = strings.ReplaceAll(g, ">", " > ")
		fields := strings.Fields(g)
		s := selector{}
		comb := " "
		for _, f := range fields {
			if f == ">" {
				comb = ">"
				continue
			}
			if _, e := extractorsMoreCSSMatch(&extractorsMoreNode{attrs: map[string]string{}}, f); e != nil {
				return nil, e
			}
			if len(s.parts) > 0 {
				s.combs = append(s.combs, comb)
			}
			s.parts = append(s.parts, f)
			comb = " "
		}
		if len(s.parts) == 0 {
			return nil, fmt.Errorf("empty selector")
		}
		sels = append(sels, s)
	}
	out := []string{}
	var walk func(*extractorsMoreNode)
	walk = func(n *extractorsMoreNode) {
		for _, c := range n.children {
			for _, s := range sels {
				ok, _ := extractorsMoreCSSMatch(c, s.parts[len(s.parts)-1])
				p := c.parent
				for i := len(s.parts) - 2; ok && i >= 0; i-- {
					if s.combs[i] == ">" {
						if p == nil {
							ok = false
						} else {
							ok, _ = extractorsMoreCSSMatch(p, s.parts[i])
							p = p.parent
						}
					} else {
						found := false
						for p != nil {
							m, _ := extractorsMoreCSSMatch(p, s.parts[i])
							p = p.parent
							if m {
								found = true
								break
							}
						}
						ok = found
					}
				}
				if ok {
					out = append(out, c.raw)
					break
				}
			}
			walk(c)
		}
	}
	walk(root)
	return []byte(strings.Join(out, d)), nil
}

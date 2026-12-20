package web

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"regexp"
	"strings"
	"sync"

	mathml "github.com/filippo-agent/goldmark-mathml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// markdown renders GitHub markdown with its mathematics, $…$ and $$…$$, as MathML on the server.
// Raw HTML stays out. A formula Temml cannot read, often one still being streamed, shows as its
// source instead of failing the whole text.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM, mathml.New(mathml.WithErrorFallback(nil))),
	goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&cachedMath{}, 50))))

// formulas renders one formula alone; cachedMath asks it once per formula. (The lowest priority
// is registered last, so cachedMath, at 50, replaces the renderer of the extension, at 100.)
var formulas = goldmark.New(goldmark.WithExtensions(mathml.New(mathml.WithErrorFallback(nil))))

// cachedMath keeps the MathML of each formula: a streamed answer is rendered again each time it
// grows, and Temml takes about a millisecond a formula.
type cachedMath struct {
	mu   sync.Mutex
	seen map[string]string
}

func (c *cachedMath) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(mathml.KindInline, c.render)
	reg.Register(mathml.KindBlock, c.render)
}

func (c *cachedMath) render(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	var key string
	switch n := node.(type) {
	case *mathml.Inline:
		key = fmt.Sprintf("i%t\x00%s", n.Display, n.Equation)
	case *mathml.Block:
		key = "b\x00" + string(n.Equation)
	}
	c.mu.Lock()
	html, ok := c.seen[key]
	c.mu.Unlock()
	if !ok {
		var buf bytes.Buffer
		if err := formulas.Renderer().Render(&buf, source, node); err != nil {
			return ast.WalkStop, err
		}
		html = buf.String()
		c.mu.Lock()
		if c.seen == nil || len(c.seen) > 5000 {
			c.seen = map[string]string{}
		}
		c.seen[key] = html
		c.mu.Unlock()
	}
	_, err := w.WriteString(html)
	return ast.WalkSkipChildren, err
}

// Markdown is text written in markdown as HTML.
func Markdown(text string) (string, error) {
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(text), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// inlineMath is $…$ the way GitHub reads it: no space just inside the dollars, so that « 5 $ et
// 6 $ » stays text.
var inlineMath = regexp.MustCompile(`\$([^\s$](?:[^$\n]*[^\s$])?)\$`)

// MathText is plain text whose $…$ are shown as MathML; the rest is escaped as is.
func MathText(text string) string {
	var out strings.Builder
	last := 0
	for _, m := range inlineMath.FindAllStringSubmatchIndex(text, -1) {
		out.WriteString(html.EscapeString(text[last:m[0]]))
		rendered, err := Markdown(text[m[0]:m[1]])
		inner := strings.TrimSpace(rendered)
		inner = strings.TrimSuffix(strings.TrimPrefix(inner, "<p>"), "</p>")
		if err != nil || !strings.HasPrefix(inner, "<math") {
			inner = html.EscapeString(text[m[0]:m[1]])
		}
		out.WriteString(inner)
		last = m[1]
	}
	out.WriteString(html.EscapeString(text[last:]))
	return out.String()
}

// withMath adds the stylesheet and font of the MathML under mathml/.
type withMath struct{ fs.FS }

func (f withMath) Open(name string) (fs.File, error) {
	if rest, ok := strings.CutPrefix(name, "mathml/"); ok {
		return mathml.Assets().Open(rest)
	}
	return f.FS.Open(name)
}

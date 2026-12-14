package web

import (
	"bytes"
	"html"
	"net/http"
	"strings"
)

// Translate replaces, in a page drawn by the site, the texts that the table knows: a text
// between two tags whole, or the title, aria-label, placeholder and alt of a tag. The key is the
// text as the site writes it, without the spaces around it. Everything else is left as it is,
// so an empty table gives the page back.
func Translate(table map[string]string, page []byte) []byte {
	if len(table) == 0 {
		return page
	}
	var out bytes.Buffer
	out.Grow(len(page) + len(page)/8)
	for i := 0; i < len(page); {
		if page[i] != '<' {
			j := bytes.IndexByte(page[i:], '<')
			if j < 0 {
				j = len(page) - i
			}
			out.WriteString(text(table, string(page[i:i+j])))
			i += j
			continue
		}
		if bytes.HasPrefix(page[i:], []byte("<!--")) {
			j := bytes.Index(page[i:], []byte("-->"))
			if j < 0 {
				j = len(page) - i - 3
			}
			out.Write(page[i : i+j+3])
			i += j + 3
			continue
		}
		j := bytes.IndexByte(page[i:], '>')
		if j < 0 {
			out.Write(page[i:])
			break
		}
		tag := string(page[i : i+j+1])
		out.WriteString(attributes(table, tag))
		i += j + 1
		// The content of these is code or what the student types: it is not translated.
		name := tagName(tag)
		if name == "script" || name == "style" || name == "textarea" {
			end := bytes.Index(bytes.ToLower(page[i:]), []byte("</"+name))
			if end < 0 {
				end = len(page) - i
			}
			out.Write(page[i : i+end])
			i += end
		}
	}
	return out.Bytes()
}

func tagName(tag string) string {
	tag = strings.TrimPrefix(tag, "<")
	end := strings.IndexAny(tag, " \t\r\n/>")
	if end < 0 {
		return ""
	}
	return strings.ToLower(tag[:end])
}

// text translates the text between two tags.
func text(table map[string]string, s string) string {
	words := strings.Fields(html.UnescapeString(s))
	if len(words) == 0 {
		return s
	}
	to, ok := table[strings.Join(words, " ")]
	if !ok {
		return s
	}
	lead := s[:len(s)-len(strings.TrimLeft(s, " \t\r\n"))]
	trail := s[len(strings.TrimRight(s, " \t\r\n")):]
	return lead + html.EscapeString(to) + trail
}

var translated = []string{"title", "aria-label", "placeholder", "alt"}

// attributes translates the attributes of a tag that are read by the student.
func attributes(table map[string]string, tag string) string {
	if strings.HasPrefix(tag, "</") || strings.HasPrefix(tag, "<!") {
		return tag
	}
	for _, name := range translated {
		for from := 0; ; {
			k := strings.Index(tag[from:], " "+name+`="`)
			if k < 0 {
				break
			}
			start := from + k + len(name) + 3
			end := strings.IndexByte(tag[start:], '"')
			if end < 0 {
				break
			}
			value := tag[start : start+end]
			if to, ok := table[strings.Join(strings.Fields(html.UnescapeString(value)), " ")]; ok {
				repl := html.EscapeString(to)
				tag = tag[:start] + repl + tag[start+end:]
				end = len(repl)
			}
			from = start + end
		}
	}
	return tag
}

// Interface translates the pages of next with the table the request has, if any. What is not a
// page (files, a WebSocket) goes through untouched.
func Interface(next http.Handler, table func(*http.Request) map[string]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := table(r)
		if len(t) == 0 || r.Header.Get("Upgrade") != "" {
			next.ServeHTTP(w, r)
			return
		}
		tw := &translating{ResponseWriter: w, table: t}
		next.ServeHTTP(tw, r)
		tw.finish()
	})
}

type translating struct {
	http.ResponseWriter
	table  map[string]string
	status int
	buf    bytes.Buffer
	pass   bool
	known  bool
}

func (t *translating) decide() {
	if t.known {
		return
	}
	t.known = true
	t.pass = !strings.HasPrefix(t.Header().Get("Content-Type"), "text/html")
	if !t.pass {
		t.Header().Del("Content-Length")
	}
}

func (t *translating) WriteHeader(status int) {
	t.decide()
	if t.pass {
		t.ResponseWriter.WriteHeader(status)
		return
	}
	t.status = status
}

func (t *translating) Write(p []byte) (int, error) {
	t.decide()
	if t.pass {
		return t.ResponseWriter.Write(p)
	}
	return t.buf.Write(p)
}

func (t *translating) Flush() {
	if f, ok := t.ResponseWriter.(http.Flusher); ok && t.pass {
		f.Flush()
	}
}

func (t *translating) finish() {
	if t.pass || !t.known {
		return
	}
	if t.status != 0 {
		t.ResponseWriter.WriteHeader(t.status)
	}
	_, _ = t.ResponseWriter.Write(Translate(t.table, t.buf.Bytes()))
}

func htmlUnescape(s string) string { return html.UnescapeString(s) }

// Package web holds the templates and static assets of the browser UI.
// Generated files (*_templ.go, assets/app.css) are not committed: run `just generate`.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

//go:embed assets
var assets embed.FS

// Assets returns the static files served under /assets/, with mathml/ for the formulas.
func Assets() fs.FS {
	sub, err := fs.Sub(assets, "assets")
	if err != nil {
		panic(err) // the directory is fixed at build time
	}
	return withMath{sub}
}

// heavy are the files that almost never change and that weigh the most: the browser keeps them
// for a year without asking. After that, and for every other file, it asks and gets a 304.
var heavy = map[string]bool{
	".glb": true, ".woff": true, ".woff2": true, ".png": true,
	"three.module.min.js": true, "GLTFLoader.js": true, "BufferGeometryUtils.js": true,
	"htmx.min.js": true, "htmx-ext-ws.min.js": true, "htmx-ext-preload.min.js": true,
}

// AssetHandler serves Assets() with a validator (the embedded files have no date, so the
// browser would otherwise download them again each time) and a cache delay.
func AssetHandler() http.Handler {
	files := Assets()
	var etags sync.Map // path -> etag
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		body, err := fs.ReadFile(files, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		tag, ok := etags.Load(name)
		if !ok {
			sum := sha256.Sum256(body)
			tag, _ = etags.LoadOrStore(name, `"`+hex.EncodeToString(sum[:12])+`"`)
		}
		w.Header().Set("ETag", tag.(string))
		if heavy[path.Ext(name)] || heavy[path.Base(name)] {
			w.Header().Set("Cache-Control", "public, max-age=31536000")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		if t := mime.TypeByExtension(path.Ext(name)); t != "" {
			w.Header().Set("Content-Type", t)
		}
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
}

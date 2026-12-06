// Command digital-aristotle serves the web interface of the private tutor.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/a-h/templ"

	"digital-aristotle/web"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /{$}", templ.Handler(web.Home()))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServerFS(web.Assets())))
	return mux
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	server := &http.Server{Addr: *addr, Handler: routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("listening on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}

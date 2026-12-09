// Command serve runs the exported site together with its htmx search endpoint.
//
// The deployable site is static (GitHub Pages serves it for free), but the search
// box talks to /api/search with hx-get. That endpoint is the only thing a static
// host cannot provide, so this binary is what turns "static site plus an API" into
// one process: no Node, no build step at runtime, a single executable.
//
//	go run ./cmd/serve                       # http://127.0.0.1:8080
//	go run ./cmd/serve -addr :0 -dist dist   # any free port; the real one is logged
package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	handler "github.com/Shaiinarab/zand-ce-association/api"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address; :0 picks a free port")
	dist := flag.String("dist", "dist", "directory holding the exported static site")
	flag.Parse()

	if info, err := os.Stat(*dist); err != nil || !info.IsDir() {
		log.Fatalf("%s is not a directory — build the site first: npm run build", *dist)
	}

	mux := http.NewServeMux()
	// Registered before "/" so the API wins over the file server.
	mux.HandleFunc("/api/search", handler.Handler)
	mux.Handle("/", static(*dist))

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen on %s: %v", *addr, err)
	}
	log.Printf("serving %s on http://%s", *dist, listener.Addr())

	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// static serves files from root and falls back to the site's own 404.html, so a
// wrong URL still shows the Persian page instead of the stdlib's plain-text 404.
func static(root string) http.Handler {
	files := http.FileServer(http.Dir(root))
	notFound := filepath.Join(root, "404.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := filepath.Join(root, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		info, err := os.Stat(target)
		if err != nil || (info.IsDir() && !hasIndex(target)) {
			if page, readErr := os.ReadFile(notFound); readErr == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(page)
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func hasIndex(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "index.html"))
	return err == nil && !info.IsDir()
}

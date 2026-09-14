package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

// webFiles holds the embedded static landing page and its assets so the
// frontend ships inside the single Go binary (no external files at runtime).
//
//go:embed web/index.html web/analysis-preview.webp
var webFiles embed.FS

// serveHTTP exposes the landing page on PORT (default 8080 for Fly). It is
// started as a goroutine alongside the analysis daemon. If PORT is unset and
// the environment looks local, it still listens so `go run .` shows the page.
func serveHTTP() {
	mux := http.NewServeMux()

	index, err := webFiles.ReadFile("web/index.html")
	if err != nil {
		log.Printf("http: cannot read embedded index: %v", err)
		return
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(index)
	})

	if assetFS, err := fs.Sub(webFiles, "web"); err == nil {
		assets := http.FileServer(http.FS(assetFS))
		mux.Handle("/analysis-preview.webp", assets)
		mux.Handle("/favicon.ico", http.NotFoundHandler())
	}

	addr := ":" + port()
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("http: landing page on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("http: server stopped: %v", err)
	}
}

// port returns PORT from the environment, defaulting to 8080.
func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

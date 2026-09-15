package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web/index.html web/analysis-preview.webp
var webFiles embed.FS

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

func port() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

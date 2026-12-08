package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web/*
var frontend embed.FS

func registerFrontend(mux *http.ServeMux) {
	assets, err := fs.Sub(frontend, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(assets))))
	for _, path := range []string{"/{$}", "/login", "/experiment", "/dashboard", "/history", "/account", "/admin", "/admin/users", "/admin/experiments"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			http.ServeFileFS(w, r, assets, "index.html")
		})
	}
}

// Package web serves Caseflow's single-page dashboard.
package web

import (
	_ "embed"
	"net/http"

	"caseflow/internal/kit"
)

//go:embed index.html
var page []byte

// Routes registers the dashboard at "/".
func Routes(rt *kit.Router) {
	rt.Page("GET /{$}", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	}))
}

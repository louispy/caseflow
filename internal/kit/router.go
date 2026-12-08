// Package kit is Caseflow's small in-house web framework: a router,
// typed handlers, API errors and a clock.
package kit

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
)

// In is what a handler receives about the incoming request.
type In struct {
	r *http.Request
}

// Path returns a path parameter, e.g. Path("id") for "/tickets/{id}".
func (in *In) Path(name string) string { return in.r.PathValue(name) }

// Query returns a query-string value.
func (in *In) Query(name string) string { return in.r.URL.Query().Get(name) }

// Decode reads the JSON body into v.
func (in *In) Decode(v any) error {
	if err := json.NewDecoder(in.r.Body).Decode(v); err != nil {
		return Invalid("body", "not valid JSON")
	}
	return nil
}

// HandlerFunc is the shape of every Caseflow handler: take the request,
// return a value to send as JSON, or an error.
type HandlerFunc func(ctx context.Context, in *In) (any, error)

// Router registers routes and turns HandlerFuncs into HTTP handlers.
type Router struct {
	mux *http.ServeMux
	log *slog.Logger
}

// NewRouter returns an empty router.
func NewRouter(log *slog.Logger) *Router {
	return &Router{mux: http.NewServeMux(), log: log}
}

// Get registers a GET route.
func (rt *Router) Get(pattern string, h HandlerFunc) { rt.handle("GET "+pattern, http.StatusOK, h) }

// Post registers a POST route. A successful POST answers 201 Created.
func (rt *Router) Post(pattern string, h HandlerFunc) {
	rt.handle("POST "+pattern, http.StatusCreated, h)
}

// Action registers a POST route that changes an existing resource,
// e.g. "/tickets/{id}/resolve". A successful action answers 200 OK.
func (rt *Router) Action(pattern string, h HandlerFunc) {
	rt.handle("POST "+pattern, http.StatusOK, h)
}

// Page registers a plain http.Handler, for things that are not JSON,
// such as the web page.
func (rt *Router) Page(pattern string, h http.Handler) { rt.mux.Handle(pattern, h) }

// ServeHTTP makes Router an http.Handler.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) { rt.mux.ServeHTTP(w, r) }

func (rt *Router) handle(pattern string, okStatus int, h HandlerFunc) {
	rt.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		out, err := h(r.Context(), &In{r: r})
		if err != nil {
			apiErr := asAPIError(err)
			if apiErr.Status >= 500 {
				rt.log.Error("request failed", "route", pattern, "err", err)
			}
			writeJSON(w, apiErr.Status, apiErr)
			return
		}
		writeJSON(w, okStatus, out)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

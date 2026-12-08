package kit

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouterMapsErrorsToStatus(t *testing.T) {
	rt := NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)))
	rt.Get("/ok", func(context.Context, *In) (any, error) { return map[string]string{"hello": "world"}, nil })
	rt.Get("/missing", func(context.Context, *In) (any, error) { return nil, NotFound("thing") })
	rt.Get("/bad", func(context.Context, *In) (any, error) { return nil, Invalid("x", "required") })
	rt.Get("/boom", func(context.Context, *In) (any, error) { return nil, errors.New("db exploded") })
	rt.Post("/create", func(context.Context, *In) (any, error) { return map[string]int{"id": 1}, nil })

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "success on GET answers 200", method: http.MethodGet, path: "/ok", want: http.StatusOK},
		{name: "success on POST answers 201", method: http.MethodPost, path: "/create", want: http.StatusCreated},
		{name: "NotFound answers 404", method: http.MethodGet, path: "/missing", want: http.StatusNotFound},
		{name: "Invalid answers 400", method: http.MethodGet, path: "/bad", want: http.StatusBadRequest},
		{name: "unknown error answers 500", method: http.MethodGet, path: "/boom", want: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			rt.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}

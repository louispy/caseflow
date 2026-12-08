package ticket

import (
	"context"

	"caseflow/internal/kit"
)

// Routes registers the ticket API.
func Routes(rt *kit.Router, svc *Service) {
	rt.Post("/tickets", func(_ context.Context, in *kit.In) (any, error) {
		var d Draft
		if err := in.Decode(&d); err != nil {
			return nil, err
		}
		d.Source = SourceCustomer
		return svc.Open(d)
	})
	rt.Get("/tickets", func(_ context.Context, in *kit.In) (any, error) {
		return svc.List(Filter{
			Status:   Status(in.Query("status")),
			Resi:     in.Query("resi"),
			Category: in.Query("category"),
		}), nil
	})
	rt.Get("/tickets/{id}", func(_ context.Context, in *kit.In) (any, error) {
		return svc.Get(in.Path("id"))
	})
	rt.Action("/tickets/{id}/resolve", func(_ context.Context, in *kit.In) (any, error) {
		return svc.Resolve(in.Path("id"))
	})
}

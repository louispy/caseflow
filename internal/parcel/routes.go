package parcel

import (
	"context"

	"caseflow/internal/kit"
)

// Routes registers the parcel API.
func Routes(rt *kit.Router, store *Store) {
	rt.Get("/parcels", func(context.Context, *kit.In) (any, error) {
		return store.All(), nil
	})
	rt.Get("/parcels/{resi}", func(_ context.Context, in *kit.In) (any, error) {
		return store.Get(in.Path("resi"))
	})
}

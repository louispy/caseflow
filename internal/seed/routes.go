package seed

import (
	"context"

	"caseflow/internal/kit"
)

// Routes registers the reset endpoint.
func Routes(rt *kit.Router, s *Seed) {
	rt.Action("/reset", func(context.Context, *kit.In) (any, error) {
		if err := s.Load(); err != nil {
			return nil, err
		}
		return map[string]string{"status": "reset"}, nil
	})
}

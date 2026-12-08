package alerts

import (
	"context"

	"caseflow/internal/kit"
)

// Routes registers the alerts API.
func Routes(rt *kit.Router, runner *Runner) {
	rt.Get("/alerts", func(context.Context, *kit.In) (any, error) {
		return runner.Names(), nil
	})
	rt.Action("/alerts/run", func(context.Context, *kit.In) (any, error) {
		return runner.Run()
	})
}

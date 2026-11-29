// Package floor carries a job's rate floor from the sync engine to the transports that spend a credential's rate limit: the share
// of the limit a running job leaves untouched. A transport refuses a request below it with Reached, before anything is sent, and
// the engine runs the job again when the limit resets.
package floor

import (
	"context"
	"fmt"
	"time"
)

type key struct{}

// With returns ctx carrying the floor f, a share of the rate limit between 0 and 1.
func With(ctx context.Context, f float64) context.Context { return context.WithValue(ctx, key{}, f) }

// Of returns the floor ctx carries; 0 (none) when it carries none.
func Of(ctx context.Context) float64 {
	f, _ := ctx.Value(key{}).(float64)
	return f
}

// Reached is the refusal of a request below the floor: nothing was sent, and the limit resets at Until.
type Reached struct {
	Left, Floor float64
	Until       time.Time
}

func (r Reached) Error() string {
	return fmt.Sprintf("rate floor reached: %.0f%% of the limit left, floor %.0f%%, resets at %s", r.Left*100, r.Floor*100,
		r.Until.UTC().Format(time.RFC3339))
}

// FloorReached lets callers classify without importing this package.
func (r Reached) FloorReached() (time.Time, bool) { return r.Until, true }

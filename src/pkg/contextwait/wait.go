// SPDX-License-Identifier: MIT
package contextwait

import (
	"context"
	"time"
)

// Wait waits for a delay or returns the caller's cancellation error.
func Wait(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}

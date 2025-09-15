package pkg

import (
	"context"
	"time"
)

func Retry(ctx context.Context, fn func() error, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		err := fn()
		if err == nil {
			return nil
		}

		select {
		case <-ctx.Done():
			return err
		default:
			time.Sleep(3 * time.Second)
			// continue
		}
	}
}

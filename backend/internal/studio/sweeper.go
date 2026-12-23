package studio

import (
	"context"
	"log/slog"
	"time"
)

// SweepExpired finds published studio creations and clashes whose closes_at has elapsed
// and closes/settles each one atomically and idempotently (safe across restarts and multiple instances).
func (s *Service) SweepExpired(ctx context.Context) (int, error) {
	now := s.clock.Now().UTC()
	rows, err := s.pool.Query(ctx, `
		SELECT id::text
		FROM studio_creations
		WHERE status = 'published'
		  AND closes_at IS NOT NULL
		  AND closes_at <= $1
		ORDER BY closes_at ASC
		LIMIT 200
	`, now)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if scanErr := rows.Scan(&id); scanErr == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	settled := 0
	for _, id := range ids {
		if ctx.Err() != nil {
			return settled, ctx.Err()
		}
		if err := s.settleIfExpired(ctx, id); err != nil {
			return settled, err
		}
		settled++
	}
	return settled, nil
}

// StartSweeper runs SweepExpired immediately on startup and on interval until ctx is cancelled.
func (s *Service) StartSweeper(ctx context.Context, interval time.Duration, logger *slog.Logger, onError func(error), onRun func(int)) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}
	runOnce := func() {
		n, err := s.SweepExpired(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("studio sweeper failed", "error", err.Error())
			if onError != nil {
				onError(err)
			}
			return
		}
		if onRun != nil {
			onRun(n)
		}
		if n > 0 {
			logger.Info("studio sweeper closed expired items", "count", n)
		}
	}
	go func() {
		runOnce()
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				runOnce()
			}
		}
	}()
}
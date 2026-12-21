package metrics

import (
	"context"
	"log/slog"
	"time"
)

// Cleaner removes devices that sent nothing for removeWhenInactiveMinutes.
type Cleaner struct {
	pm                        *PlainMetrics
	removeWhenInactiveMinutes int
}

func NewCleaner(pm *PlainMetrics, removeWhenInactiveMinutes int) *Cleaner {
	return &Cleaner{pm, removeWhenInactiveMinutes}
}

// Start removes inactive devices periodically until ctx is cancelled.
func (c *Cleaner) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				c.removeInactive()
			}
		}
	}()
	slog.Debug("scheduled metrics cleanup")
}

func (c *Cleaner) removeInactive() {
	c.pm.lock.Lock()
	defer c.pm.lock.Unlock()
	for device, sm := range c.pm.metrics {
		if time.Since(sm.lastAccessed) > time.Duration(c.removeWhenInactiveMinutes)*time.Minute {
			delete(c.pm.metrics, device)
			slog.Info("removed inactive device", "device", device)
		}
	}
}

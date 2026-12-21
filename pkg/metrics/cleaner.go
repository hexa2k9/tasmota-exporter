package metrics

import (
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

func (c *Cleaner) Start() {
	ticker := time.NewTicker(5 * time.Second)
	go func() {
		for range ticker.C {
			c.removeInactive()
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

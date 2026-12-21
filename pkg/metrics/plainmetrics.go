package metrics

import (
	"log/slog"
	"strings"
	"sync"
	"time"
)

type SourceMetrics struct {
	Metrics      map[string]any
	lastAccessed time.Time
}

// PlainMetrics holds the latest values per device. Messages from all prefixes
// (tele/<device>/..., stat/<device>/...) are merged into one entry per device.
type PlainMetrics struct {
	metrics map[string]*SourceMetrics
	lock    *sync.Mutex
}

func NewPlainMetrics() *PlainMetrics {
	return &PlainMetrics{map[string]*SourceMetrics{}, &sync.Mutex{}}
}

// Device returns the device part of a Tasmota topic "<prefix>/<device>/<command>".
// The device part may contain slashes when deeper topics are used.
func Device(topic string) string {
	segments := strings.Split(topic, "/")
	if len(segments) < 3 {
		return strings.Join(segments[:len(segments)-1], "/")
	}
	return strings.Join(segments[1:len(segments)-1], "/")
}

func (m *PlainMetrics) Update(topic string, data map[string]any) {
	if len(data) == 0 {
		return
	}
	device := Device(topic)
	slog.Debug("received update", "topic", topic, "device", device)
	m.lock.Lock()
	defer m.lock.Unlock()

	if _, ok := m.metrics[device]; !ok {
		m.metrics[device] = &SourceMetrics{map[string]any{}, time.Now()}
	}

	deviceMetrics := m.metrics[device]
	deviceMetrics.lastAccessed = time.Now()
	for k, v := range data {
		deviceMetrics.Metrics[k] = v
	}
}

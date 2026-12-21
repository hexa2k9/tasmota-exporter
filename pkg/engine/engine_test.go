package engine

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/dyrkin/tasmota-exporter/pkg/metrics"
)

type fakeBroker struct {
	mu            sync.Mutex
	subscriptions []string
	commands      chan string
	err           error
}

func newFakeBroker() *fakeBroker { return &fakeBroker{commands: make(chan string, 16)} }

func (f *fakeBroker) AddSubscription(topic string, _ mqtt.MessageHandler) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.subscriptions = append(f.subscriptions, topic)
}

func (f *fakeBroker) SendCommand(topic, _ string) error {
	f.commands <- topic
	return f.err
}

type fakeMessage struct {
	mqtt.Message
	topic    string
	payload  string
	retained bool
}

func (m fakeMessage) Topic() string   { return m.topic }
func (m fakeMessage) Payload() []byte { return []byte(m.payload) }
func (m fakeMessage) Retained() bool  { return m.retained }

func nextCommand(t *testing.T, b *fakeBroker) string {
	t.Helper()
	select {
	case c := <-b.commands:
		return c
	case <-time.After(2 * time.Second):
		t.Fatal("no command sent")
		return ""
	}
}

func TestSubscribe(t *testing.T) {
	b := newFakeBroker()
	NewEngine(b, metrics.NewPlainMetrics(), 5).Subscribe([]string{"tele/+/+", "stat/+/+"})
	if !slices.Equal(b.subscriptions, []string{"tele/+/+", "stat/+/+"}) {
		t.Fatalf("unexpected subscriptions: %v", b.subscriptions)
	}
}

func TestLWTTracksOnlineState(t *testing.T) {
	b := newFakeBroker()
	e := NewEngine(b, metrics.NewPlainMetrics(), 5)

	e.messageProcessor(nil, fakeMessage{topic: "tele/plug/LWT", payload: "Online", retained: true})
	if got := nextCommand(t, b); got != "cmnd/plug/Status0" {
		t.Fatalf("unexpected command %q", got)
	}
	if got := e.onlineDevices(); !slices.Equal(got, []string{"plug"}) {
		t.Fatalf("onlineDevices = %v", got)
	}

	e.messageProcessor(nil, fakeMessage{topic: "tele/plug/LWT", payload: "Offline"})
	if got := e.onlineDevices(); len(got) != 0 {
		t.Fatalf("expected no online devices, got %v", got)
	}
}

func TestTeleMarksDeviceOnlineExceptRetained(t *testing.T) {
	b := newFakeBroker()
	e := NewEngine(b, metrics.NewPlainMetrics(), 5)

	e.messageProcessor(nil, fakeMessage{topic: "tele/old/STATE", payload: `{"UptimeSec":1}`, retained: true})
	if got := e.onlineDevices(); len(got) != 0 {
		t.Fatalf("retained tele must not mark device online, got %v", got)
	}

	e.messageProcessor(nil, fakeMessage{topic: "tele/new/STATE", payload: `{"UptimeSec":1}`})
	if got := nextCommand(t, b); got != "cmnd/new/Status0" {
		t.Fatalf("unexpected command %q", got)
	}
}

func TestStartRequestsStatusPeriodically(t *testing.T) {
	b := newFakeBroker()
	b.err = errors.New("broker down") // errors are logged, not fatal
	e := NewEngine(b, metrics.NewPlainMetrics(), 1)
	e.devices["b"] = true
	e.devices["a"] = true
	e.devices["off"] = false

	e.Start(t.Context())
	for _, want := range []string{"cmnd/a/Status0", "cmnd/b/Status0"} {
		if got := nextCommand(t, b); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
}

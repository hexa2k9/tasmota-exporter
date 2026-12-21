package engine

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/dyrkin/tasmota-exporter/pkg/metrics"
)

// broker is the part of the MQTT client the engine depends on.
type broker interface {
	AddSubscription(topic string, callback mqtt.MessageHandler)
	SendCommand(topic, payload string) error
}

type Engine struct {
	devices             map[string]bool // device -> online
	lock                sync.Mutex
	mqttClient          broker
	plainMetrics        *metrics.PlainMetrics
	statusUpdateSeconds int
}

func NewEngine(mqttClient broker, pm *metrics.PlainMetrics, statusUpdateSeconds int) *Engine {
	return &Engine{devices: map[string]bool{}, mqttClient: mqttClient, plainMetrics: pm, statusUpdateSeconds: statusUpdateSeconds}
}

// Subscribe registers the topics with the MQTT client. They are (re)subscribed
// on every connect, so a broker restart does not lose the subscriptions.
func (e *Engine) Subscribe(mqttListenTopics []string) {
	for _, topic := range mqttListenTopics {
		e.mqttClient.AddSubscription(topic, e.messageProcessor)
	}
}

// Start requests a Status 0 from every known online device periodically
// until ctx is cancelled.
func (e *Engine) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(time.Duration(e.statusUpdateSeconds) * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for _, device := range e.onlineDevices() {
					e.requestStatus(device)
				}
			}
		}
	}()
}

func (e *Engine) messageProcessor(_ mqtt.Client, m mqtt.Message) {
	topic := m.Topic()
	if strings.HasPrefix(topic, "tele/") && strings.HasSuffix(topic, "/LWT") {
		online := strings.EqualFold(strings.TrimSpace(string(m.Payload())), "Online")
		e.setDevice(metrics.Device(topic), online)
		value := 0.
		if online {
			value = 1
		}
		e.plainMetrics.Update(topic, map[string]any{"online": value})
		return
	}
	if strings.HasPrefix(topic, "tele/") && !m.Retained() {
		e.setDevice(metrics.Device(topic), true)
	}
	e.plainMetrics.Update(topic, metrics.Extract(m.Payload()))
}

// setDevice records the device state and requests a Status 0 right away when
// a device is seen for the first time or comes back online.
func (e *Engine) setDevice(device string, online bool) {
	e.lock.Lock()
	wasOnline, known := e.devices[device]
	e.devices[device] = online
	e.lock.Unlock()
	if online && (!known || !wasOnline) {
		slog.Info("device online", "device", device)
		go e.requestStatus(device)
	} else if !online && wasOnline {
		slog.Info("device offline", "device", device)
	}
}

func (e *Engine) onlineDevices() []string {
	e.lock.Lock()
	defer e.lock.Unlock()
	var devices []string
	for device, online := range e.devices {
		if online {
			devices = append(devices, device)
		}
	}
	slices.Sort(devices)
	return devices
}

func (e *Engine) requestStatus(device string) {
	target := fmt.Sprintf("cmnd/%s/Status0", device)
	slog.Debug("sending status update request", "command", target)
	if err := e.mqttClient.SendCommand(target, ""); err != nil {
		slog.Error("can't send status command", "command", target, "error", err)
	}
}

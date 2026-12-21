package metrics

import (
	"log/slog"
	"sort"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

const namespace = "tasmota"

var labelNames = []string{"source", "status_topic", "status_net_hostname", "status_net_ip_address", "status_device_name"}

// infoFields are string values exported as labels of tasmota_info.
var infoFields = []struct{ key, label string }{
	{"status_fwr_version", "version"},
	{"status_fwr_hardware", "hardware"},
	{"status_prm_restart_reason", "restart_reason"},
}

// Metrics is a prometheus.Collector that exports the latest values of all
// devices on every scrape. Devices are only exported once their Status 0
// response (topic, hostname, IP address and device name) has been received.
type Metrics struct {
	pm *PlainMetrics
}

func NewMetrics(pm *PlainMetrics) *Metrics {
	return &Metrics{pm}
}

// Describe sends nothing: metric names depend on what the devices report,
// which makes this an unchecked collector.
func (m *Metrics) Describe(chan<- *prometheus.Desc) {}

func (m *Metrics) Collect(ch chan<- prometheus.Metric) {
	m.pm.lock.Lock()
	defer m.pm.lock.Unlock()

	// A metric family must have the same labels for every device. If any device
	// reports a key as array (one value per channel), single values of the same
	// key on other devices are exported as channel "1".
	channelled := map[string]bool{}
	for _, sm := range m.pm.metrics {
		for k, v := range sm.Metrics {
			if _, ok := v.([]float64); ok {
				channelled[k] = true
			}
		}
	}

	devices := make([]string, 0, len(m.pm.metrics))
	for device := range m.pm.metrics {
		devices = append(devices, device)
	}
	sort.Strings(devices)

	for _, device := range devices {
		sm := m.pm.metrics[device]
		labels, ok := baseLabels(device, sm.Metrics)
		if !ok {
			continue
		}
		for k, v := range sm.Metrics {
			switch x := v.(type) {
			case float64:
				if channelled[k] {
					send(ch, k, x, labels, "1")
				} else {
					send(ch, k, x, labels, "")
				}
			case []float64:
				for i, f := range x {
					send(ch, k, f, labels, strconv.Itoa(i+1))
				}
			}
		}
		sendInfo(ch, sm.Metrics, labels)
	}
}

func baseLabels(device string, values map[string]any) ([]string, bool) {
	labels := []string{device}
	for _, key := range labelNames[1:] {
		s, ok := values[key].(string)
		if !ok {
			return nil, false
		}
		labels = append(labels, s)
	}
	return labels, true
}

func send(ch chan<- prometheus.Metric, key string, value float64, labels []string, channel string) {
	names, values := labelNames, labels
	if channel != "" {
		names = append(append([]string{}, labelNames...), "channel")
		values = append(append([]string{}, labels...), channel)
	}
	desc := prometheus.NewDesc(prometheus.BuildFQName(namespace, "", key), "Tasmota value "+key, names, nil)
	metric, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, value, values...)
	if err != nil {
		slog.Debug("skipping metric", "metric", key, "error", err)
		return
	}
	ch <- metric
}

func sendInfo(ch chan<- prometheus.Metric, values map[string]any, labels []string) {
	if _, ok := values["status_fwr_version"].(string); !ok {
		return
	}
	names := append([]string{}, labelNames...)
	infoValues := append([]string{}, labels...)
	for _, f := range infoFields {
		s, _ := values[f.key].(string)
		names = append(names, f.label)
		infoValues = append(infoValues, s)
	}
	desc := prometheus.NewDesc(prometheus.BuildFQName(namespace, "", "info"), "Tasmota firmware and last restart reason", names, nil)
	metric, err := prometheus.NewConstMetric(desc, prometheus.GaugeValue, 1, infoValues...)
	if err != nil {
		slog.Debug("skipping info metric", "error", err)
		return
	}
	ch <- metric
}

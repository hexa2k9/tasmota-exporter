package metrics

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func status0(topic, ip string, power string) []byte {
	return []byte(`{
  "Status": {"DeviceName": "Dev ` + topic + `", "Topic": "` + topic + `", "Power": "` + power + `"},
  "StatusPRM": {"RestartReason": "Software/System restart", "BootCount": 31},
  "StatusFWR": {"Version": "15.1.0(release-tasmota)", "Hardware": "ESP8266EX"},
  "StatusNET": {"Hostname": "` + topic + `-1", "IPAddress": "` + ip + `"},
  "StatusSTS": {"UptimeSec": 100, "Heap": 25}
}`)
}

func TestCollect(t *testing.T) {
	pm := NewPlainMetrics()
	// Single relay plug, data from stat (Status 0) and tele (STATE, SENSOR) merged
	pm.Update("stat/plug/STATUS0", Extract(status0("plug", "10.0.0.1", "1")))
	pm.Update("tele/plug/STATE", Extract([]byte(`{"UptimeSec": 101, "POWER": "ON", "Wifi": {"Signal": -60}}`)))
	pm.Update("tele/plug/SENSOR", Extract([]byte(`{"ENERGY": {"Power": 12.5}}`)))
	// Shelly 2.5 style device with two channels
	pm.Update("stat/shelly25/STATUS0", Extract(status0("shelly25", "10.0.0.2", "10")))
	pm.Update("tele/shelly25/SENSOR", Extract([]byte(`{"ENERGY": {"Power": [6, 0]}}`)))
	// Device without Status 0 yet: not exported
	pm.Update("tele/unknown/STATE", Extract([]byte(`{"UptimeSec": 5}`)))

	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(NewMetrics(pm))

	expected := `
# HELP tasmota_energy_power Tasmota value energy_power
# TYPE tasmota_energy_power gauge
tasmota_energy_power{channel="1",source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug"} 12.5
tasmota_energy_power{channel="1",source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25"} 6
tasmota_energy_power{channel="2",source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25"} 0
# HELP tasmota_info Tasmota firmware and last restart reason
# TYPE tasmota_info gauge
tasmota_info{hardware="ESP8266EX",restart_reason="Software/System restart",source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug",version="15.1.0(release-tasmota)"} 1
tasmota_info{hardware="ESP8266EX",restart_reason="Software/System restart",source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25",version="15.1.0(release-tasmota)"} 1
# HELP tasmota_power Tasmota value power
# TYPE tasmota_power gauge
tasmota_power{source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug"} 1
# HELP tasmota_status_power Tasmota value status_power
# TYPE tasmota_status_power gauge
tasmota_status_power{channel="1",source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug"} 1
tasmota_status_power{channel="1",source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25"} 0
tasmota_status_power{channel="2",source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25"} 1
# HELP tasmota_status_prm_boot_count Tasmota value status_prm_boot_count
# TYPE tasmota_status_prm_boot_count gauge
tasmota_status_prm_boot_count{source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug"} 31
tasmota_status_prm_boot_count{source="shelly25",status_device_name="Dev shelly25",status_net_hostname="shelly25-1",status_net_ip_address="10.0.0.2",status_topic="shelly25"} 31
# HELP tasmota_uptime_sec Tasmota value uptime_sec
# TYPE tasmota_uptime_sec gauge
tasmota_uptime_sec{source="plug",status_device_name="Dev plug",status_net_hostname="plug-1",status_net_ip_address="10.0.0.1",status_topic="plug"} 101
`
	if err := testutil.GatherAndCompare(reg, strings.NewReader(expected),
		"tasmota_energy_power", "tasmota_info", "tasmota_power", "tasmota_status_power",
		"tasmota_status_prm_boot_count", "tasmota_uptime_sec"); err != nil {
		t.Fatal(err)
	}
}

func TestDevice(t *testing.T) {
	for in, want := range map[string]string{
		"tele/plug/STATE":         "plug",
		"stat/plug/STATUS0":       "plug",
		"tele/home/kitchen/STATE": "home/kitchen",
		"plug/STATE":              "plug",
		"STATE":                   "",
	} {
		if got := Device(in); got != want {
			t.Errorf("Device(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCleaner(t *testing.T) {
	pm := NewPlainMetrics()
	pm.Update("stat/plug/STATUS0", Extract(status0("plug", "10.0.0.1", "1")))
	pm.metrics["plug"].lastAccessed = pm.metrics["plug"].lastAccessed.Add(-2 * time.Minute)
	NewCleaner(pm, 1).removeInactive()
	if len(pm.metrics) != 0 {
		t.Fatalf("expected inactive device to be removed")
	}
}

func TestCollectMixedChannelledAndPlainValues(t *testing.T) {
	// A key reported as array by one device and as single value by another
	// must carry the channel label on both, or the family would be inconsistent.
	pm := NewPlainMetrics()
	pm.Update("stat/a/STATUS0", Extract(status0("a", "10.0.0.1", "1")))
	pm.Update("tele/a/SENSOR", Extract([]byte(`{"ENERGY": {"Power": 3}}`)))
	pm.Update("stat/b/STATUS0", Extract(status0("b", "10.0.0.2", "1")))
	pm.Update("tele/b/SENSOR", Extract([]byte(`{"ENERGY": {"Power": [1, 2]}}`)))

	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(NewMetrics(pm))
	n, err := testutil.GatherAndCount(reg, "tasmota_energy_power")
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("expected 3 samples, got %d", n)
	}
}

func TestUpdateIgnoresEmptyData(t *testing.T) {
	pm := NewPlainMetrics()
	pm.Update("tele/plug/LWT", map[string]any{})
	if len(pm.metrics) != 0 {
		t.Fatal("empty update must not create a device")
	}
}

func TestCleanerStartStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	NewCleaner(NewPlainMetrics(), 1).Start(ctx)
	cancel()
}

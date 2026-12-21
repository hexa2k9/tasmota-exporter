package metrics

import (
	"reflect"
	"testing"
)

func TestToSnakeCase(t *testing.T) {
	for in, want := range map[string]string{
		"StatusSNS":        "status_sns",
		"DeviceName-alias": "device_name_alias",
		"Temperature °C":   "temperature_c",
		"DS18B20-1":        "ds18_b20_1",
		"key.with.dots":    "key_with_dots",
	} {
		if got := toSnakeCase(in); got != want {
			t.Errorf("toSnakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExtract(t *testing.T) {
	json := `
{
  "Status": {
    "DeviceName": "nas_outlet",
    "DeviceName-alias": "outlet",
    "Topic": "nas-outlet",
    "Power": "01",
    "SaveData": 1
  },
  "StatusSTS": {
    "UptimeSec": 1923,
    "POWER1": "ON",
    "POWER2": "OFF",
    "Wifi": {"AP": 1, "SSId": "homenet_2G", "Channel": 8}
  },
  "StatusSNS": {
    "ENERGY": {"Power": [6, 0], "Voltage": 226.3, "TotalStartTime": "2022-05-12T09:30:00"}
  },
  "Flag": true,
  "FriendlyName": ["a", "b"]
}
`
	got := Extract([]byte(json))
	want := map[string]any{
		"status_device_name":                 "nas_outlet",
		"status_device_name_alias":           "outlet",
		"status_topic":                       "nas-outlet",
		"status_power":                       []float64{1, 0}, // rightmost digit is relay 1
		"status_save_data":                   1.,
		"status_sts_uptime_sec":              1923.,
		"status_sts_power1":                  1.,
		"status_sts_power2":                  0.,
		"status_sts_wifi_ap":                 1.,
		"status_sts_wifi_ss_id":              "homenet_2G",
		"status_sts_wifi_channel":            8.,
		"status_sns_energy_power":            []float64{6, 0},
		"status_sns_energy_voltage":          226.3,
		"status_sns_energy_total_start_time": "2022-05-12T09:30:00",
		"flag":                               1.,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Extract mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestExtractInvalid(t *testing.T) {
	if got := Extract([]byte("Online")); len(got) != 0 {
		t.Fatalf("expected empty map, got %v", got)
	}
}

func TestExtractSkipsUnsupportedValues(t *testing.T) {
	got := Extract([]byte(`{
  "Mixed": [1, "x"],
  "Empty": [],
  "Null": null,
  "---": 5,
  "Words": ["a", "b"],
  "Text": "hello",
  "Lower": "off",
  "Nested": {"Deep": {"Flag": false}}
}`))
	want := map[string]any{
		"text":             "hello",
		"lower":            0.,
		"nested_deep_flag": 0.,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestExtractBinaryPowerLock(t *testing.T) {
	got := Extract([]byte(`{"Status": {"PowerLock": "100"}}`))
	if want := []float64{0, 0, 1}; !reflect.DeepEqual(got["status_power_lock"], want) {
		t.Fatalf("got %#v, want %#v", got["status_power_lock"], want)
	}
}

package main

import "testing"

func TestReadEnvDefaults(t *testing.T) {
	for _, name := range []string{"MQTT_PORT", "PROMETHEUS_EXPORTER_PORT", "REMOVE_WHEN_INACTIVE_MINUTES", "STATUS_UPDATE_SECONDS", "MQTT_TLS", "MQTT_TOPICS", "LOG_LEVEL"} {
		t.Setenv(name, "")
	}
	v, err := ReadEnv()
	if err != nil {
		t.Fatal(err)
	}
	if v.mqttPort != 1883 || v.serverPort != 9092 || v.removeWhenInactiveMinutes != 1 || v.statusUpdateSeconds != 5 {
		t.Fatalf("unexpected defaults: %+v", v)
	}
	if len(v.mqttTopics) != 2 || v.mqttTopics[1] != "stat/+/+" {
		t.Fatalf("unexpected topics: %v", v.mqttTopics)
	}
}

func TestReadEnvInvalid(t *testing.T) {
	for name, value := range map[string]string{
		"MQTT_PORT":                    "70000",
		"PROMETHEUS_EXPORTER_PORT":     "abc",
		"REMOVE_WHEN_INACTIVE_MINUTES": "0",
		"STATUS_UPDATE_SECONDS":        "-1",
		"MQTT_TLS":                     "maybe",
		"LOG_LEVEL":                    "loud",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, value)
			if _, err := ReadEnv(); err == nil {
				t.Fatalf("expected error for %s=%s", name, value)
			}
		})
	}
}

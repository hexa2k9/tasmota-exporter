package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type vars struct {
	mqttHost, mqttUsername, mqttPassword, mqttClientId                   string
	mqttPort, serverPort, removeWhenInactiveMinutes, statusUpdateSeconds int
	mqttTopics                                                           []string
	mqttTLS                                                              bool
}

func ReadEnv() (*vars, error) {
	v := &vars{}
	var err error
	v.mqttHost = orDefault(os.Getenv("MQTT_HOSTNAME"), "localhost")
	if v.mqttPort, err = intEnv("MQTT_PORT", "1883", 1, 65535); err != nil {
		return nil, err
	}
	mqttTLS, err := strconv.ParseBool(orDefault(os.Getenv("MQTT_TLS"), "false"))
	if err != nil {
		return nil, fmt.Errorf("can't parse MQTT_TLS: %w", err)
	}
	v.mqttTLS = mqttTLS
	v.mqttUsername = os.Getenv("MQTT_USERNAME")
	v.mqttPassword = os.Getenv("MQTT_PASSWORD")
	v.mqttClientId = orDefault(os.Getenv("MQTT_CLIENT_ID"), "prometheus_tasmota_exporter")
	if v.serverPort, err = intEnv("PROMETHEUS_EXPORTER_PORT", "9092", 1, 65535); err != nil {
		return nil, err
	}
	if v.removeWhenInactiveMinutes, err = intEnv("REMOVE_WHEN_INACTIVE_MINUTES", "1", 1, 1<<20); err != nil {
		return nil, err
	}
	v.mqttTopics = orDefaultList(os.Getenv("MQTT_TOPICS"), "tele/+/+, stat/+/+")
	if v.statusUpdateSeconds, err = intEnv("STATUS_UPDATE_SECONDS", "5", 1, 1<<20); err != nil {
		return nil, err
	}

	logLevelStr := orDefault(os.Getenv("LOG_LEVEL"), "info")
	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(logLevelStr)); err != nil {
		return nil, fmt.Errorf("can't parse provided log level %q: %w", logLevelStr, err)
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: logLevel,
	})))
	return v, nil
}

// intEnv reads an integer env variable that must be within [minValue, maxValue].
func intEnv(name, def string, minValue, maxValue int) (int, error) {
	n, err := strconv.Atoi(orDefault(os.Getenv(name), def))
	if err != nil {
		return 0, fmt.Errorf("can't parse %s: %w", name, err)
	}
	if n < minValue || n > maxValue {
		return 0, fmt.Errorf("%s must be between %d and %d, got %d", name, minValue, maxValue, n)
	}
	return n, nil
}

func orDefault(value string, def string) string {
	if value == "" {
		return def
	}
	return value
}

// read env variable, split per comma, trim the values, and return them as a list of strings
func orDefaultList(value string, def string) []string {
	return splitAndTrim(orDefault(value, def))
}

func splitAndTrim(value string) []string {
	s := strings.Split(value, ",")
	for i, v := range s {
		s[i] = strings.TrimSpace(v)
	}
	return s
}

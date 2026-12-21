package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/dyrkin/tasmota-exporter/pkg/engine"
	"github.com/dyrkin/tasmota-exporter/pkg/metrics"
	"github.com/dyrkin/tasmota-exporter/pkg/mqttclient"
	"github.com/dyrkin/tasmota-exporter/pkg/server"
)

func abort(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}

func main() {
	v, err := ReadEnv()
	if err != nil {
		abort("Can't read env variables, exiting.", "error", err)
	}

	pm := metrics.NewPlainMetrics()
	prometheus.MustRegister(metrics.NewMetrics(pm))
	metrics.NewCleaner(pm, v.removeWhenInactiveMinutes).Start()

	mqttClient := mqttclient.NewMqttClient(v.mqttHost, v.mqttPort, v.mqttUsername, v.mqttPassword, v.mqttClientId, v.mqttTLS)
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Namespace: "tasmota_exporter",
		Name:      "mqtt_connected",
		Help:      "1 if the exporter is connected to the MQTT broker",
	}, func() float64 {
		if mqttClient.IsConnected() {
			return 1
		}
		return 0
	}))

	e := engine.NewEngine(mqttClient, pm, v.statusUpdateSeconds)
	e.Subscribe(v.mqttTopics)
	e.Start()
	mqttClient.Connect()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.NewServer(v.serverPort).Run(ctx); err != nil {
		abort("Failed to run server", "error", err)
	}
}

package main

import (
	"context"
	"fmt"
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

func main() {
	if err := run(); err != nil {
		slog.Error("exiting", "error", err)
		os.Exit(1)
	}
}

func run() error {
	v, err := ReadEnv()
	if err != nil {
		return fmt.Errorf("can't read env variables: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pm := metrics.NewPlainMetrics()
	prometheus.MustRegister(metrics.NewMetrics(pm))
	metrics.NewCleaner(pm, v.removeWhenInactiveMinutes).Start(ctx)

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
	e.Start(ctx)
	mqttClient.Connect()
	defer mqttClient.Disconnect()

	if err := server.NewServer(v.serverPort).Run(ctx); err != nil {
		return fmt.Errorf("failed to run server: %w", err)
	}
	return nil
}

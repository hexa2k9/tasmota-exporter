package mqttclient

import (
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type subscription struct {
	topic    string
	callback mqtt.MessageHandler
}

type MqttClient struct {
	c             mqtt.Client
	lock          sync.Mutex
	subscriptions []subscription
}

// NewMqttClient creates a client that reconnects on its own and subscribes
// again after every (re)connect. Set useTLS to connect via ssl:// using the
// system's root certificates.
func NewMqttClient(host string, port int, user, password, clientId string, useTLS bool) *MqttClient {
	mqttClient := &MqttClient{}
	scheme := "tcp"
	if useTLS {
		scheme = "ssl"
	}
	options := mqtt.NewClientOptions()
	options.AddBroker(fmt.Sprintf("%s://%s:%d", scheme, host, port))
	options.SetClientID(clientId)
	options.SetUsername(user)
	options.SetPassword(password)
	options.SetCleanSession(true)
	options.SetAutoReconnect(true)
	options.SetConnectRetry(true)
	options.SetConnectRetryInterval(10 * time.Second)
	options.SetMaxReconnectInterval(time.Minute)
	options.OnConnect = mqttClient.connectionHandler
	options.OnConnectionLost = mqttClient.connectionLostHandler

	mqttClient.c = mqtt.NewClient(options)

	return mqttClient
}

// Connect starts connecting in the background; it retries until the broker is reachable.
func (mc *MqttClient) Connect() {
	mc.c.Connect()
}

// Disconnect closes the connection, giving in-flight work 250ms to finish.
func (mc *MqttClient) Disconnect() {
	mc.c.Disconnect(250)
}

// IsConnected reports whether the connection to the broker is up.
func (mc *MqttClient) IsConnected() bool {
	return mc.c.IsConnectionOpen()
}

// AddSubscription registers a topic that is subscribed on every connect.
func (mc *MqttClient) AddSubscription(topic string, callback mqtt.MessageHandler) {
	mc.lock.Lock()
	mc.subscriptions = append(mc.subscriptions, subscription{topic, callback})
	mc.lock.Unlock()
	if mc.c.IsConnectionOpen() {
		mc.subscribe(topic, callback)
	}
}

func (mc *MqttClient) subscribe(topic string, callback mqtt.MessageHandler) {
	token := mc.c.Subscribe(topic, 1, callback)
	if !token.WaitTimeout(10 * time.Second) {
		slog.Error("timeout subscribing", "topic", topic)
		return
	}
	if token.Error() != nil {
		slog.Error("can't subscribe", "topic", topic, "error", token.Error())
		return
	}
	slog.Info("subscribed", "topic", topic)
}

func (mc *MqttClient) SendCommand(topic, payload string) error {
	token := mc.c.Publish(topic, 1, false, []byte(payload))
	if !token.WaitTimeout(10 * time.Second) {
		return fmt.Errorf("timeout publishing to %s", topic)
	}
	return token.Error()
}

func (mc *MqttClient) connectionHandler(_ mqtt.Client) {
	slog.Info("mqtt connected")
	mc.lock.Lock()
	subscriptions := slices.Clone(mc.subscriptions)
	mc.lock.Unlock()
	for _, s := range subscriptions {
		mc.subscribe(s.topic, s.callback)
	}
}

func (mc *MqttClient) connectionLostHandler(_ mqtt.Client, err error) {
	slog.Error("mqtt connection lost, reconnecting", "reason", err)
}

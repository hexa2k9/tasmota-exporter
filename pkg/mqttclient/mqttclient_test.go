package mqttclient

import (
	"testing"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func TestNewMqttClientNotConnected(t *testing.T) {
	for _, useTLS := range []bool{false, true} {
		c := NewMqttClient("localhost", 1883, "user", "pw", "id", useTLS)
		if c.IsConnected() {
			t.Fatal("client must not be connected before Connect")
		}
		if err := c.SendCommand("cmnd/x/Status0", ""); err == nil {
			t.Fatal("expected error publishing while disconnected")
		}
		c.Disconnect()
	}
}

func TestAddSubscriptionRemembersTopics(t *testing.T) {
	c := NewMqttClient("localhost", 1883, "", "", "id", false)
	c.AddSubscription("tele/+/+", func(mqtt.Client, mqtt.Message) {})
	c.AddSubscription("stat/+/+", func(mqtt.Client, mqtt.Message) {})
	if len(c.subscriptions) != 2 || c.subscriptions[1].topic != "stat/+/+" {
		t.Fatalf("unexpected subscriptions: %+v", c.subscriptions)
	}
	c.connectionLostHandler(nil, nil)
}

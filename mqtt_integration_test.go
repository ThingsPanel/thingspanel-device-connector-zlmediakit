package main

import (
	"context"
	"encoding/json"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"os"
	"testing"
	"time"
)

func TestMQTTLifecycle(t *testing.T) {
	broker := os.Getenv("ZLM_TEST_MQTT")
	if broker == "" {
		t.Skip("set ZLM_TEST_MQTT to isolated anonymous broker")
	}
	ch := make(chan mqtt.Message, 30)
	obs := mqtt.NewClient(mqtt.NewClientOptions().AddBroker(broker).SetClientID("zlm-test-observer").SetDefaultPublishHandler(func(_ mqtt.Client, m mqtt.Message) { ch <- m }))
	tok := obs.Connect()
	if !tok.WaitTimeout(4*time.Second) || tok.Error() != nil {
		t.Fatal("test broker unavailable")
	}
	defer obs.Disconnect(0)
	tok = obs.Subscribe("devices/#", 1, nil)
	if !tok.WaitTimeout(3*time.Second) || tok.Error() != nil {
		t.Fatal("subscribe failed")
	}
	body := mediaFixture
	_, cfg := fixture(t, &body)
	cfg["remote_id"] = streamID("a", "live", "test")
	h := newHandler(sdk.ConnectorInfo{MQTTBroker: broker})
	ctx := context.Background()
	if e := h.OnDeviceAdd(ctx, sdk.DeviceAddRequest{DeviceID: "zlm-isolated-test", DeviceConfig: cfg, AccessToken: "test-device"}); e != nil {
		t.Fatal(e)
	}
	check := func(online bool) {
		t.Helper()
		h.publishTelemetry(ctx)
		var gotTelemetry, gotStatus bool
		for i := 0; i < 2; i++ {
			select {
			case m := <-ch:
				if m.Topic() == "devices/telemetry" {
					var v map[string]any
					_ = json.Unmarshal(m.Payload(), &v)
					if v["stream_online"] != online || v["upstream_reachable"] != true {
						t.Fatalf("wrong telemetry %s", m.Payload())
					}
					gotTelemetry = true
				}
				if m.Topic() == "devices/status/zlm-isolated-test" {
					want := "0"
					if online {
						want = "1"
					}
					if string(m.Payload()) != want {
						t.Fatalf("wrong status %s", m.Payload())
					}
					gotStatus = true
				}
			case <-time.After(4 * time.Second):
				t.Fatal("missing MQTT message")
			}
		}
		if !gotStatus || !gotTelemetry {
			t.Fatal("missing lifecycle messages")
		}
	}
	check(true)
	body = `{"code":0,"data":[]}`
	check(false)
	body = mediaFixture
	check(true)
	body = `{"code":-100}`
	h.publishTelemetry(ctx)
	select {
	case m := <-ch:
		var v map[string]any
		_ = json.Unmarshal(m.Payload(), &v)
		if v["upstream_reachable"] != false || v["stream_online"] != nil {
			t.Fatal("unreachable confused with offline")
		}
	case <-time.After(4 * time.Second):
		t.Fatal("no reachability")
	}
	_ = h.OnDeviceDelete(ctx, sdk.DeviceDeleteRequest{DeviceID: "zlm-isolated-test"})
	h.publishTelemetry(ctx)
	select {
	case <-ch:
		t.Fatal("published after unbind")
	case <-time.After(150 * time.Millisecond):
	}
}

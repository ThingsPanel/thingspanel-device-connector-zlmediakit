package main

import (
	"context"
	"encoding/json"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"os"
	"os/exec"
	"testing"
	"time"
)

// This test publishes only a silent, synthetic 160x90 video into an isolated
// upstream owned by the test. Never point it at a production media server.
func TestRealZLMediaKit(t *testing.T) {
	base := os.Getenv("ZLM_REAL_HTTP")
	if base == "" {
		t.Skip("set isolated ZLM_REAL_HTTP/RTMP/RTSP and ZLM_REAL_SECRET_FILE")
	}
	secret, e := os.ReadFile(os.Getenv("ZLM_REAL_SECRET_FILE"))
	if e != nil {
		t.Fatal("test secret file unavailable")
	}
	cfg := map[string]any{"base_url": base, "secret": string(secret), "play_http_base": base, "play_rtsp_base": os.Getenv("ZLM_REAL_RTSP"), "play_rtmp_base": os.Getenv("ZLM_REAL_RTMP"), "remote_id": streamID("__defaultVhost__", "tp-zlm", "synthetic")}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	publisher := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-re", "-f", "lavfi", "-i", "testsrc2=size=160x90:rate=5", "-c:v", "libx264", "-threads", "1", "-preset", "ultrafast", "-tune", "zerolatency", "-g", "5", "-an", "-f", "flv", os.Getenv("ZLM_REAL_RTMP")+"/tp-zlm/synthetic")
	if e = publisher.Start(); e != nil {
		t.Fatal("synthetic publisher could not start")
	}
	stopped := false
	defer func() {
		if !stopped {
			_ = publisher.Process.Kill()
			_ = publisher.Wait()
		}
	}()
	c, e := newServiceClient(cfg)
	if e != nil {
		t.Fatal(e)
	}
	await := func(want bool) {
		t.Helper()
		deadline := time.Now().Add(25 * time.Second)
		for time.Now().Before(deadline) {
			ds, err := c.devices(ctx)
			if err == nil {
				found := false
				for _, d := range ds {
					if d.ID == cfg["remote_id"] {
						found = true
						if want && len(d.Schemas) < 2 {
							found = false
						}
					}
				}
				if found == want {
					return
				}
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Fatalf("real upstream did not reach online=%v", want)
	}
	await(true)
	h := newHandler(sdk.ConnectorInfo{})
	if e = h.OnDeviceAdd(ctx, sdk.DeviceAddRequest{DeviceID: "real-zlm-test", DeviceConfig: cfg, AccessToken: "synthetic-only"}); e != nil {
		t.Fatal(e)
	}
	req := sdk.CommandRequest{DeviceID: "real-zlm-test", Command: map[string]any{"action": "play"}}
	r, e := h.OnCommand(ctx, req)
	if e != nil {
		t.Fatal(e)
	}
	var response struct {
		URLs map[string]string `json:"urls"`
	}
	if json.Unmarshal([]byte(r.Message), &response) != nil || response.URLs["rtsp"] == "" {
		t.Fatal("no RTSP playback address")
	}
	decode := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-rtsp_transport", "tcp", "-i", response.URLs["rtsp"], "-an", "-frames:v", "3", "-f", "null", "-")
	if _, e = decode.CombinedOutput(); e != nil {
		t.Fatal("real RTSP decoding failed")
	}
	if response.URLs["hls"] != "" {
		decode = exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-i", response.URLs["hls"], "-an", "-frames:v", "3", "-f", "null", "-")
		if _, e = decode.CombinedOutput(); e != nil {
			t.Fatal("real HLS decoding failed")
		}
		t.Log("HLS address decoded three synthetic frames")
	}
	t.Log("merged multi-protocol discovery and RTSP address decoded three synthetic frames")
	_ = publisher.Process.Kill()
	_ = publisher.Wait()
	stopped = true
	await(false)
	if _, e = h.OnCommand(ctx, req); e == nil {
		t.Fatal("play succeeded after real upstream unregister")
	}
	t.Log("publisher stopped, stream unregistered, offline playback rejected")
}

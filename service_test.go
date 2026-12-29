package main

import (
	"context"
	"encoding/json"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fixture(t *testing.T, body *string) (*httptest.Server, map[string]any) {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/index/api/getMediaList" || r.URL.RawQuery != "" {
			t.Errorf("unexpected request")
		}
		_ = r.ParseForm()
		if r.Form.Get("secret") != "test-only" {
			t.Error("missing secret")
		}
		_, _ = w.Write([]byte(*body))
	}))
	t.Cleanup(s.Close)
	return s, map[string]any{"base_url": s.URL, "secret": "test-only", "play_http_base": "https://media.example", "play_rtsp_base": "rtsp://media.example:554"}
}

const mediaFixture = `{"code":0,"data":[{"vhost":"a","app":"live","stream":"test","schema":"rtsp","totalReaderCount":2},{"vhost":"a","app":"live","stream":"test","schema":"rtmp","totalReaderCount":2},{"vhost":"a","app":"live","stream":"test","schema":"hls","totalReaderCount":2},{"vhost":"b","app":"live","stream":"test","schema":"rtsp"}]}`

func TestDiscoveryMergeIdentityPagination(t *testing.T) {
	body := mediaFixture
	_, cfg := fixture(t, &body)
	c, _ := newServiceClient(cfg)
	ds, e := c.devices(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if len(ds) != 2 || len(ds[0].Schemas) != 3 || ds[0].Readers != 2 {
		t.Fatalf("bad merge: %#v", ds)
	}
	if deviceNumber(ds[0].ID) == deviceNumber(ds[1].ID) {
		t.Fatal("vhost identity collision")
	}
	h := newHandler(sdk.ConnectorInfo{})
	r, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: marshal(cfg), Page: 2, PageSize: 1})
	if e != nil || r.Total != 2 || len(r.List) != 1 {
		t.Fatalf("pagination: %+v %v", r, e)
	}
	if strings.Contains(marshal(r), "test-only") || strings.Contains(marshal(r), "media.example") {
		t.Fatal("discovery credential/address leak")
	}
}
func TestPlaybackBindingOfflineAndEscaping(t *testing.T) {
	body := mediaFixture
	_, cfg := fixture(t, &body)
	cfg["remote_id"] = streamID("a", "live", "test")
	h := newHandler(sdk.ConnectorInfo{})
	ctx := context.Background()
	if _, e := h.OnCommand(ctx, sdk.CommandRequest{DeviceID: "dev", Command: map[string]any{"action": "play"}}); e == nil {
		t.Fatal("unbound play")
	}
	_ = h.OnDeviceAdd(ctx, sdk.DeviceAddRequest{DeviceID: "dev", DeviceConfig: cfg, AccessToken: "x"})
	r, e := h.OnCommand(ctx, sdk.CommandRequest{DeviceID: "dev", Command: map[string]any{"action": "play"}})
	if e != nil || !r.OK || !strings.Contains(r.Message, "hls.m3u8") {
		t.Fatalf("play: %+v %v", r, e)
	}
	if strings.Contains(r.Message, "test-only") {
		t.Fatal("secret in playback")
	}
	body = `{"code":0,"data":[]}`
	if _, e = h.OnCommand(ctx, sdk.CommandRequest{DeviceID: "dev", Command: map[string]any{"action": "play"}}); e == nil {
		t.Fatal("offline play")
	}
	_ = h.OnDeviceDelete(ctx, sdk.DeviceDeleteRequest{DeviceID: "dev"})
	if len(h.bound) != 0 || len(h.tokens) != 0 || len(h.clients) != 0 {
		t.Fatal("unbind cleanup")
	}
	d := remoteDevice{Vhost: "v&x", App: "a?x", Stream: "s#y", Schemas: []string{"rtsp"}}
	urls, e := playURLs(cfg, d)
	if e != nil || !strings.Contains(urls["rtsp"], "a%3Fx/s%23y?vhost=v%26x") {
		t.Fatalf("escaping %v %v", urls, e)
	}
}
func TestFailuresNoSecretLeak(t *testing.T) {
	for _, b := range []string{`{"code":-100,"msg":"test-only"}`, `{"data":[]}`, `oops`} {
		body := b
		_, cfg := fixture(t, &body)
		c, _ := newServiceClient(cfg)
		_, e := c.devices(context.Background())
		if e == nil || strings.Contains(e.Error(), "test-only") {
			t.Fatalf("unsafe error %v", e)
		}
	}
	for _, u := range []string{"file:///tmp/x", "https://user:pass@example.com", "http://example.com?secret=x"} {
		if _, e := newServiceClient(map[string]any{"base_url": u, "secret": "test-only"}); e == nil {
			t.Fatal("unsafe URL")
		}
	}
}
func TestRestartReconciliationAndConfigChange(t *testing.T) {
	body := mediaFixture
	_, cfg := fixture(t, &body)
	cfg["remote_id"] = streamID("a", "live", "test")
	accesses := []map[string]any{{"voucher": marshal(cfg), "devices": []any{map[string]any{"id": "dev", "protocol_config": marshal(map[string]any{"remote_id": cfg["remote_id"]}), "voucher": `{"username":"token1"}`}}}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 200, "data": accesses})
	}))
	defer srv.Close()
	info := sdk.ConnectorInfo{BackendURL: srv.URL, ServiceIdentifier: "zlmediakit", InstanceID: "test", RuntimeToken: "test-only-runtime"}
	h := newHandler(info)
	server := sdk.NewServer(info, h)
	if e := reconcileOnce(context.Background(), server.Platform(), h); e != nil {
		t.Fatal(e)
	}
	if len(h.bound) != 1 || h.tokens["dev"] != "token1" {
		t.Fatalf("restore failed %+v", h.bound)
	}
	cfg["play_http_base"] = "https://changed.example"
	accesses[0]["voucher"] = marshal(cfg)
	if e := reconcileOnce(context.Background(), server.Platform(), h); e != nil {
		t.Fatal(e)
	}
	if value(h.bound["dev"], "play_http_base") != "https://changed.example" {
		t.Fatal("config not updated")
	}
	accesses = nil
	if e := reconcileOnce(context.Background(), server.Platform(), h); e != nil {
		t.Fatal(e)
	}
	if len(h.bound) != 0 {
		t.Fatal("stale binding")
	}
}

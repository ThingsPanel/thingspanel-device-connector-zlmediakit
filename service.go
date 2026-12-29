package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	sdk "github.com/thingspanel/device-connector-sdk-go"
)

type remoteDevice struct {
	ID      string
	Vhost   string
	App     string
	Stream  string
	Schemas []string
	Readers int
}
type mediaEntry struct {
	Vhost   string `json:"vhost"`
	App     string `json:"app"`
	Stream  string `json:"stream"`
	Schema  string `json:"schema"`
	Readers int    `json:"totalReaderCount"`
}
type serviceClient struct {
	baseURL, token string
	http           *http.Client
}

func validURL(raw string, schemes ...string) (*url.URL, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("invalid service URL")
	}
	for _, s := range schemes {
		if u.Scheme == s {
			return u, nil
		}
	}
	return nil, fmt.Errorf("unsupported service URL scheme")
}
func newServiceClient(cfg map[string]any) (*serviceClient, error) {
	base := strings.TrimRight(value(cfg, "base_url"), "/")
	if _, e := validURL(base, "http", "https"); e != nil {
		return nil, e
	}
	secret := value(cfg, "secret")
	if secret == "" {
		return nil, fmt.Errorf("secret is required")
	}
	return &serviceClient{baseURL: base, token: secret, http: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func streamID(vhost, app, stream string) string { return marshal([]string{vhost, app, stream}) }
func (c *serviceClient) devices(ctx context.Context) ([]remoteDevice, error) {
	body := url.Values{"secret": {c.token}}.Encode()
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/index/api/getMediaList", strings.NewReader(body))
	if e != nil {
		return nil, fmt.Errorf("invalid API request")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, e := c.http.Do(req)
	if e != nil {
		return nil, fmt.Errorf("ZLMediaKit request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ZLMediaKit HTTP %d", resp.StatusCode)
	}
	var out struct {
		Code *int         `json:"code"`
		Data []mediaEntry `json:"data"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&out); e != nil {
		return nil, fmt.Errorf("invalid ZLMediaKit response")
	}
	if out.Code == nil || *out.Code != 0 {
		return nil, fmt.Errorf("ZLMediaKit API rejected request")
	}
	merged := map[string]*remoteDevice{}
	for _, d := range out.Data {
		if d.Vhost == "" || d.App == "" || d.Stream == "" || d.Schema == "" {
			continue
		}
		id := streamID(d.Vhost, d.App, d.Stream)
		m := merged[id]
		if m == nil {
			m = &remoteDevice{ID: id, Vhost: d.Vhost, App: d.App, Stream: d.Stream}
			merged[id] = m
		}
		if !slices.Contains(m.Schemas, d.Schema) {
			m.Schemas = append(m.Schemas, d.Schema)
		}
		if d.Readers > m.Readers {
			m.Readers = d.Readers
		}
	}
	devices := make([]remoteDevice, 0, len(merged))
	for _, m := range merged {
		sort.Strings(m.Schemas)
		devices = append(devices, *m)
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].ID < devices[j].ID })
	return devices, nil
}

type handler struct {
	info      sdk.ConnectorInfo
	mu        sync.RWMutex
	bound     map[string]map[string]any // platform device ID -> merged service and device config
	tokens    map[string]string
	clients   map[string]mqtt.Client
	reconcile chan struct{}
}

func newHandler(info sdk.ConnectorInfo) *handler {
	return &handler{info: info, bound: map[string]map[string]any{}, tokens: map[string]string{}, clients: map[string]mqtt.Client{}, reconcile: make(chan struct{}, 1)}
}

func (h *handler) FormConfig(context.Context) (sdk.FormConfig, error) {
	return sdk.FormConfig{Schema: map[string]any{"type": "object", "title": "ZLMediaKit 连接", "properties": map[string]any{
		"base_url":       map[string]any{"type": "string", "title": "服务地址", "description": "ZLMediaKit HTTP API 根地址，建议使用 HTTPS 或可信内网"},
		"secret":         map[string]any{"type": "string", "title": "API Secret", "inputType": "password"},
		"play_http_base": map[string]any{"type": "string", "title": "浏览器可达 HTTP(S) 播放根地址"},
		"play_rtsp_base": map[string]any{"type": "string", "title": "可选 RTSP(S) 播放根地址"},
		"play_rtmp_base": map[string]any{"type": "string", "title": "可选 RTMP(S) 播放根地址"},
	}, "required": []string{"base_url", "secret"}, "x-order": []string{"base_url", "secret"}}}, nil
}

func (h *handler) FormConfigFor(ctx context.Context, req sdk.FormConfigRequest) (sdk.FormConfig, error) {
	if req.FormType == "CFG" {
		return sdk.FormConfig{Schema: map[string]any{
			"type": "object", "title": "ZLMediaKit 流绑定", "properties": map[string]any{},
		}}, nil
	}
	return h.FormConfig(ctx)
}

func (h *handler) RawFormDataFor(_ context.Context, req sdk.FormConfigRequest) (any, bool, error) {
	if req.FormType == "VCRT" {
		return map[string]any{}, true, nil
	}
	return nil, false, nil
}

func (h *handler) ListDevices(ctx context.Context, req sdk.DeviceListRequest) (sdk.DeviceListResponse, error) {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(req.Voucher), &cfg); err != nil {
		return sdk.DeviceListResponse{}, fmt.Errorf("invalid access-point voucher: %w", err)
	}
	c, err := newServiceClient(cfg)
	if err != nil {
		return sdk.DeviceListResponse{}, err
	}
	items, err := c.devices(ctx)
	if err != nil {
		return sdk.DeviceListResponse{}, err
	}
	list := make([]sdk.DiscoveredDevice, 0, len(items))
	for _, d := range items {
		if strings.TrimSpace(d.ID) == "" {
			continue
		}
		list = append(list, sdk.DiscoveredDevice{DeviceName: d.App + "/" + d.Stream, DeviceNumber: deviceNumber(c.baseURL + "\x00" + d.ID), Description: "ZLMediaKit stream", ProtocolConfig: marshal(map[string]any{"remote_id": d.ID}), AdditionalInfo: marshal(map[string]any{"vhost": d.Vhost, "app": d.App, "stream": d.Stream, "schemas": d.Schemas})})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].DeviceNumber < list[j].DeviceNumber })
	page, size := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 1000 {
		size = 1000
	}
	if page > len(list)/size+1 {
		return sdk.DeviceListResponse{Total: len(list), List: []sdk.DiscoveredDevice{}}, nil
	}
	start := (page - 1) * size
	end := start + size
	if start > len(list) {
		start = len(list)
	}
	if end > len(list) {
		end = len(list)
	}
	return sdk.DeviceListResponse{Total: len(list), List: list[start:end]}, nil
}

func (h *handler) OnDeviceAdd(_ context.Context, req sdk.DeviceAddRequest) error {
	if e := validateBinding(req.DeviceID, req.DeviceConfig); e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.tokens[req.DeviceID] != req.AccessToken {
		if client := h.clients[req.DeviceID]; client != nil {
			client.Disconnect(250)
		}
		delete(h.clients, req.DeviceID)
	}
	h.bound[req.DeviceID] = clone(req.DeviceConfig)
	h.tokens[req.DeviceID] = req.AccessToken
	return nil
}
func (h *handler) OnConfigUpdate(_ context.Context, req sdk.ConfigUpdateRequest) error {
	if e := validateBinding(req.DeviceID, req.DeviceConfig); e != nil {
		return e
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bound[req.DeviceID] = clone(req.DeviceConfig)
	return nil
}
func (h *handler) OnDeviceDelete(_ context.Context, req sdk.DeviceDeleteRequest) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.bound, req.DeviceID)
	delete(h.tokens, req.DeviceID)
	if c := h.clients[req.DeviceID]; c != nil {
		c.Disconnect(250)
	}
	delete(h.clients, req.DeviceID)
	return nil
}
func (h *handler) OnEvent(context.Context, sdk.EventNotification) error {
	select {
	case h.reconcile <- struct{}{}:
	default:
	}
	return nil
}

func value(m map[string]any, k string) string {
	if m == nil {
		return ""
	}
	s, _ := m[k].(string)
	return strings.TrimSpace(s)
}
func marshal(v any) string { b, _ := json.Marshal(v); return string(b) }
func clone(m map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	return out
}
func deviceNumber(id string) string {
	sum := sha256.Sum256([]byte(id))
	return "zlm-" + hex.EncodeToString(sum[:14])
}

func (h *handler) snapshot() (map[string]map[string]any, map[string]string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	cfg := map[string]map[string]any{}
	tok := map[string]string{}
	for id, c := range h.bound {
		cfg[id] = clone(c)
		tok[id] = h.tokens[id]
	}
	return cfg, tok
}

func (h *handler) runTelemetry(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			h.mu.Lock()
			for _, c := range h.clients {
				c.Disconnect(250)
			}
			h.mu.Unlock()
			return
		case <-ticker.C:
			h.publishTelemetry(ctx)
		}
	}
}

func (h *handler) publishTelemetry(ctx context.Context) {
	if h.info.MQTTBroker == "" {
		return
	}
	configs, tokens := h.snapshot()
	type fetchResult struct {
		devices []remoteDevice
		err     error
	}
	fetched := map[string]fetchResult{}
	for deviceID, cfg := range configs {
		client, err := newServiceClient(cfg)
		if err != nil {
			continue
		}
		key := marshal([]string{client.baseURL, client.token})
		result, ok := fetched[key]
		if !ok {
			result.devices, result.err = client.devices(ctx)
			fetched[key] = result
		}
		devices, err := result.devices, result.err
		if err != nil {
			if m := h.mqttClient(deviceID, tokens[deviceID]); m != nil {
				h.mu.RLock()
				if !sameConfig(h.bound[deviceID], cfg) || h.tokens[deviceID] != tokens[deviceID] {
					h.mu.RUnlock()
					continue
				}
				t := m.Publish("devices/telemetry", 1, false, marshal(map[string]any{"upstream_reachable": false, "observed_at": time.Now().UTC().Format(time.RFC3339Nano)}))
				t.WaitTimeout(5 * time.Second)
				h.mu.RUnlock()
			}
			continue
		}
		remoteID := value(cfg, "remote_id")
		var found *remoteDevice
		for i := range devices {
			if devices[i].ID == remoteID {
				found = &devices[i]
				break
			}
		}
		m := h.mqttClient(deviceID, tokens[deviceID])
		if m == nil {
			continue
		}
		online := found != nil
		metrics := map[string]any{"stream_online": online, "upstream_reachable": true, "observed_at": time.Now().UTC().Format(time.RFC3339Nano)}
		if found != nil {
			metrics["reader_count"] = found.Readers
			metrics["protocols"] = strings.Join(found.Schemas, ",")
		}
		// Binding may have changed during the upstream read. Never publish an obsolete snapshot.
		h.mu.RLock()
		if !sameConfig(h.bound[deviceID], cfg) || h.tokens[deviceID] != tokens[deviceID] {
			h.mu.RUnlock()
			continue
		}
		t := m.Publish("devices/telemetry", 1, false, marshal(metrics))
		t.WaitTimeout(5 * time.Second)
		status := "0"
		if online {
			status = "1"
		}
		st := m.Publish("devices/status/"+deviceID, 1, false, status)
		st.WaitTimeout(5 * time.Second)
		h.mu.RUnlock()
	}
}

func (h *handler) mqttClient(deviceID, token string) mqtt.Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	if token == "" || h.tokens[deviceID] != token {
		return nil
	}
	if client := h.clients[deviceID]; client != nil {
		if client.IsConnected() {
			return client
		}
		client.Disconnect(250)
		delete(h.clients, deviceID)
	}
	opts := mqtt.NewClientOptions().AddBroker(h.info.MQTTBroker).SetClientID("svc-" + deviceID).SetUsername(token).SetConnectTimeout(5 * time.Second).SetAutoReconnect(false)
	c := mqtt.NewClient(opts)
	t := c.Connect()
	if !t.WaitTimeout(6*time.Second) || t.Error() != nil {
		return nil
	}
	h.clients[deviceID] = c
	return c
}

// OnCommand returns only addresses for a currently bound, registered stream.
// SDK 1.1.0 exposes a string Message; the result is JSON inside that field.
func (h *handler) OnCommand(ctx context.Context, req sdk.CommandRequest) (sdk.CommandResponse, error) {
	if value(req.Command, "action") != "play" {
		return sdk.CommandResponse{}, fmt.Errorf("only action=play is supported")
	}
	configs, _ := h.snapshot()
	cfg, ok := configs[req.DeviceID]
	if !ok {
		return sdk.CommandResponse{}, fmt.Errorf("device is not bound")
	}
	c, e := newServiceClient(cfg)
	if e != nil {
		return sdk.CommandResponse{}, e
	}
	ds, e := c.devices(ctx)
	if e != nil {
		return sdk.CommandResponse{}, e
	}
	for _, d := range ds {
		if d.ID == value(cfg, "remote_id") {
			urls, e := playURLs(cfg, d)
			if e != nil {
				return sdk.CommandResponse{}, e
			}
			h.mu.RLock()
			defer h.mu.RUnlock()
			if !sameConfig(h.bound[req.DeviceID], cfg) {
				return sdk.CommandResponse{}, fmt.Errorf("binding changed")
			}
			return sdk.CommandResponse{OK: true, Message: marshal(map[string]any{"urls": urls, "authentication": "upstream on_play policy applies"})}, nil
		}
	}
	return sdk.CommandResponse{}, fmt.Errorf("stream is offline")
}
func playURLs(cfg map[string]any, d remoteDevice) (map[string]string, error) {
	out := map[string]string{}
	for _, p := range []struct {
		key      string
		schemes  []string
		protocol string
		suffix   string
	}{
		{"play_http_base", []string{"http", "https"}, "hls", "/hls.m3u8"},
		{"play_http_base", []string{"http", "https"}, "rtmp", ".live.flv"},
		{"play_rtsp_base", []string{"rtsp", "rtsps"}, "rtsp", ""},
		{"play_rtmp_base", []string{"rtmp", "rtmps"}, "rtmp", ""},
	} {
		raw := value(cfg, p.key)
		if raw == "" || !slices.Contains(d.Schemas, p.protocol) {
			continue
		}
		u, e := validURL(raw, p.schemes...)
		if e != nil {
			return nil, e
		}
		// Escaped path components prevent app/stream from changing URL query or fragment.
		base := strings.TrimRight(u.String(), "/") + "/" + url.PathEscape(d.App) + "/" + url.PathEscape(d.Stream) + p.suffix
		q := url.Values{"vhost": {d.Vhost}}
		kind := p.protocol
		if p.suffix == ".live.flv" {
			kind = "http_flv"
		}
		out[kind] = base + "?" + q.Encode()
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("configure a playback base for an available protocol")
	}
	return out, nil
}

func validateBinding(id string, cfg map[string]any) error {
	if id == "" {
		return fmt.Errorf("device_id required")
	}
	if _, e := newServiceClient(cfg); e != nil {
		return e
	}
	var parts []string
	if json.Unmarshal([]byte(value(cfg, "remote_id")), &parts) != nil || len(parts) != 3 {
		return fmt.Errorf("remote_id must encode vhost/app/stream")
	}
	for _, s := range parts {
		if s == "" {
			return fmt.Errorf("stream identity contains empty component")
		}
	}
	return nil
}

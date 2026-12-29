# ThingsPanel ZLMediaKit 视频流接入

直接连接已有 ZLMediaKit HTTP REST API，将已注册的视频流发现并绑定为 ThingsPanel 设备。按 `vhost/app/stream` 合并同一流的 RTSP、RTMP、HLS 等多协议条目，轮询上报流在线状态、读者数及协议列表，并按需返回已有服务的播放地址。

不需要 WVP，不提供 GB28181 信令；不创建拉流代理、转流、转码、录像或存储。ZLMediaKit 的流注册由原有视频系统负责。插件不内置 ZLMediaKit 或播放器，也不绕过上游播放鉴权。

当前安装器请使用 **1.0.1 及以上版本**。1.0.0 的镜像标签不符合已核对安装器的镜像白名单要求；1.0.1 将来源和许可元数据保留在 OCI 索引注解及镜像内许可证文件中。

## 安装条件

- ThingsPanel 服务接入与托管运行身份接口；Go SDK 固定 v1.1.0。
- 已有、可访问的 ZLMediaKit 实例，支持 `/index/api/getMediaList` 的 secret 认证和 POST 表单参数。
- 平台安装器为 `zlmediakit` 注册服务并注入运行身份、后端与 MQTT 地址。通过受信任签名目录安装；目录由目标维护方填写实际镜像 ID、地址并签名。
- API 建议使用 HTTPS 或受控内网。插件回调端口只向平台开放，不应暴露到公网。
- 播放地址必须从观看者网络可达。浏览器 HTTPS 页面还需 HTTPS 播放源。播放器/编码格式、跨域、证书与端口由现有系统配置。

## 租户配置和发现

1. 安装后在服务接入点填写 `base_url`（API 根地址）及 `secret`（ZLMediaKit 的 API Secret）。凭据保存在租户接入点，不能写入镜像或清单。
2. 按需填写 `play_http_base`、`play_rtsp_base`、`play_rtmp_base`，分别为观看者可达的 HTTP(S)、RTSP(S)、RTMP(S) 根地址，不含流路径、查询参数或用户名密码。未配置播放根地址仍可发现和监测。
3. 点击发现并绑定 `app/stream`。`protocol_config.remote_id` 是 JSON 编码的 `[vhost,app,stream]`，设备编号使用 API 根地址与该三元组摘要；跨 vhost 同名流保持独立。
4. 等待一次轮询（默认每 10 秒；网络调用及 MQTT 发送耗时另计），查看 `stream_online`、`upstream_reachable`、`reader_count`、`protocols`、`observed_at`。
5. 解绑后不再上报。重启后从平台读取当前接入点与绑定，凭据不写本地文件。

## 按需播放

平台对绑定设备调用 SDK 回调 `POST /api/v1/device/command`：

```json
{"device_id":"平台设备ID","command":{"action":"play"}}
```

返回 `{"ok":true,"message":"{...}"}`；SDK v1.1.0 的 `message` 内为 JSON 对象，包含 `urls` 和鉴权提示。只返回当前已注册且具备对应协议的地址：HLS `/app/stream/hls.m3u8`、HTTP-FLV `/app/stream.live.flv`、RTSP/RTMP `/app/stream`，保留 vhost 查询参数。地址交给支持该协议的现有播放器。此版本不改 ThingsPanel 页面，也不声明内置视频播放界面。

离线、未绑定、绑定发生变化或未配置相应播放根地址会返回错误。不把播放地址或 API Secret 写入遥测、发现结果或日志。API Secret 只用于 API 请求，不自动作为播放凭据；已有 `on_play` 或代理鉴权继续生效。需要带令牌或动态签名的播放策略应由原有视频服务提供，本版本不生成播放授权。

## 状态和错误

- `getMediaList` 成功且三元组存在：在线，读者数取多协议条目的最大 `totalReaderCount`，不重复累加。
- API 成功且三元组消失：离线；发布设备状态 `0`，再次注册后恢复为 `1`。
- API 超时、HTTP 错误、认证失败或无有效 `code=0`：只发布 `upstream_reachable=false`，不把旧的流状态当作新观测。平台应同时查看观测时间和可达性。
- 每轮对同一 API 地址/凭据仅请求一次，合并后分发给该接入点的绑定设备。请求超时 8 秒，响应限 8 MiB，不跟随重定向；错误不回显上游正文或凭据。
- 启动、平台通知、每 60 秒触发绑定对账；可设 `SERVICE_SYNC_INTERVAL=5s` 用于隔离验收。托管身份被拒绝后停止对账并要求修复身份。

## 构建

```sh
go test -race ./...
docker build -t ghcr.io/thingspanel/thingspanel-device-connector-zlmediakit:1.0.1 .
```

本地仅健康和表单检查可不接平台：

```sh
CONNECTOR_SERVICE_IDENTIFIER=zlmediakit CONNECTOR_INSTANCE_ID=local \
CONNECTOR_LISTEN_ADDR=:9001 go run .
```

正式运行由安装器注入 `THINGSPANEL_BACKEND_URL`、`TP_PLUGIN_RUNTIME_TOKEN`（或只读 token 文件）、`TP_MQTT_BROKER`；不要把租户 Secret 用作平台运行身份。

## 文档

- [接口映射](docs/api-mapping.md)
- [许可证依据](docs/license-evidence.md)
- [验证记录与边界](docs/acceptance.md)
- [发布安装清单](device-connector.yaml)

本项目独立实现，采用 MIT。第三方依赖见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

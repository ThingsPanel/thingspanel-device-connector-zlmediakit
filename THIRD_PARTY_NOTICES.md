# Third-party notices

This connector is independently implemented from public interfaces. It uses the ThingsPanel Connector Kit service-go template and the following Go dependencies. Their licenses apply to their respective code, separately from this project's MIT license.

| Dependency | Version | License |
| --- | --- | --- |
| ThingsPanel device-connector-sdk-go | v1.1.0 | Apache-2.0; LICENSE available in owning repository at 01080bb994fe7c1f882da1a1d90f127b42854413 |
| Eclipse Paho MQTT Go | v1.5.0 | EPL-2.0 / Eclipse Distribution License v1.0 (BSD-3-Clause) |
| gorilla/websocket | v1.5.3 | BSD-2-Clause |
| golang.org/x/net | v0.27.0 | BSD-3-Clause |
| golang.org/x/sync | v0.7.0 | BSD-3-Clause |

Copies are under docs/licenses. Paho's license identifies both EPL and EDL; this distribution relies on its permissive EDL alternative. No third-party source is modified.

The SDK v1.1.0 module archive lacks a LICENSE file. The license above is preserved from the current owning repository; no claim is made that the missing file was in the module archive.

ZLMediaKit and the similarly licensed client are not bundled into the connector image. The upstream test image is used only as an isolated test service. API reference: https://docs.zlmediakit.com/guide/media_server/restful_api .

# 验证记录

版本：1.0.0；验证记录更新至 2026-12-29。源代码与平台安装验收分列。

| 层次 | 结果 | 证据 |
| --- | --- | --- |
| API 模拟 | 通过 | go test -race：多协议合并、跨 vhost 标识、分页、离线拒绝播放、URL 转义、异常不回显密钥 |
| 生命周期模拟 | 通过 | 启动对账恢复、配置更新、删除绑定；使用模拟平台 |
| 真实 MQTT + 合成 API | 通过 | 独立本地 Mosquitto，在线→下线→恢复、API 不可达、解绑停止上报 |
| 真实 ZLMediaKit + 合成媒体 | 通过 RTSP 与上下线 | 独立上游容器，合成 H.264 160×90 / 5 fps，实际解码 3 帧；停推后注销且拒绝播放 |
| HLS / HTTP-FLV / RTMP 播放 | URL 映射有单测；未实播验收 | 本轮上游返回的注册协议未含 HLS，因此不声称完成 HLS 解码 |
| 镜像 | 公开可拉取 amd64 / arm64 | 固定摘要和每架构 config digest 见 release/image-index.json |
| 容器限制 | amd64 实际运行通过 | 非 root、只读文件系统、去除 capabilities、64 MiB、无持久卷；健康与表单检查通过 |
| ThingsPanel 平台读回 | 未验 | 本机既有 CE 62713/28080 API 返回 502，随后 Docker daemon 不可达；未重启或修改共享平台 |
| 正式签名目录安装 | 未验 | 按要求不改共享签名目录；提供每架构安装条目，需维护方纳入受信目录 |
| 现场设备 | 未验 | 无用户现场上游服务；不宣称摄像头品牌兼容 |

- 基础 CI/镜像：[52414080598](https://github.com/ThingsPanel/thingspanel-device-connector-zlmediakit/actions/runs/52414080598)
- 容器限制与真实上游复核：[52414745988](https://github.com/ThingsPanel/thingspanel-device-connector-zlmediakit/actions/runs/52414745988)，两个 job 均通过。
- 真实上游：[52414314523](https://github.com/ThingsPanel/thingspanel-device-connector-zlmediakit/actions/runs/52414314523)，TestRealZLMediaKit 20.88s 通过。
- 本轮真实上游镜像摘要：`sha256:891e5e16929312ab6a97b87fcf6777e3217e752143d8e8d6d18aa5e12cfcc74f`，仅用于隔离测试，不随插件分发。

复现 MQTT 验证：先启动独立匿名本地 broker，再运行 `ZLM_TEST_MQTT=tcp://127.0.0.1:59683 go test -race -v ./...`。默认 `go test` 跳过外部 broker 测试。匿名 MQTT 端口仅绑定回环地址。

真实媒体测试见 real_upstream_test.go 与 CI 的 upstream job；测试会向指定的隔离上游推送并停止一条合成流，不能指向生产。插件生产代码只调用 getMediaList，不包含推流测试行为。

资源中心：投稿 `bf9c7d60-e28d-43f8-a364-71630967b47b`，`zlmediakit / 1.0.0 / device`，已提交并读回为 `pending`。未审批；未宣称已上架。场景资料为安防消防；投稿接口无独立行业字段。

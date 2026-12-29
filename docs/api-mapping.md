# 官方接口映射

依据：https://docs.zlmediakit.com/guide/media_server/restful_api 与 https://docs.zlmediakit.com/guide/media_server/play_url_rules 。核对日期 2026-12-28。

| 功能 | 官方依据 | 本插件 |
| --- | --- | --- |
| 认证 | REST API 通用 secret 参数，GET/POST | POST urlencoded body，不用 URL query |
| 发现 | `/index/api/getMediaList`，每协议独立条目 | 按 vhost/app/stream 合并；稳定编号 |
| 在线 | 同接口中三元组存在或消失 | 每轮成功观测后发布 stream_online 与 MQTT status |
| 读者 | totalReaderCount | 多协议最大值，避免重复计数 |
| 播放 | Playing URL Rules | 仅基于当前注册协议构造已有服务地址，不调用 addStreamProxy |
| 注册/注销 | 可通过 getMediaList 反映 | 本版本选择轮询，无须修改上游 Hook 配置 |
| 重启 | ThingsPanel service/access/list | SDK 托管身份启动对账；无凭据落盘 |
| 解绑 | 平台通知后重新读绑定 | 删除本地绑定及 MQTT 客户端；周期对账兜底 |

`observed_at` 为本插件本轮观测时间，不冒充上游采集时间。默认虚拟主机同样保留 `vhost=__defaultVhost__`。HLS 按已注册 `hls` 条目提供；不假设所有实例或按需配置下都已开启 HLS。播放器支持及鉴权由既有服务决定。

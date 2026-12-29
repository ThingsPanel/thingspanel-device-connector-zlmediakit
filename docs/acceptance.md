# 验证记录

当前修正版：1.0.1，镜像构建源 99b6a3b，2026-12-29。运行代码与 1.0.0 相同，仅修正镜像元数据并扩充实际媒体测试。

| 层次 | 实测结果 |
| --- | --- |
| API / 生命周期模拟 | race / vet 通过；合并、跨 vhost、分页、认证错误、解绑、配置更新、重启恢复 |
| 独立真实 MQTT + 合成 API | 上线→下线→恢复、不可达和解绑停止发送通过 |
| 本机真实 arm64 ZLMediaKit + 合成视频 | RTSP、HTTP-FLV、RTMP 各解码 3 帧；停推注销/离线拒绝通过，TestRealZLMediaKit 36.82s |
| HLS | 未列入本次 getMediaList 注册协议，未通过 HLS 实播验收 |
| 双架构修正镜像 | 匿名读取 amd64/arm64 索引与 config digest 通过，Config.Labels 均为空，许可证文件仍随镜像分发 |
| 独立签名 Agent 安装 | arm64 通过：有效目录接受、篡改目录拒绝、prepare/grant/activate 正式 1.0.1 镜像 |
| 安装器运行限制 | 实际 UID 65534:65534、只读根文件系统、64 MiB、0.1 CPU、16 PID、cap-drop ALL、no-new-privileges；HTTP 健康通过 |
| 真实本地 ThingsPanel | 专属租户、合法租户运行身份、独立服务、平台表单与多协议发现通过；完整绑定/遥测/重启/解绑未通过 |
| 平台阻塞 | 验收中共享实验后端曾进入 Restarting (2)；后续虽短暂显示 running，58145 健康与初始化接口仍持续连接被拒，Docker inspect/logs/控制请求也出现超时。没有重启、修补或改写共享平台。不能以发现成功替代遥测读回 |
| 正式默认目录 / 安装页面 | 未验证；本轮仅用独立 Agent、独立测试签名根和目录，未修改共享或生产签名目录 |
| 现场上游 / 品牌摄像头 | 未验证；媒体均为本任务生成的无声 160×90 / 5fps H.264 |

## 1.0.0 安装兼容问题

1.0.0 两个 OCI Config.Labels 导致现用 Agent 的 safePreparationImage 拒绝 prepare（400 outside allowlist）。1.0.1 将来源及 MIT 元数据移至 OCI index annotations，保留镜像内完整许可证；同一 Agent 接受 1.0.1 并启动成功。没有修改 Agent 或放宽其策略。

- [1.0.1 CI：test / upstream / image 均通过](https://github.com/ThingsPanel/thingspanel-device-connector-zlmediakit/actions/runs/52418091243)
- [镜像摘要与各架构 ID](../release/image-index.json)
- [本地补验摘要](evidence/local-acceptance.json)

## 资源中心

原投稿 bf9c7d60-e28d-43f8-a364-71630967b47b：zlmediakit / 1.0.0 / device。2026-12-29 已通过登录后的审批列表只读确认仍待审。未重提、未审批。该投稿仍引用不兼容镜像，不应直接批准。1.0.1 清单已准备在 marketplace/manifest-1.0.1.draft.json，尚未提交，待用户安排旧稿处理。

## 恢复验收的条件

由实验平台维护方恢复现有后端并确认稳定后，复用专属测试租户完成真实绑定、遥测读回、读者数变化、流注销/恢复、配置变化、重启与解绑。测试账户路径已加入本机验收授权索引。正式受信目录纳入和现场设备仍须各自维护方处理。

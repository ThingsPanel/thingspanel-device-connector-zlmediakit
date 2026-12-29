# 安装器维护方交接

发布 ID、服务标识和 MQTT 插件前缀分别为 `zlmediakit`、`zlmediakit`、`plugin/zlmediakit/`。ThingsPanel 管理 API 使用平台注入的托管身份，设备遥测仍使用平台绑定设备的 MQTT 凭据；ZLMediaKit Secret 只属于租户接入点。

## 制品

- 固定 OCI 索引摘要及每架构镜像 ID：[release/image-index.json](../release/image-index.json)。
- [amd64 目录条目](../release/catalog-entry-amd64.json)、[arm64 目录条目](../release/catalog-entry-arm64.json)。这些是待纳入目标受信目录的条目，尚非已签名目录。
- OCI 镜像有 `/app` 入口、`10001:10001` 用户；HTTP 端口 9001、健康路径 `/health`。不需要宿主机映射协议媒体端口，也不需要写卷或 Docker socket。

## 纳入目标平台

1. 安装主机按对应架构拉取固定摘要，核对实际 `docker image inspect --format '{{.Id}}' IMAGE` 与对应条目的 `image_id`。
2. 按目标环境填写 `THINGSPANEL_BACKEND_URL` 和 `TP_MQTT_BROKER`，保留 `CONNECTOR_SERVICE_IDENTIFIER` 与服务登记标识一致。运行 token 由平台安装过程注入，不能手写到目录。
3. 由目录维护方在独立暂存目录合并条目，使用目标安装器正式发布流程签名和验证，再交给受信分发链路。不可用本项目的未签名 JSON 替代生产受信目录。
4. 超级管理员在插件管理选择 `zlmediakit / 1.0.1` 安装，核对运行状态、镜像、健康检查、服务标识与托管身份。回调端口只允许平台访问。
5. 独立测试租户添加 ZLMediaKit 接入点、发现并绑定合成流，读回遥测；停推、恢复、改接入配置、解绑和重启后再次核对。真实现场上游还需单独验收。

本轮未改共享签名目录。已用独立测试签名根/目录完成正式 1.0.1 镜像的 Agent 安装；目标平台安装页面和遥测读回仍未完成。真实 ZLMediaKit 流与媒体解码验证不替代此关口。完整步骤依据 ThingsPanel Connector Kit 的 [发布安装指南](https://github.com/ThingsPanel/thingspanel-connector-kit/blob/main/docs/publish-and-install.md)。

## 1.0.1 打包兼容修正

实际本地签名 Agent 验收发现其 safePreparationImage 会拒绝带 Config.Labels 的镜像。1.0.0 含两个 OCI 标签，因此 prepare 被拒；1.0.1 将来源与 MIT 元数据移至 OCI 索引 annotations，镜像内 LICENSE/第三方声明保留，运行代码和 API 不变。1.0.0 原投稿仅查询，不重提或审批；1.0.1 资源中心资料另待原投稿处理后对齐。

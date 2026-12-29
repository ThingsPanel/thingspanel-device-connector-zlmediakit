# 许可与查重依据

2026-12-28 查询 ThingsPanel GitHub 仓库名、本机相关文档/清单以及正式资源中心插件目录，未发现 `zlmediakit` 同名插件。本插件与 GB28181/WVP 接入边界不同：只监测已有媒体流，不实现 SIP 信令。

同类开源 HTTP API 与 Hook 客户端：

- https://github.com/chengxiaosheng/ZLMediaKit.HttpApi
- 固定提交：`6ad75208896e92c7d6f2e3fb8f4da44a34780d6f`
- https://github.com/chengxiaosheng/ZLMediaKit.HttpApi/blob/6ad75208896e92c7d6f2e3fb8f4da44a34780d6f/LICENSE
- GitHub license API 识别为 MIT；原文存档见 [similar-client-MIT.txt](similar-client-MIT.txt)。

据用户“同类开源则开源且尽可能宽松”要求，本插件独立实现采用 MIT。未复制该客户端代码。ZLMediaKit 自身及各依赖的许可不自动覆盖所有构建选项，本插件不打包或再分发上游 MediaServer；隔离验收使用的上游镜像单独记录，不纳入插件镜像。

Go 服务模板源自 ThingsPanel Connector Kit 的 service-go，保留 SDK v1.1.0 与其托管身份契约。依赖许可证独立遵守，见第三方声明。

# 版本记录

## v1.1.1

- English and Chinese deployment guides, plus a prebuilt Linux amd64 Docker image. No changes to application behavior.
- 新增双语说明和预构建的 Docker 镜像。已有部署无需更新程序。

## v1.1.0

- 新增和换网生成的安全组规则使用随机备注，移除成员昵称。保留对旧规则的匹配与回收。
- 启动时检查成员和管理入口的 HTTPS Origin 配置。请移除路径、查询参数和末尾斜杠。
- 增加来源配置与匿名备注的回归测试、发布前检查说明和静态演示。
- 公开版从干净的源码快照开始。升级现有实例前请参阅 [备份和升级](QUICKSTART.md#升级与备份)。

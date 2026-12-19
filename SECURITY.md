# Security and privacy

[简体中文](#安全与隐私)

Report issues privately to **fri17.me@gmail.com** with the affected version and a redacted description. Never post credentials, invitation codes, IP addresses, cloud identifiers, state files or raw logs in public issues.

- A browser keeps its own private key. Revoke the pass if a device is lost.
- Protect data/frigate.json and its backups. It stores password and invitation digests, browser public keys, grants, source addresses and audit events. Keep the installation key separate from state and backups.
- Live rules send source addresses and port ranges to Alibaba Cloud. New rule descriptions use random identifiers. Older rules may retain nicknames.
- Optional IP lookup contacts api64.ipify.org. Local live grants query api.ipify.org from the server. HTTPS team deployments use the visitor address supplied by the trusted local proxy. The website simulation uses example addresses only.
- Initialize on loopback, restrict administrator access and grant minimal RAM permissions. Do not expose port 17817 directly. Shared public IPs can admit other devices. Authenticate at the destination service and monitor cloud cleanup.

# 安全与隐私

## 报告问题

请将安全问题私发到 **fri17.me@gmail.com**，附版本、部署模式和脱敏后的复现说明。请勿在公开 Issue 中粘贴邀请码、访问密钥、账号 ID、真实 IP、域名、资源名称、状态文件、日志或控制台截图。需要描述网络时请用 example.org 和 203.0.113.0/24 等文档示例。

## 数据流向

- 服务端的 data/frigate.json 记录管理员密码摘要、通行证、浏览器公钥、资源、授权记录、来源地址和审计事件。采用密钥文件保存云凭据时，请把密钥与状态文件分开保管。两者及其备份均须限制访问。
- 浏览器保留通行证私钥。请使用本人设备和独立浏览器配置，设备丢失时由管理员吊销通行证。
- 真实授权需要向阿里云提交安全组、端口和来源地址。新规则的备注只含随机标识。旧版本曾写入昵称，升级不会改写旧规则或已产生的云审计记录。
- 用户页的可选 IP 查询会访问 api64.ipify.org。本机模式使用真实授权时，服务端通过 api.ipify.org 获取出口 IPv4。HTTPS 团队部署从同机反向代理取得源地址。项目介绍站的演示不请求这些接口。

## 上线前检查

1. 使用模拟环境完成绑定、换网、撤销和到期演练。通过回环地址离线初始化管理员，禁止直接暴露 17817。
2. 团队部署采用 HTTPS。反向代理必须覆盖来源地址，确认没有额外 CDN 或转发层。建议将管理端与成员入口分域并限制管理入口来源。
3. 优先使用 RAM 角色并限制授权范围。先在单独测试安全组验证回收，定期对照云端规则。
4. 共享出口可能让其他设备也能连接。目标服务须独立认证。到期回收由 FriGate 执行，停机或权限异常时需人工核查残留规则。
5. 使用单进程和持久化目录。升级前备份状态与密钥，避免在尚有临时规则时删除实例。

# FriGate

[English](README.md) · **简体中文**

**阿里云安全组自助 IP 白名单。** 换了网络，也能自己更新阿里云安全组的 IP 白名单，不用再把新 IP 发给管理员。

[体验换网演示](https://frigate.fri17.me/?lang=zh) · [下载发行包](https://github.com/FRI17X/FriGate/releases/latest) · [部署与使用指南](QUICKSTART.zh-CN.md)

[隐私与安全边界](SECURITY.md) · [MIT 许可](LICENSE) · [版本变化](CHANGELOG.md)

## 从公司回到家，为什么又连不上开发环境了？

```mermaid
flowchart TD
    A["换了网络，公网 IP 变了<br/>安全组仍只允许公司的 IP"]
    A --> B["手动维护白名单"]
    A --> C["使用已绑定的 FriGate 通行证"]
    B --> D["成员查 IP、发给管理员"]
    D --> E["等管理员登录阿里云<br/>核对端口、修改规则"]
    E --> F["到期还要记得手动清理"]
    C --> G["成员点「更新当前 IP」"]
    G --> H["FriGate 回收旧规则<br/>按原端口放行新 IP"]
    H --> I["按原到期时间自动回收"]
    style C fill:#164e63,color:#fff,stroke:#0e7490
    style G fill:#164e63,color:#fff,stroke:#0e7490
```

管理员提前定好**谁能访问哪些端口、每次能用多久**。成员换网时不用等人改规则，也不需要阿里云账号。

## FriGate 怎么工作？

```mermaid
sequenceDiagram
    participant A as 管理员
    participant B as 成员浏览器
    participant F as FriGate
    participant C as 阿里云安全组
    A->>F: 选资源和时长，生成一次性邀请码
    A-->>B: 私发邀请码和网页地址
    B->>F: 首次绑定，提交邀请码和公钥
    F-->>B: 验证签名，绑定通行证
    Note over B,F: 私钥留在浏览器，后续自动验证
    B->>F: 点击「一键授权」
    F->>F: 校验通行证，识别当前公网 IP
    F->>C: 检查现有规则，按需添加临时规则
    C-->>F: 返回云端规则供核对
    F-->>B: 显示放行结果
    opt 期间换网
        B->>F: 点击「更新当前 IP」
        F->>C: 先回收旧规则，再放行新 IP
    end
    F->>C: 到期或撤销时，清理本次添加的规则
```

**业务流量直接到目标服务器。** FriGate 只管理安全组规则，不转发 SSH、数据库等连接。放行依据是公网 IP，同一出口的其他设备也可能访问这些端口，目标服务仍需独立认证。

- **成员免注册、免安装。** 邀请码 24 小时有效，绑定后通行证可用 90 天。更换浏览器或清除站点数据后需重新签发。
- **单次授权最长 7 天。** 例如上午 10 点放行 8 小时，下午 2 点换网，仍在下午 6 点到期。请保持 FriGate 在线并保留云权限，以便按时回收。
- **一个 Go 程序即可运行。** 内置管理页和用户页，无需数据库。

## 本机试用

[下载并解压](https://github.com/FRI17X/FriGate/releases/latest)，在解压目录运行 `./frigate`，Windows 使用 `.\frigate.exe`。

打开 [管理页](http://127.0.0.1:17817/admin) 设置密码、添加资源并生成邀请码，再到 [用户页](http://127.0.0.1:17817/) 绑定体验。默认模拟运行，不修改阿里云。给团队使用前，请按 [快速指南](QUICKSTART.zh-CN.md) 配置 HTTPS 和阿里云权限。

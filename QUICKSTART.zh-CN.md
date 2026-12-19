# FriGate · 快速开始

[English](QUICKSTART.md) · **简体中文**

普通用户只需打开管理员发来的网页。以下步骤供部署者使用。

## 1. 下载对应平台的压缩包

打开 [GitHub Releases](https://github.com/FRI17X/FriGate/releases/latest)，在 Assets 里选一个带平台名的文件。Source code 是源代码。

| 设备 | 文件名里的平台 |
| --- | --- |
| 阿里云 ECS、常见 Linux 服务器 | linux-amd64 |
| ARM Linux 服务器 | linux-arm64 |
| Apple 芯片 Mac | darwin-arm64 |
| Intel Mac | darwin-amd64 |
| Windows x64 | windows-amd64 |

Linux 和 Mac 用 `uname -m` 查看架构。x86_64 对应 amd64，aarch64 或 arm64 对应 arm64。下载 SHA256SUMS 后，可在下载目录执行 `shasum -a 256 文件名` 或 PowerShell 的 `Get-FileHash 文件名`，与清单里同名文件核对。构建未做系统代码签名或 Apple 公证。遇到系统拦截请先核实来源，也可按文末说明从源码构建。

## 2. 先在本机体验

将压缩包解压到可写目录，进入解压后的文件夹，从终端启动。无需安装 Go、Node.js 或数据库。

```sh
# Linux x86-64 示例，其他平台替换文件名
tar -xzf FriGate-v1.1.1-linux-amd64.tar.gz
cd FriGate-v1.1.1-linux-amd64
./frigate
```

Windows 解压 ZIP 后在该目录打开 PowerShell，执行 `.\frigate.exe`。保持终端运行。请使用仅自己的 Windows 账户可访问的目录。Windows 无法通过 POSIX 文件权限检查，不支持安装密钥文件保存 AK。建议在本机模拟，团队环境使用 Linux 和 RAM 角色。

1. 打开 [管理页](http://127.0.0.1:17817/admin)，设置至少 12 个字符的管理员密码。
2. 在「资源管理」添加一个资源，例如开发环境，端口填 `3000-3010, 8080`。仅支持 TCP。
3. 在「通行证」填写昵称，选资源、时长，生成并复制邀请码。默认 7 天，可自定义 1–10080 分钟。
4. 用同一电脑的常用浏览器打开 [用户页](http://127.0.0.1:17817/)，粘贴邀请码并绑定，点击「一键授权」。默认模拟环境不会写入阿里云。管理员可在审计中核对记录。

按 Ctrl+C 停止。下次从同一工作目录启动，数据在 `data/frigate.json`。不要把本机地址发给团队，也不要把本机模式直接代理到公网。

## 3. 让团队通过 HTTPS 使用

以下适用于全新 Linux 服务器，需已配置 systemd、同机 Nginx 和有效 HTTPS 域名。使用单独的全新解压目录，不要带入演示数据。已有部署请直接看文末升级说明。

**在服务器的解压目录**执行以下命令。先检查系统中没有同名服务或用户。第一阶段只在回环地址启动，初始化完成前不要配置公网代理。

```sh
sudo useradd --system --user-group --home-dir /var/lib/frigate --shell /usr/sbin/nologin frigate
sudo install -m 755 frigate /usr/local/bin/frigate
sudo install -d -m 700 -o frigate -g frigate /var/lib/frigate
sudo install -d -m 750 -o root -g frigate /etc/frigate
sudo sh -c 'set -Ce; umask 077; head -c 32 /dev/urandom > /etc/frigate/installation.key'
sudo chgrp frigate /etc/frigate/installation.key
sudo chmod 640 /etc/frigate/installation.key
sudo -u frigate sh -c 'cd /var/lib/frigate && exec /usr/local/bin/frigate'
```

**在自己电脑另开终端**，建立临时隧道，把 SSH 目标替换成自己的账号和主机。

```sh
ssh -N -L 127.0.0.1:17818:127.0.0.1:17817 user@server
```

打开 [初始化页](http://127.0.0.1:17818/admin)，仅设置管理员密码。成功后在两个终端分别按 Ctrl+C 停止临时进程。若显示登录页而非初始化页，请先核实是否已有数据。

**回到服务器解压目录**。把下面的 gate.example.org 改成真实域名，不带路径或尾斜杠。

```sh
sed 's|https://example.com|https://gate.example.org|' deploy/frigate.service | sudo tee /etc/systemd/system/frigate.service >/dev/null
sudo install -m 644 deploy/gate.conf /etc/nginx/frigate-gate.conf
sudo systemctl daemon-reload
sudo systemctl enable --now frigate
sudo systemctl is-active frigate
```

在对应 HTTPS 站点的 Nginx `server { … }` 块内加入一行 `include /etc/nginx/frigate-gate.conf;`，然后执行 `sudo nginx -t && sudo systemctl reload nginx`。只对外开放已有 HTTPS 服务，不开放 17817。示例要求 Nginx 直接接收访客连接，不能在前面再套 CDN 或其他代理，否则可能放行代理地址。

- 管理员打开 `https://gate.example.org/gate/admin` 登录。启动失败时查 `sudo journalctl -u frigate -n 40`。登录返回 403 时核对域名、HTTPS 和反代请求头。
- 成员打开 `https://gate.example.org/gate/` 绑定。私发一次性邀请码，24 小时有效。原浏览器下次自动验证，换网后点「更新当前 IP」。

### 可选：管理端使用独立域名

成员入口保持原域名，避免丢失浏览器绑定。先为管理域名配置 HTTPS，然后设置服务环境变量 `FRIGATE_ADMIN_ORIGIN=https://admin.example.org`。原有 `FRIGATE_ORIGIN` 仍指向成员站点。

- 两个站点都代理 `/gate/`，分别用 `proxy_set_header X-FriGate-Site https://成员域名;` 和 `proxy_set_header X-FriGate-Site https://管理域名;` 覆盖请求头，使用实际域名，不带尾斜杠。不要直接转发客户端提供的站点标记。
- 管理站点提供 `/gate/admin`、`/gate/api/session` 和 `/gate/api/admin/` 下的接口。成员站点可将旧管理页面跳转至新入口，管理接口应拒绝访问。两个站点均需提供前端静态资源。
- 重启服务并重新登录管理端。成员浏览器会使用已绑定的密钥自动验证。成员会话只用 HttpOnly Cookie 传递，HTTPS 模式还启用 Secure。请勿在任一站点托管不受信任的脚本。

## 4. 启用真实放行

在管理端进入「阿里云连接」，选择地域，优先使用 ECS 实例 RAM 角色。按下方权限清单配置读写权限。点击「连接并查询安全组」，选定测试安全组并「启用真实放行」。此时才新建通行证，原模拟通行证不会变为真实授权。请用成员代号。新规则备注仅包含 FriGate 随机标识，云端仍会看到来源 IP、端口和操作记录。旧版本已创建的规则沿用原备注直到回收。

已有规则不会随通行证到期删除。不要手改 FriGate 生成的备注。暂停、吊销或删除通行证会触发临时规则回收。恢复通行证后，原浏览器可以重新授权当前 IP。

### 阿里云权限与核验

1. 在「阿里云连接」输入地域 ID 和 RAM AccessKey ID、AccessKey Secret，或使用临时 STS 凭据，或在 ECS 使用实例 RAM 角色。也可在启动环境提供 FRIGATE_ECS_REGION、FRIGATE_STS_ID、FRIGATE_STS_SECRET、FRIGATE_STS_TOKEN。临时凭据仅驻留内存，手动输入的 STS 需在重启或过期后重新提供。配置安装密钥后 AccessKey 使用 AES-GCM 加密保存。不要使用主账号密钥。
2. 使用独立测试安全组，授权 ecs:DescribeSecurityGroups、ecs:DescribeSecurityGroupAttribute、ecs:AuthorizeSecurityGroup 和 ecs:RevokeSecurityGroup。限制写权限到测试安全组。连接测试只验证读权限。选定安全组，点「启用真实放行」。
3. 新签发一张自定义 1 分钟通行证，在未绑定的浏览器配置打开用户端。点击放行后服务通过 HTTPS 请求 api.ipify.org 查询本机出口 IPv4，按单 IP /32 写入入站规则。代理、VPN、共享 NAT 可能使出口与目标流量不符。HTTPS 部署直接使用受信代理传入的来源 IP，不依赖 ipify。
4. 在控制台查看 FriGate- 前缀的规则，测试目标端口。云端读回规则后才显示生效，不保证目标服务可达。发现冲突或不能判定的规则时会拒绝新增。撤销或到期后按标记、协议、来源和端口核对，再按规则 ID 删除。确认控制台规则消失后再停止服务。

**回收依赖本机运行、联网和有效的云权限。** 安全组规则本身没有本地倒计时。关机、休眠、网络故障和 STS 过期可能导致放行超时。恢复服务和原地域凭据后会继续处理。规则被手工修改时请人工核对。不要删除待回收的状态文件。

## 升级与备份

单独备份安装密钥和状态文件，勿公开。升级前确认没有临近到期的规则，停服后备份旧程序和数据，再替换同架构的可执行文件并重启。保留工作目录、密钥和服务配置，不要重复初始化。v0.7 用户先按下方说明迁移。

状态仅写入工作目录下的 data/frigate.json。包含管理员密码摘要、未用邀请码摘要、浏览器公钥、资源、通行证、授权和最近 200 条审计记录。按所有者读写权限原子替换。不要多进程共用文件。

v0.7 升级时先停止旧服务，在项目目录运行一次 `python3 tools/migrate_v07.py`。原数据库保留用于回退。旧通行证保留模拟模式，旧审批请求不转为真实授权。全新安装无需 Python。

## Docker 镜像（可选）

使用 Linux x86-64 容器时，下载发行包中的 Docker 镜像并比对 SHA256SUMS。无需解压或编译。

~~~sh
docker load -i FriGate-v1.1.1-docker-amd64.tar.gz
docker run --rm -p 127.0.0.1:17817:17817 -v frigate-demo:/app/data fri17x/frigate:1.1.1
~~~

访问上面的本机管理页。容器移除后数据保留在 frigate-demo 卷。其他架构可以在源码目录运行 docker compose up --build。

## 构建

使用 Go 1.24、Node.js 22.12+ 和 pnpm 10。

```sh
(cd web && pnpm install --frozen-lockfile && pnpm build)
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w" -o frigate .
```

分发只需可执行文件。也可用 docker compose up --build 启动独立本机实例。容器网络的公网出口可能与宿主机不同。

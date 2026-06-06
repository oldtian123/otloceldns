# oldtian's localdns service

`otlocaldns` 是一个轻量级本地 DNS 代理服务，命令名为 `localdns`。

它适合在局域网里做“自定义域名解析”：比如把 `openlist.lan.oldtian.top`、`nas.home.arpa`、`*.home.arpa` 解析到局域网服务器 IP，避免记忆一堆 IP 和端口。

## 功能特性

- 命令行运行，不需要 GUI。
- 支持 Windows、Linux、macOS 的跨平台结构。
- 支持本地 DNS 监听，默认建议同时监听 IPv4 和 IPv6：

```yaml
listen:
  - "127.0.0.1:53"
  - "[::1]:53"
```

- 第一版只返回本地 A 记录，也就是 IPv4 地址。
- 支持精确域名匹配，例如 `nas.home.arpa`。
- 支持简单通配符后缀匹配，例如 `*.home.arpa`。
- 精确匹配优先级高于通配符匹配。
- 多条通配符都匹配时，后缀更长、更具体的规则优先。
- 未命中本地规则的域名会转发到上游 DNS。
- 命中本地规则但查询 AAAA 等非 A 类型时，会返回本地空答案，不再转发到公网 DNS，避免浏览器优先 IPv6 时跑到公网服务器。
- 支持安装成系统服务，Windows 下可注册为开机自启动服务。
- 支持生成 hosts 文件受管区块，但 hosts 只支持精确域名，不支持通配符。

暂不包含：GUI、Web 管理后台、托盘图标、DoH/DoT、证书管理、自动修改系统 DNS、Nginx/Caddy/Traefik 配置管理、端口转发。

## 编译

需要先安装 Go。

在项目根目录执行：

```powershell
go mod tidy
go build -o localdns.exe ./cmd/localdns
```

如果访问 `proxy.golang.org` 失败，可以切换 Go 代理：

```powershell
go env -w GOPROXY=https://goproxy.cn,direct
go env -w GOSUMDB=sum.golang.google.cn
go mod tidy
go build -o localdns.exe ./cmd/localdns
```

查看版本：

```powershell
.\localdns.exe version
```

## 配置文件

默认配置文件名是 `config.yaml`。程序会按以下顺序查找：

1. 命令行传入的 `--config <path>`。
2. 当前工作目录下的 `config.yaml`。
3. 可执行文件同级目录下的 `config.yaml`。
4. Windows: `C:\ProgramData\LocalDNS\config.yaml`。
5. Linux: `/etc/localdns/config.yaml`。
6. macOS: `/usr/local/etc/localdns/config.yaml`。

示例：

```yaml
listen:
  - "127.0.0.1:53"
  - "[::1]:53"

upstreams:
  - "223.5.5.5:53"
  - "1.1.1.1:53"

rules:
  - domain: "*.home.arpa"
    ip: "192.168.1.100"

  - domain: "nas.home.arpa"
    ip: "192.168.1.50"

log:
  level: "info"
  file: "./logs/localdns.log"
```

如果你要把项目上传到 GitHub，建议不要提交包含真实内网域名、内网 IP、家庭网络结构的私有配置。可以把真实配置保存为 `config.local.yaml`，然后运行：

```powershell
.\localdns.exe run --config .\config.local.yaml
```

安装服务时也可以指定私有配置路径：

```powershell
.\localdns.exe install --config "D:\Tools\LocalDNS\config.local.yaml"
```

## 命令

```text
localdns run
localdns install
localdns uninstall
localdns start
localdns stop
localdns restart
localdns test <domain>
localdns hosts preview
localdns hosts apply
localdns hosts remove
localdns version
```

说明：

- `run`：前台运行，适合调试。
- `install`：安装为系统服务。
- `uninstall`：卸载系统服务。
- `start`：启动服务。
- `stop`：停止服务。
- `restart`：重启服务。
- `test <domain>`：只读取配置并测试匹配结果，不发起真实 DNS 查询。
- `hosts preview`：预览将写入 hosts 文件的精确域名记录。
- `hosts apply`：写入 hosts 文件受管区块。
- `hosts remove`：删除 hosts 文件中的 LocalDNS 受管区块。
- `version`：显示版本。

## 匹配规则

匹配优先级：

1. 精确域名。
2. 通配符后缀。
3. 未命中则转发上游 DNS。

示例：

```yaml
rules:
  - domain: "*.home.arpa"
    ip: "192.168.1.100"

  - domain: "nas.home.arpa"
    ip: "192.168.1.50"
```

匹配结果：

```text
nas.home.arpa    -> 精确匹配 nas.home.arpa -> 192.168.1.50
newapi.home.arpa -> 通配符匹配 *.home.arpa -> 192.168.1.100
lobe.home.arpa   -> 通配符匹配 *.home.arpa -> 192.168.1.100
www.baidu.com    -> 未命中本地规则 -> 转发上游 DNS
```

注意：

- 查询域名末尾带点也能匹配，例如 `nas.home.arpa.`。
- 匹配时不区分大小写。
- 第一版只支持 `*.domain` 这种简单通配符，不支持 `api-*.domain` 或正则。
- `*.home.arpa` 不匹配 `home.arpa` 本身。如果根域名也要生效，需要额外写一条精确规则。

## Windows 安装为服务

请使用“管理员 PowerShell”。

```powershell
cd "D:\Tools\LocalDNS"

.\localdns.exe install
.\localdns.exe start
```

服务名：

```text
otlocaldns
```

显示名：

```text
Oldtian LocalDNS Service
```

检查状态：

```powershell
Get-Service otlocaldns
sc.exe qc otlocaldns
```

如果 `sc.exe qc otlocaldns` 里看到 `AUTO_START`，说明已经设置为开机自启动。

常用管理命令：

```powershell
.\localdns.exe stop
.\localdns.exe start
.\localdns.exe restart
.\localdns.exe uninstall
```

如果安装时报错：

```text
Access is denied.
```

说明当前终端不是管理员权限。

## 设置系统 DNS

本软件不会自动修改系统 DNS，避免误操作导致断网。你需要手动把当前网卡 DNS 指到本机。

Windows 建议设置：

```text
IPv4 首选 DNS：127.0.0.1
IPv4 备用 DNS：留空

IPv6 首选 DNS：::1
IPv6 备用 DNS：留空
```

如果 IPv6 DNS 仍然指向路由器，例如 `fe80::...`，Windows 可能绕过本地 DNS，导致 `ping` 或浏览器解析到公网地址。

修改后刷新缓存：

```powershell
ipconfig /flushdns
```

测试：

```powershell
nslookup openlist.lan.example.com 127.0.0.1
nslookup openlist.lan.example.com ::1
nslookup openlist.lan.example.com
ping openlist.lan.example.com
```

默认 `nslookup` 应该走本机 DNS，而不是路由器或公网 DNS。

## 浏览器和代理软件

如果命令行解析正常，但浏览器打开域名异常，请检查浏览器或系统代理。

例如 v2rayN、Clash、SwitchyOmega 可能会让浏览器请求先进入 `127.0.0.1:xxxx` 代理端口。此时浏览器可能不走系统 DNS。

建议把局域网域名和内网 IP 设为直连：

```text
*.lan.example.com
lan.example.com
192.168.0.0/16
10.0.0.0/8
172.16.0.0/12
```

Chrome DevTools 的 Network 面板里，如果 `Remote Address` 显示 `127.0.0.1:10080` 之类，就说明请求进入了本机代理。

## Nginx / 反向代理关系

LocalDNS 只负责解析域名，不负责端口转发。

例如：

```text
openlist.lan.example.com -> 192.168.10.3
```

浏览器访问：

```text
http://openlist.lan.example.com
```

实际访问的是：

```text
192.168.10.3:80
```

如果 OpenList 实际运行在 `5244` 端口，需要 Nginx、Caddy 或 Traefik 反向代理：

```nginx
server {
    listen 80;
    server_name openlist.lan.example.com;

    location / {
        proxy_pass http://192.168.10.3:5244;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## hosts 文件管理

hosts 文件只能写精确域名，不能写通配符，也不能把某个后缀“指向 DNS 服务器”。

可以写：

```text
192.168.1.50 nas.home.arpa
```

不能写：

```text
192.168.1.100 *.home.arpa
```

预览：

```powershell
.\localdns.exe hosts preview
```

写入：

```powershell
.\localdns.exe hosts apply
```

删除 LocalDNS 管理的区块：

```powershell
.\localdns.exe hosts remove
```

使用临时 hosts 文件测试：

```powershell
.\localdns.exe hosts preview --hosts-file .\hosts.test
.\localdns.exe hosts apply --hosts-file .\hosts.test
```

生成的受管区块类似：

```text
# BEGIN LOCALDNS MANAGED BLOCK
# Managed by localdns. Manual edits inside this block may be overwritten.
# hosts files do not support wildcard domains; use system DNS 127.0.0.1 for wildcard rules.
192.168.1.50 nas.home.arpa
# END LOCALDNS MANAGED BLOCK
```

## 权限和 53 端口

DNS 默认使用 53 端口。监听 53 端口通常需要管理员或 root 权限。

Windows 检查 53 端口占用：

```powershell
netstat -ano | findstr ":53"
```

查看进程：

```powershell
tasklist /FI "PID eq <PID>"
```

Linux 检查：

```bash
sudo ss -lntup '( sport = :53 )'
sudo ss -lnuup '( sport = :53 )'
```

macOS 检查：

```bash
sudo lsof -nP -iTCP:53 -iUDP:53
```

## 哪些文件不要提交到 GitHub

建议不要提交：

- `logs/` 日志目录。
- `*.log` 日志文件。
- `localdns.exe`、`localdns` 等编译产物。
- `.gocache/` 本地 Go 构建缓存。
- `config.local.yaml`、`config.private.yaml` 等私有配置。
- `.env`、`.env.*` 环境变量文件。
- `hosts.test` 等临时测试文件。

这些规则已经写在 `.gitignore` 里。

## 项目结构

```text
cmd/localdns/main.go          CLI 入口
internal/config/config.go     配置读取、默认值、校验
internal/config/yaml.go       YAML 兼容解析
internal/dnsproxy/matcher.go  规则匹配
internal/dnsproxy/server.go   DNS 服务
internal/dnsproxy/upstream.go 上游 DNS 转发
internal/hosts/hosts.go       hosts 文件受管区块
internal/logger/logger.go     基础日志
internal/service/service.go   系统服务管理
```

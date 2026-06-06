# oldtian's localdns service

`otlocaldns` is a lightweight cross-platform local DNS proxy. The command name is `localdns`.

It lets you map custom LAN domains such as `nas.home.arpa` or `*.home.arpa` to local IPv4 addresses, while forwarding everything else to upstream DNS servers.

## Features

- Runs as a command-line DNS proxy.
- Supports A records for local custom rules.
- Supports exact domain rules.
- Supports simple wildcard suffix rules such as `*.home.arpa`.
- Forwards unmatched queries and non-A queries to upstream DNS.
- Reads `config.yaml`.
- Can install, uninstall, start, stop, and restart as a system service through `github.com/kardianos/service`.
- Keeps DNS core logic separate from service management code for Windows, Linux, and macOS migration.

Not included in v1: GUI, web admin, tray icon, AAAA/CNAME/TXT rules, DoH/DoT, HTTPS certificates, automatic system DNS changes, Nginx/Caddy/Traefik management, or port forwarding.

## Quick Start

Build:

```powershell
go build -o localdns.exe ./cmd/localdns
```

Run in foreground:

```powershell
.\localdns.exe run
```

Test matching without starting DNS:

```powershell
.\localdns.exe test newapi.home.arpa
.\localdns.exe test nas.home.arpa
.\localdns.exe test www.baidu.com
```

Use a custom config path:

```powershell
.\localdns.exe run --config C:\Tools\LocalDNS\config.yaml
.\localdns.exe test newapi.home.arpa --config C:\Tools\LocalDNS\config.yaml
```

## Commands

```text
localdns run
localdns install
localdns uninstall
localdns start
localdns stop
localdns restart
localdns test <domain>
localdns version
```

`run` starts the DNS proxy in the foreground and prints logs to the terminal.

`install` installs the service. On Windows this installs a Windows Service; on Linux it can install a system service; on macOS it can install a launchd service depending on platform support from `kardianos/service`.

`test` only reads config and evaluates local rules. It does not send a DNS query.

## Configuration

Create `config.yaml` next to the executable:

```yaml
listen: "127.0.0.1:53"

upstreams:
  - "223.5.5.5:53"
  - "1.1.1.1:53"

rules:
  - domain: "*.home.arpa"
    ip: "192.168.1.100"

  - domain: "*.lab.arpa"
    ip: "192.168.1.200"

  - domain: "nas.home.arpa"
    ip: "192.168.1.50"

log:
  level: "info"
  file: "./logs/localdns.log"
```

Config lookup order:

1. `--config <path>` when provided.
2. `config.yaml` in the current working directory.
3. `config.yaml` next to the executable.
4. Windows: `C:\ProgramData\LocalDNS\config.yaml`.
5. Linux: `/etc/localdns/config.yaml`.
6. macOS: `/usr/local/etc/localdns/config.yaml`.

## Matching Rules

Priority:

1. Exact match.
2. Wildcard suffix match.
3. Upstream DNS forwarding.

Examples:

```text
nas.home.arpa    -> exact match nas.home.arpa -> 192.168.1.50
newapi.home.arpa -> wildcard match *.home.arpa -> 192.168.1.100
lobe.home.arpa   -> wildcard match *.home.arpa -> 192.168.1.100
www.baidu.com    -> no local rule -> upstream DNS
```

Domain matching is case-insensitive. A trailing DNS dot is ignored, so `newapi.home.arpa.` matches the same rule as `newapi.home.arpa`.

If multiple wildcard rules match, the rule with the longest suffix wins.

## Windows Deployment

Recommended directory:

```text
C:\Tools\LocalDNS
├── localdns.exe
├── config.yaml
└── logs
    └── localdns.log
```

Open PowerShell as Administrator:

```powershell
cd C:\Tools\LocalDNS
.\localdns.exe install
.\localdns.exe start
```

Check status in the Windows Services app. The service name is `otlocaldns`, and the display name is `Oldtian LocalDNS Service`.

To stop and uninstall:

```powershell
.\localdns.exe stop
.\localdns.exe uninstall
```

## Set System DNS Manually

This program does not automatically modify your system DNS settings. This avoids accidental network breakage.

On Windows:

1. Open Network Connections.
2. Open the active network adapter properties.
3. Select IPv4 properties.
4. Set preferred DNS server to `127.0.0.1`.
5. Leave alternate DNS blank, or set one only if you understand the fallback behavior.

Test with:

```powershell
nslookup newapi.home.arpa 127.0.0.1
```

On Linux or macOS, set the DNS server for the active network connection to `127.0.0.1` using your distribution or system network settings.

## Permissions and Port 53

DNS normally uses port `53`. Binding to port `53` usually requires elevated privileges.

- Windows: run `localdns install`, `localdns start`, or foreground `localdns run` as Administrator when listening on `127.0.0.1:53`.
- Linux/macOS: run as root, install as a service with the right privileges, or grant the binary permission to bind low ports.
- If port `53` is already in use, LocalDNS cannot start until that conflict is fixed.

Check port `53` on Windows:

```powershell
netstat -ano | findstr ":53"
```

Then inspect a PID:

```powershell
tasklist /FI "PID eq <PID>"
```

Check port `53` on Linux:

```bash
sudo ss -lntup '( sport = :53 )'
sudo ss -lnuup '( sport = :53 )'
```

Check port `53` on macOS:

```bash
sudo lsof -nP -iTCP:53 -iUDP:53
```

## Project Structure

```text
cmd/localdns/main.go          CLI entry
internal/config/config.go     YAML config loading and validation
internal/dnsproxy/matcher.go  Exact and wildcard rule matching
internal/dnsproxy/server.go   DNS server behavior
internal/dnsproxy/upstream.go Upstream DNS forwarding
internal/logger/logger.go     Basic file/stdout logging
internal/service/service.go   Cross-platform service wrapper
```

## Notes

This tool only resolves names. It does not forward ports. If you want `http://newapi.home.arpa` to reach a service running on a custom port, run your own reverse proxy such as Nginx, Caddy, or Traefik on the target machine.

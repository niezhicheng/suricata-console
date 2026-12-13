# Suricata Console

**Languages:** [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](docs/i18n/README.ja.md) · [한국어](docs/i18n/README.ko.md) · [Español](docs/i18n/README.es.md) · [Français](docs/i18n/README.fr.md) · [Deutsch](docs/i18n/README.de.md) · [Русский](docs/i18n/README.ru.md) · [Português](docs/i18n/README.pt.md) · [العربية](docs/i18n/README.ar.md)

Open-source **Suricata** web console: start/stop the engine, triage alerts, manage rules, CPU / NUMA affinity, and DPDK host setup.

- Backend: `server/` (Gin)
- Frontend: `web/` (Art Design Pro)
- Works on generic Linux NUMA/PCI topology; Intel / AMD / **Hygon** IOMMU; openEuler / Kylin and similar distros

**Repo:** https://github.com/niezhicheng/suricata-console  
**Release:** [v0.1.0](https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0)

## Download

From [Releases](https://github.com/niezhicheng/suricata-console/releases):

| Asset | Description |
| --- | --- |
| `suricata-console-linux-amd64` | Linux x86_64 server binary |
| `suricata-console-darwin-arm64` | macOS Apple Silicon binary (dev) |
| `suricata-console-web-*.tar.gz` | Frontend static files → extract to `WEB_DIR` |
| `SHA256SUMS` | Checksums |

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
# suricata-console 0.1.0 (...)
```

## Screenshots

### Login

![Login](docs/screenshots/00-login.png)

### Overview

![Overview](docs/screenshots/01-overview.png)

### Engine (NIC / NUMA / affinity)

![Engine](docs/screenshots/02-engine.png)

### Engine (DPDK)

![DPDK](docs/screenshots/02b-engine-dpdk.png)

### Alerts

![Alerts](docs/screenshots/03-alerts.png)

### Rules

![Rules](docs/screenshots/04-rules.png)

### Logs

![Logs](docs/screenshots/05-logs.png)

## Layout

```text
server/           # Gin backend
web/              # Art Design Pro frontend
docs/screenshots  # README screenshots
docs/i18n         # Localized short READMEs
```

## Local development

### Backend

```bash
cd server
go run .
# default :8888
```

### Frontend

```bash
cd web
pnpm install --ignore-scripts
pnpm dev
# default :3006, proxies /api → 127.0.0.1:8888
```

Default login: `Super` / `123456` (simplified auth for v0.1).

## Features

- Overview: alert trends, severity stats, hot rules, instance status
- Engine: AF_PACKET / DPDK, IDS / IPS, capture & block interfaces
- **NIC ↔ PCI ↔ NUMA ↔ CPU** topology and NUMA-aware affinity presets
- DPDK: hugepages, GRUB (Hygon → `amd_iommu`), vfio bind
- Alert triage (false positive / resolved)
- Rule update / import / enable-disable by SID
- Engine logs

## Contact

Questions about deploy / Hygon / openEuler / Kylin / dual-socket NUMA / DPDK — add WeChat (say you’re from Suricata Console):

<img src="docs/contact/wechat-qr.jpg" alt="WeChat QR code" width="240" />

Outreach drafts: [`docs/articles/`](docs/articles/).  
Promo video upload notes: [`docs/videos/upload-copy.md`](docs/videos/upload-copy.md) (MP4s attached on [Release v0.1.0](https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0)).

## License

- Project code: Apache-2.0
- Art Design Pro: MIT (`web/LICENSE`)
- Suricata engine: GPLv2 (this project does not modify Suricata sources)

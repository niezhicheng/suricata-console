# Suricata Console

**语言：** [English](README.md) · [简体中文](README.zh-CN.md) · [日本語](docs/i18n/README.ja.md) · [한국어](docs/i18n/README.ko.md) · [Español](docs/i18n/README.es.md) · [Français](docs/i18n/README.fr.md) · [Deutsch](docs/i18n/README.de.md) · [Русский](docs/i18n/README.ru.md) · [Português](docs/i18n/README.pt.md) · [العربية](docs/i18n/README.ar.md)

开源的 Suricata 可视化管控台：引擎启停、告警研判、规则管理、CPU / NUMA 亲和、DPDK 环境探测。

- 后端：`server/`（Gin）
- 前端：`web/`（Art Design Pro）
- 适配：Linux 通用 NUMA/PCI 拓扑；Intel / AMD / **海光（Hygon）** IOMMU；欧拉 / 麒麟等发行版可用

**仓库：** https://github.com/niezhicheng/suricata-console  
**当前版本：** [v0.1.0](https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0)

## 下载 Release

从 [Releases](https://github.com/niezhicheng/suricata-console/releases) 获取：

- `suricata-console-linux-amd64`：Linux amd64 后端
- `suricata-console-web-*.tar.gz`：前端静态资源（解压到 `WEB_DIR`）
- `SHA256SUMS`：校验和

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## 界面预览

### 登录

![登录](docs/screenshots/00-login.png)

### 概览

![概览](docs/screenshots/01-overview.png)

### 引擎（采集口 / NUMA / 绑核）

![引擎](docs/screenshots/02-engine.png)

### 引擎（DPDK 环境）

![DPDK](docs/screenshots/02b-engine-dpdk.png)

### 告警研判

![告警](docs/screenshots/03-alerts.png)

### 规则管理

![规则](docs/screenshots/04-rules.png)

### 引擎日志

![日志](docs/screenshots/05-logs.png)

## 目录

```text
server/           # Gin 后端
web/              # Art Design Pro 前端
docs/screenshots  # README 截图
docs/i18n         # 多语言短说明
```

## 本地开发

### 后端

```bash
cd server
go run .
# 默认 :8888
```

### 前端

```bash
cd web
pnpm install --ignore-scripts
pnpm dev
# 默认 :3006，/api 代理到 127.0.0.1:8888
```

默认登录：`Super` / `123456`（一期简化鉴权）。

## 已接能力

- 概览：告警趋势、级别统计、热门规则、实例状态
- 引擎：AF_PACKET / DPDK、IDS / IPS、采集口 / 阻断口
- **网卡 ↔ PCI ↔ NUMA ↔ CPU** 拓扑展示，按 NUMA 推荐绑核
- DPDK：巨页、GRUB（含海光 `amd_iommu`）、vfio 绑卡
- 告警列表 / 搜索 / 误报与已处理研判
- 规则集更新、导入、按 SID 启停
- 引擎日志查看

## 联系作者

部署 / 海光·欧拉·麒麟 / 双路 NUMA / DPDK 问题，欢迎加微信交流（注明来意：Suricata Console）：

<img src="docs/contact/wechat-qr.jpg" alt="微信二维码" width="240" />

获客发帖草稿见 [`docs/articles/`](docs/articles/)。  
宣传视频文案与上传说明见 [`docs/videos/upload-copy.md`](docs/videos/upload-copy.md)（mp4 在 [Release v0.1.0](https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0) 附件）。

## License

- 本仓库业务代码：Apache-2.0
- Art Design Pro：MIT（见 `web/LICENSE`）
- Suricata 引擎本身：GPLv2（本项目不修改引擎源码）

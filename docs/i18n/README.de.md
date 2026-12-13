# Suricata Console

**Sprachen:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

Open-Source-**Suricata**-Webkonsole: Engine starten/stoppen, Alarme triagieren, Regeln verwalten, CPU-/NUMA-Affinität und DPDK-Host-Setup.

Vollständige Doku und Screenshots: [English README](../../README.md) / [中文说明](../../README.zh-CN.md).

## Download

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## Funktionen

- AF_PACKET / DPDK, IDS / IPS
- NIC ↔ PCI ↔ NUMA ↔ CPU Topologie und Affinität
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- Alarme, Regeln und Logs

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

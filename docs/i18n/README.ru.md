# Suricata Console

**Языки:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

Открытая веб-консоль **Suricata**: запуск/остановка движка, разбор алертов, правила, CPU / NUMA affinity и подготовка DPDK.

Полное описание и скриншоты: [English README](../../README.md) / [中文说明](../../README.zh-CN.md).

## Скачать

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## Возможности

- AF_PACKET / DPDK, IDS / IPS
- Топология NIC ↔ PCI ↔ NUMA ↔ CPU и affinity
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- Алерты, правила и логи

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

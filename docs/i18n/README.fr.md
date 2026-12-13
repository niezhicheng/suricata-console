# Suricata Console

**Langues :** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

Console web open source pour **Suricata** : démarrage/arrêt du moteur, triage des alertes, règles, affinité CPU / NUMA et préparation DPDK.

Doc complète et captures : [English README](../../README.md) / [中文说明](../../README.zh-CN.md).

## Télécharger

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## Fonctionnalités

- AF_PACKET / DPDK, IDS / IPS
- Topologie NIC ↔ PCI ↔ NUMA ↔ CPU et affinité
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- Alertes, règles et journaux

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

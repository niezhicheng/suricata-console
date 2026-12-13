# Suricata Console

**Idiomas:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

Console web open source do **Suricata**: iniciar/parar o motor, triagem de alertas, regras, afinidade CPU / NUMA e preparação DPDK.

Documentação completa e capturas: [English README](../../README.md) / [中文说明](../../README.zh-CN.md).

## Download

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## Recursos

- AF_PACKET / DPDK, IDS / IPS
- Topologia NIC ↔ PCI ↔ NUMA ↔ CPU e afinidade
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- Alertas, regras e logs

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

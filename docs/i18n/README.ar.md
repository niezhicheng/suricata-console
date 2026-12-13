# Suricata Console

**اللغات:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

وحدة تحكم ويب مفتوحة المصدر لـ **Suricata**: تشغيل/إيقاف المحرك، معالجة التنبيهات، القواعد، تقارب CPU / NUMA وإعداد DPDK.

التوثيق الكامل واللقطات: [English README](../../README.md) / [中文说明](../../README.zh-CN.md).

## التحميل

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## الميزات

- AF_PACKET / DPDK، IDS / IPS
- طوبولوجيا NIC ↔ PCI ↔ NUMA ↔ CPU والتقارب
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- التنبيهات والقواعد والسجلات

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

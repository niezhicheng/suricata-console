# Suricata Console

**言語:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

オープンソースの **Suricata** Web コンソールです。エンジンの起動/停止、アラート対応、ルール管理、CPU / NUMA アフィニティ、DPDK ホスト準備に対応します。

詳細・スクリーンショット・導入手順は [English README](../../README.md) / [中文说明](../../README.zh-CN.md) を参照してください。

## ダウンロード

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## 主な機能

- AF_PACKET / DPDK、IDS / IPS
- NIC ↔ PCI ↔ NUMA ↔ CPU トポロジとアフィニティ
- Hugepages / GRUB / vfio（Hygon は amd_iommu）
- アラート対応・ルール管理・ログ

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

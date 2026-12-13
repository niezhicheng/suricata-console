# Suricata Console

**언어:** [English](../../README.md) · [简体中文](../../README.zh-CN.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [Português](README.pt.md) · [العربية](README.ar.md)

오픈소스 **Suricata** 웹 콘솔입니다. 엔진 시작/중지, 경보 처리, 규칙 관리, CPU / NUMA 어피니티, DPDK 호스트 설정을 지원합니다.

자세한 내용·스크린샷·설치는 [English README](../../README.md) / [中文说明](../../README.zh-CN.md) 를 보세요.

## 다운로드

[https://github.com/niezhicheng/suricata-console/releases](https://github.com/niezhicheng/suricata-console/releases)

```bash
chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
```

## 주요 기능

- AF_PACKET / DPDK, IDS / IPS
- NIC ↔ PCI ↔ NUMA ↔ CPU 토폴로지 및 어피니티
- Hugepages / GRUB / vfio (Hygon → amd_iommu)
- 경보 처리 · 규칙 관리 · 로그

**License:** Apache-2.0 (project) · MIT (Art Design Pro) · Suricata engine: GPLv2

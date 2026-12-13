# Reddit (r/netsec / r/selfhosted) draft

**Title:**

```text
Open-sourced a Suricata web console: AF_PACKET/DPDK, NUMA-aware CPU pinning, alert triage
```

**Body:**

```text
I got tired of hand-editing suricata.yaml and guessing which cores belong to which NIC on dual-socket boxes, so I open-sourced a small web console around Suricata (Docker + jasonish image).

GitHub: https://github.com/niezhicheng/suricata-console
Release v0.1.0 (linux amd64 binary + web tarball): https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0

What it does:
- AF_PACKET / DPDK capture, IDS / IPS
- NIC ↔ PCI ↔ NUMA ↔ CPU topology UI + “pin to this NUMA” presets
- Hugepages / GRUB / vfio helpers (Intel / AMD / Hygon IOMMU)
- Alert triage from eve.json, rule update/import, logs

Stack: Gin + Vue (Art Design Pro). Apache-2.0 for the console code; Suricata itself stays upstream GPLv2.

Demo login: Super / 123456 (simplified auth in v0.1 — change before production).

Screenshots are in the README. Feedback / issues welcome. WeChat QR is in the repo contact section if you prefer that (common for CN deploy questions).

Happy to take brutal feedback on the NUMA/DPDK flow.
```

**Flair tips:** prefer “Tool” / “Release”; don’t spam multiple subs the same minute; include 1–2 screenshots in the post if the sub allows images.

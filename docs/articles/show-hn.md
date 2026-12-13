# Show HN draft

**Title:**

```text
Show HN: Suricata Console – web UI for IDS/IPS, DPDK and NUMA-aware CPU pinning
```

**Body:**

```text
Hi HN —

I built an open-source web console for Suricata because operating it from YAML alone is painful once you care about dual-socket NUMA layout or DPDK host prep.

https://github.com/niezhicheng/suricata-console
https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0

Highlights:
- Start/stop Suricata (Docker) with AF_PACKET or DPDK, IDS or IPS
- Shows NIC → PCI → NUMA → CPU mapping so affinity isn’t guesswork
- Helpers for hugepages, GRUB cmdline, vfio-pci bind
- Alert triage (eve.json), rules, logs

Tech: Go (Gin) backend, Vue frontend. License Apache-2.0 for the console.

Default demo login Super/123456 (intentionally simple for v0.1).

I’d love feedback especially from people running Suricata on bare metal dual-socket or DPDK setups.
```

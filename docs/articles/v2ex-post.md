# V2EX 发帖稿

**节点建议：** `security` 或 `linux`  
**标题：**

```text
开源了一个 Suricata 可视化管控台：DPDK / NUMA 绑核 / 告警研判（求拍）
```

**正文：**

```text
自己在搞流量检测，Suricata 命令行 + 改 yaml 太劝退，就做了个开源管控台。

仓库：https://github.com/niezhicheng/suricata-console
Release（二进制 + 前端包）：https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0

能干什么：
- AF_PACKET / DPDK 采集，IDS / IPS
- 网卡 ↔ PCI ↔ NUMA ↔ CPU 拓扑，按 NUMA 推荐绑核（双路实体机友好）
- 巨页 / GRUB / vfio（海光走 amd_iommu）
- 告警研判、规则更新/导入、引擎日志
- 适配欧拉 / 麒麟这类环境（标准 Linux sysfs）

默认登录 Super / 123456（一期简化鉴权，生产请自己改）。

截图在 README 里。部署或信创环境有问题可以微信交流（仓库 README 有二维码）。

求拍砖，也求 star / 试用反馈。
```

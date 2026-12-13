# 掘金 / 知乎 / 开源中国 · 长文稿

**标题建议：**

```text
开源 Suricata 可视化管控台：从 AF_PACKET 到 DPDK，双路 NUMA 也能看懂绑哪颗核
```

**标签：** Suricata、IDS、DPDK、NUMA、开源、网络安全、海光、欧拉

---

## 写在前面

Suricata 很强，但日常痛点也很实在：

- 改 `suricata.yaml`、选网卡、开 IDS/IPS 全靠手撸
- 双路机器上，网卡落在哪个 NUMA、核该绑哪边，很容易蒙
- 想上 DPDK，还要巨页、IOMMU、vfio、GRUB……一堆主机侧准备

我做了个开源项目 **Suricata Console**，用 Web 把这些串起来。

- GitHub：https://github.com/niezhicheng/suricata-console  
- Release v0.1.0：https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0  
- 技术栈：Gin 后端 + Art Design Pro 前端，Docker 跑 `jasonish/suricata`

默认登录：`Super` / `123456`（演示用，生产请改鉴权）。

## 界面长什么样

（发帖时插入仓库 `docs/screenshots/` 下图片）

1. 登录页  
2. 概览：告警趋势、实例状态  
3. 引擎：采集方式、IDS/IPS、**网卡/NUMA/CPU 拓扑**、绑核  
4. DPDK：巨页、GRUB、PCI 绑 vfio  
5. 告警研判 / 规则 / 日志  

## 核心设计

### 1. AF_PACKET 与 DPDK 双模式

- **AF_PACKET**：一般环境、虚拟机够用，选网卡名（如 `eth0`）
- **DPDK**：高吞吐实体机，选 PCI（如 `0000:00:12.0`），需要巨页 +（建议）IOMMU + vfio

控制台启动时会改主机上的 `suricata.yaml` 片段，再 `docker run` 挂进去。

### 2. 网卡 ↔ NUMA ↔ CPU，不再瞎选核

双路实体机上，网卡通常挂在某一个 NUMA 节点。收包核、工作核如果跨节点，延迟和抖动都会变差。

控制台读 Linux 标准 sysfs：

- `/sys/devices/system/node/node*/cpulist`
- PCI 设备的 `numa_node`

表格里直接显示：网卡、PCI、NUMA、本节点 CPU。一点「按此 NUMA 绑核」就能填推荐集合。

virtio 虚拟机经常报 `numa_node=-1`，界面会显示成 `node 0*`（按 node0 处理）。

### 3. 海光 / 欧拉 / 麒麟也按这套走

- NUMA 拓扑不绑死某一家 CPU，标准内核就能认  
- 写 GRUB 开 IOMMU 时：Intel → `intel_iommu=on`；AMD / **海光** → `amd_iommu=on`  
- 欧拉、麒麟一般也是 `/etc/default/grub` + grub2  

### 4. 告警与规则

- 告警来自 `eve.json`，支持误报 / 已处理研判  
- 规则可更新 ET Open、导入自定义、按 SID 启停（threshold suppress）

## 5 分钟试用（Linux amd64）

```bash
# 1. 下 Release
# https://github.com/niezhicheng/suricata-console/releases/tag/v0.1.0

chmod +x suricata-console-linux-amd64
./suricata-console-linux-amd64 version
# suricata-console 0.1.0

# 2. 解压前端到 WEB_DIR，配置好 lib/log 目录后启动
# 详见仓库 README
```

需要 Docker，以及（可选）Suricata 官方镜像拉取得通。

## 当前版本范围（诚实说）

v0.1.0 适合：

- 实验室 / 自建 SOC 试用  
- 想先把「口、核、NUMA、DPDK 准备」可视化  

还不等于：

- 完整企业级多租户、细粒度 RBAC  
- 替代商业 NTA 全家桶  

欢迎 Issue / PR。部署踩坑也可以微信聊（注明 Suricata Console）：

![微信二维码](../contact/wechat-qr.jpg)

## 结尾

如果这事对你有用，给仓库点个 Star，试用后把环境（虚拟机 / 双路 / 海光 / 欧拉）和问题丢回来，我好排优先级。

仓库再次奉上：https://github.com/niezhicheng/suricata-console

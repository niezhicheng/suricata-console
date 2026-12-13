package suricata

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/niezhicheng/suricata-console/server/global"
	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

var pciAddrRe = regexp.MustCompile(`(?i)^[0-9a-f]{4}:[0-9a-f]{2}:[0-9a-f]{2}\.[0-9a-f]$`)

const (
	grubFilePath     = "/etc/default/grub"
	grubBackupPath   = "/etc/default/grub.suricata-console.bak"
	grubMarkerBegin  = "# >>> suricata-console-dpdk"
	grubMarkerEnd    = "# <<< suricata-console-dpdk"
	defaultHugepages = 1024 // 1024 * 2M = 2GiB
)

// ProbeDPDK returns host + image readiness for Suricata DPDK.
func ProbeDPDK() suricataModel.DPDKStatus {
	st := suricataModel.DPDKStatus{
		ImageSupport: detectImageDPDK(),
		Hugepages:    readHugepages(),
		IOMMU:        readIOMMU(),
		VFIO:         readVFIO(),
		Devices:      listPCIDevices(),
		GRUB:         readGRUBInfo(),
	}
	st.RebootRequired = st.GRUB.NeedsReboot

	var blocking, warnings []string
	if !st.ImageSupport {
		blocking = append(blocking, "当前 Suricata 镜像未编译 DPDK 支持")
	}
	if !st.Hugepages.Mounted {
		blocking = append(blocking, "未挂载 /dev/hugepages")
	}
	if st.Hugepages.Total2M+st.Hugepages.Total1G == 0 {
		blocking = append(blocking, "尚未分配巨页（可先点「立即分配 2M 巨页」，或写入 GRUB 后重启）")
	}
	if !st.VFIO.ModuleLoaded {
		warnings = append(warnings, "vfio 模块未加载，绑卡时会自动尝试 modprobe")
	}
	if !st.IOMMU.EnabledInCmdline {
		warnings = append(warnings, "内核启动参数未开 IOMMU；虚拟机 virtio 口可能需要 unsafe-noiommu 才能绑 vfio-pci")
	}
	if st.IOMMU.UnsafeNoIOMMU {
		warnings = append(warnings, "已启用 vfio enable_unsafe_noiommu_mode（无 IOMMU 兼容模式，仅建议实验环境）")
	}
	bound := 0
	for _, d := range st.Devices {
		if d.BoundVFIO {
			bound++
		}
		if d.IsVirtio && len(d.Addrs) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s(%s) 带业务 IP，绑到 DPDK 后该地址会立刻不可用", d.PCI, d.KernelIf))
		}
	}
	if bound == 0 {
		warnings = append(warnings, "还没有 PCI 口绑到 vfio-pci；启动 DPDK 前请先绑定采集口")
	}
	st.Blocking = uniqueStrings(blocking)
	st.Warnings = uniqueStrings(warnings)
	st.Ready = len(st.Blocking) == 0 && bound > 0
	return st
}

func detectImageDPDK() bool {
	img := global.GVA_CONFIG.Suricata.Image
	if img == "" {
		return false
	}
	out, err := exec.Command("docker", "run", "--rm", "--entrypoint", "suricata", img, "--build-info").CombinedOutput()
	if err != nil {
		// fall back: jasonish images are known to ship DPDK
		return strings.Contains(strings.ToLower(img), "jasonish/suricata")
	}
	s := string(out)
	return strings.Contains(s, "DPDK support:                            yes") ||
		strings.Contains(s, "DPDK support: yes") ||
		(strings.Contains(s, "DPDK") && strings.Contains(s, "yes") && strings.Contains(s, "AF_PACKET"))
}

func readHugepages() suricataModel.HugepageInfo {
	info := suricataModel.HugepageInfo{MountPath: "/dev/hugepages"}
	if st, err := os.Stat("/dev/hugepages"); err == nil && st.IsDir() {
		info.Mounted = true
	}
	f, err := os.Open("/proc/meminfo")
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "Hugepagesize:"):
				info.SizeKB = atoiField(line)
			case strings.HasPrefix(line, "HugePages_Total:"):
				info.Total = atoiField(line)
			case strings.HasPrefix(line, "HugePages_Free:"):
				info.Free = atoiField(line)
			}
		}
	}
	info.Total2M = readSysInt("/sys/kernel/mm/hugepages/hugepages-2048kB/nr_hugepages")
	info.Free2M = readSysInt("/sys/kernel/mm/hugepages/hugepages-2048kB/free_hugepages")
	info.Total1G = readSysInt("/sys/kernel/mm/hugepages/hugepages-1048576kB/nr_hugepages")
	info.Free1G = readSysInt("/sys/kernel/mm/hugepages/hugepages-1048576kB/free_hugepages")
	return info
}

func readIOMMU() suricataModel.IOMMUInfo {
	cmdline, _ := os.ReadFile("/proc/cmdline")
	cmd := string(cmdline)
	vendor := detectIOMMUVendor()
	enabled := strings.Contains(cmd, "intel_iommu=on") ||
		strings.Contains(cmd, "amd_iommu=on") ||
		strings.Contains(cmd, "iommu=pt")
	groups := 0
	if entries, err := os.ReadDir("/sys/kernel/iommu_groups"); err == nil {
		groups = len(entries)
	}
	unsafe := false
	if b, err := os.ReadFile("/sys/module/vfio/parameters/enable_unsafe_noiommu_mode"); err == nil {
		unsafe = strings.TrimSpace(string(b)) == "Y" || strings.TrimSpace(string(b)) == "1"
	}
	return suricataModel.IOMMUInfo{
		EnabledInCmdline: enabled,
		VendorHint:       vendor,
		GroupCount:       groups,
		UnsafeNoIOMMU:    unsafe,
	}
}

func readVFIO() suricataModel.VFIOInfo {
	info := suricataModel.VFIOInfo{}
	if _, err := os.Stat("/sys/module/vfio"); err == nil {
		info.ModuleLoaded = true
	}
	if _, err := os.Stat("/sys/bus/pci/drivers/vfio-pci"); err == nil {
		info.PCILoaded = true
	}
	if _, err := os.Stat("/dev/vfio/vfio"); err == nil {
		info.DevExists = true
	}
	return info
}

func listPCIDevices() []suricataModel.PCIDevice {
	base := "/sys/bus/pci/devices"
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	ifMap := mapKernelIfaceByPCI()
	var out []suricataModel.PCIDevice
	for _, e := range entries {
		pci := e.Name()
		classPath := filepath.Join(base, pci, "class")
		classB, err := os.ReadFile(classPath)
		if err != nil {
			continue
		}
		class := strings.TrimSpace(string(classB))
		// 0x020000 = Ethernet controller
		if !strings.HasPrefix(class, "0x0200") {
			continue
		}
		vendor := strings.TrimSpace(readFileTrim(filepath.Join(base, pci, "vendor")))
		device := strings.TrimSpace(readFileTrim(filepath.Join(base, pci, "device")))
		driver := ""
		if link, err := os.Readlink(filepath.Join(base, pci, "driver")); err == nil {
			driver = filepath.Base(link)
		}
		group := ""
		if link, err := os.Readlink(filepath.Join(base, pci, "iommu_group")); err == nil {
			group = filepath.Base(link)
		}
		kif := ifMap[pci]
		addrs := []string{}
		note := ""
		if kif != "" {
			addrs = ifaceAddrs(kif)
			if len(addrs) > 0 {
				note = "带 IP，绑 DPDK 后该口内核网络会掉线"
			}
		}
		isVirtio := vendor == "0x1af4" || strings.Contains(driver, "virtio")
		numa := ResolvePCINUMA(pci)
		out = append(out, suricataModel.PCIDevice{
			PCI:      pci,
			Vendor:   vendor,
			Device:   device,
			Driver:   driver,
			KernelIf: kif,
			Addrs:    addrs,
			NUMANode: numa,
			CPUs:     CPUsForNUMA(numa),
			IOMMUGrp: group,
			BoundVFIO: driver == "vfio-pci",
			IsVirtio: isVirtio,
			Note:     note,
		})
	}
	return out
}

func mapKernelIfaceByPCI() map[string]string {
	out := map[string]string{}
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return out
	}
	for _, e := range entries {
		name := e.Name()
		// virtio 口 device 链到 virtioN，需向上找到 PCI BDF
		start := filepath.Join("/sys/class/net", name, "device")
		resolved, err := filepath.EvalSymlinks(start)
		if err != nil {
			continue
		}
		pci := findPCIParent(resolved)
		if pci != "" {
			out[pci] = name
		}
	}
	return out
}

func findPCIParent(path string) string {
	cur := path
	for i := 0; i < 8; i++ {
		base := filepath.Base(cur)
		if pciAddrRe.MatchString(base) {
			return base
		}
		parent := filepath.Dir(cur)
		if parent == cur || parent == "/" {
			break
		}
		cur = parent
	}
	return ""
}

func ifaceAddrs(name string) []string {
	b, err := exec.Command("ip", "-o", "-4", "addr", "show", "dev", name).Output()
	if err != nil {
		return nil
	}
	var addrs []string
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		for i := 0; i+1 < len(fields); i++ {
			if fields[i] == "inet" {
				addrs = append(addrs, fields[i+1])
			}
		}
	}
	return addrs
}

func readGRUBInfo() suricataModel.GRUBInfo {
	info := suricataModel.GRUBInfo{
		GrubFile:      grubFilePath,
		ProposedExtra: proposedGRUBExtra(defaultHugepages, true),
	}
	if b, err := os.ReadFile("/proc/cmdline"); err == nil {
		info.CurrentCmdline = strings.TrimSpace(string(b))
	}
	if b, err := os.ReadFile(grubFilePath); err == nil {
		info.GrubCmdline = extractGRUBCmdline(string(b))
		info.Applied = strings.Contains(string(b), grubMarkerBegin) ||
			(strings.Contains(info.GrubCmdline, "hugepages=") &&
				(strings.Contains(info.GrubCmdline, "intel_iommu=on") || strings.Contains(info.GrubCmdline, "amd_iommu=on")))
	}
	// Needs reboot if grub has hugepages but live meminfo has none, or grub has iommu but cmdline doesn't
	liveHP := readHugepages()
	liveIOMMU := readIOMMU()
	if info.Applied {
		if liveHP.Total2M+liveHP.Total1G == 0 && strings.Contains(info.GrubCmdline, "hugepages=") {
			info.NeedsReboot = true
		}
		if !liveIOMMU.EnabledInCmdline &&
			(strings.Contains(info.GrubCmdline, "intel_iommu=on") || strings.Contains(info.GrubCmdline, "amd_iommu=on")) {
			info.NeedsReboot = true
		}
	}
	return info
}

func proposedGRUBExtra(hugepages2M int, enableIOMMU bool) string {
	if hugepages2M <= 0 {
		hugepages2M = defaultHugepages
	}
	parts := []string{
		fmt.Sprintf("default_hugepagesz=2M hugepagesz=2M hugepages=%d", hugepages2M),
	}
	if enableIOMMU {
		// amd / hygon：amd_iommu；intel 及其它默认 intel_iommu
		vendor := readIOMMU().VendorHint
		if vendor == "amd" || vendor == "hygon" {
			parts = append(parts, "amd_iommu=on iommu=pt")
		} else {
			parts = append(parts, "intel_iommu=on iommu=pt")
		}
	}
	return strings.Join(parts, " ")
}

// detectIOMMUVendor maps CPU vendor string to IOMMU param family.
// Hygon (HygonGenuine) is AMD-compatible for amd_iommu=on.
func detectIOMMUVendor() string {
	b, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "unknown"
	}
	low := strings.ToLower(string(b))
	switch {
	case strings.Contains(low, "genuineintel"):
		return "intel"
	case strings.Contains(low, "authenticamd"):
		return "amd"
	case strings.Contains(low, "hygongenuine"), strings.Contains(low, "hygon"):
		return "hygon"
	default:
		return "unknown"
	}
}

func extractGRUBCmdline(content string) string {
	for _, line := range strings.Split(content, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "GRUB_CMDLINE_LINUX=") {
			return trim
		}
	}
	return ""
}

// AllocateHugepages2M sets runtime 2M hugepage count (no reboot).
func AllocateHugepages2M(count int) error {
	if count < 0 {
		return fmt.Errorf("巨页数量不能为负")
	}
	if count > 0 && count < 256 {
		return fmt.Errorf("建议至少 256 页（512MiB），当前请求 %d", count)
	}
	path := "/sys/kernel/mm/hugepages/hugepages-2048kB/nr_hugepages"
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("系统不支持运行时调整 2M 巨页: %w", err)
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(count)), 0o644); err != nil {
		return fmt.Errorf("写入巨页失败（内存可能不足）: %w", err)
	}
	got := readSysInt(path)
	if count > 0 && got < count/2 {
		return fmt.Errorf("巨页分配不足：请求 %d，实际 %d（检查空闲内存）", count, got)
	}
	return nil
}

// ApplyGRUBDPDK writes DPDK hugepage/IOMMU params into /etc/default/grub and regenerates grub.cfg.
func ApplyGRUBDPDK(req suricataModel.GRUBApplyRequest) (suricataModel.GRUBInfo, error) {
	hugepages := req.Hugepages2M
	if hugepages <= 0 {
		hugepages = defaultHugepages
	}
	enableIOMMU := true // DPDK 场景默认写入 IOMMU 启动参数

	raw, err := os.ReadFile(grubFilePath)
	if err != nil {
		return suricataModel.GRUBInfo{}, fmt.Errorf("读取 %s 失败: %w", grubFilePath, err)
	}
	if _, err := os.Stat(grubBackupPath); err != nil {
		_ = os.WriteFile(grubBackupPath, raw, 0o644)
	}

	extra := proposedGRUBExtra(hugepages, enableIOMMU)
	updated, err := mergeGRUBCmdline(string(raw), extra)
	if err != nil {
		return suricataModel.GRUBInfo{}, err
	}
	tmp := grubFilePath + ".tmp"
	if err := os.WriteFile(tmp, []byte(updated), 0o644); err != nil {
		return suricataModel.GRUBInfo{}, err
	}
	if err := os.Rename(tmp, grubFilePath); err != nil {
		return suricataModel.GRUBInfo{}, err
	}

	cfgOut := "/boot/grub2/grub.cfg"
	if _, err := os.Stat(cfgOut); err != nil {
		cfgOut = "/boot/grub/grub.cfg"
	}
	cmd := exec.Command("grub2-mkconfig", "-o", cfgOut)
	if out, err := cmd.CombinedOutput(); err != nil {
		// try grub-mkconfig
		cmd2 := exec.Command("grub-mkconfig", "-o", cfgOut)
		if out2, err2 := cmd2.CombinedOutput(); err2 != nil {
			return ProbeDPDK().GRUB, fmt.Errorf("grub 已写入但生成配置失败: %v / %v (%s %s)", err, err2, trimTail(string(out), 200), trimTail(string(out2), 200))
		}
	}
	info := readGRUBInfo()
	info.NeedsReboot = true
	info.ProposedExtra = extra
	return info, nil
}

func mergeGRUBCmdline(content, extra string) (string, error) {
	lines := strings.Split(content, "\n")
	idx := -1
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "GRUB_CMDLINE_LINUX=") {
			idx = i
			break
		}
	}
	if idx < 0 {
		return "", fmt.Errorf("未找到 GRUB_CMDLINE_LINUX")
	}
	line := lines[idx]
	// strip previous marker extras from value
	val := line
	if p := strings.Index(val, "="); p >= 0 {
		val = strings.TrimSpace(val[p+1:])
	}
	val = strings.Trim(val, `"'`)
	// remove previously injected tokens
	for _, tok := range []string{
		"default_hugepagesz=2M", "hugepagesz=2M", "hugepagesz=1G", "default_hugepagesz=1G",
		"intel_iommu=on", "amd_iommu=on", "iommu=pt",
	} {
		val = removeCmdToken(val, tok)
	}
	val = regexp.MustCompile(`\bhugepages=\d+\b`).ReplaceAllString(val, "")
	val = collapseSpaces(val)
	val = strings.TrimSpace(val + " " + extra)
	lines[idx] = fmt.Sprintf(`GRUB_CMDLINE_LINUX="%s"`, val)

	// refresh marker comment block
	var cleaned []string
	skip := false
	for _, l := range lines {
		if strings.Contains(l, grubMarkerBegin) {
			skip = true
			continue
		}
		if strings.Contains(l, grubMarkerEnd) {
			skip = false
			continue
		}
		if !skip {
			cleaned = append(cleaned, l)
		}
	}
	marker := []string{
		grubMarkerBegin,
		"# DPDK hugepages/IOMMU managed by suricata-console; reboot required after change",
		"# extra: " + extra,
		grubMarkerEnd,
	}
	cleaned = append(cleaned, marker...)
	out := strings.Join(cleaned, "\n")
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out, nil
}

func removeCmdToken(s, tok string) string {
	return collapseSpaces(strings.ReplaceAll(s, tok, " "))
}

func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// BindPCI binds or unbinds a PCI NIC to/from vfio-pci.
func BindPCI(req suricataModel.PCIBindRequest) error {
	pci := strings.ToLower(strings.TrimSpace(req.PCI))
	if !pciAddrRe.MatchString(pci) {
		return fmt.Errorf("PCI 地址格式应为 0000:00:12.0")
	}
	devPath := filepath.Join("/sys/bus/pci/devices", pci)
	if _, err := os.Stat(devPath); err != nil {
		return fmt.Errorf("找不到 PCI 设备 %s", pci)
	}
	switch req.Action {
	case "bind":
		return bindVFIO(pci, req.AllowUnsafeIOMMU)
	case "unbind":
		return unbindVFIO(pci)
	default:
		return fmt.Errorf("action 只能是 bind 或 unbind")
	}
}

func ensureVFIO(allowUnsafe bool) error {
	_ = exec.Command("modprobe", "vfio").Run()
	_ = exec.Command("modprobe", "vfio-pci").Run()
	iommu := readIOMMU()
	if iommu.GroupCount == 0 && allowUnsafe {
		_ = os.WriteFile("/sys/module/vfio/parameters/enable_unsafe_noiommu_mode", []byte("1"), 0o644)
		// reload may be needed on some kernels; try best-effort
		_ = exec.Command("modprobe", "-r", "vfio-pci").Run()
		_ = exec.Command("modprobe", "vfio-pci").Run()
	}
	if _, err := os.Stat("/sys/bus/pci/drivers/vfio-pci"); err != nil {
		return fmt.Errorf("vfio-pci 未能加载，请检查内核模块")
	}
	return nil
}

func bindVFIO(pci string, allowUnsafe bool) error {
	if err := ensureVFIO(allowUnsafe); err != nil {
		return err
	}
	devPath := filepath.Join("/sys/bus/pci/devices", pci)
	driverLink := filepath.Join(devPath, "driver")
	if link, err := os.Readlink(driverLink); err == nil {
		cur := filepath.Base(link)
		if cur == "vfio-pci" {
			return nil
		}
		unbind := filepath.Join(driverLink, "unbind")
		if err := os.WriteFile(unbind, []byte(pci), 0o644); err != nil {
			return fmt.Errorf("从 %s 解绑失败: %w", cur, err)
		}
	}
	vendor := strings.TrimPrefix(strings.TrimSpace(readFileTrim(filepath.Join(devPath, "vendor"))), "0x")
	device := strings.TrimPrefix(strings.TrimSpace(readFileTrim(filepath.Join(devPath, "device"))), "0x")
	newID := filepath.Join("/sys/bus/pci/drivers/vfio-pci", "new_id")
	_ = os.WriteFile(newID, []byte(vendor+" "+device), 0o644)
	bindPath := filepath.Join("/sys/bus/pci/drivers/vfio-pci", "bind")
	if err := os.WriteFile(bindPath, []byte(pci), 0o644); err != nil {
		// some kernels auto-bind after new_id
		if link, err2 := os.Readlink(driverLink); err2 != nil || filepath.Base(link) != "vfio-pci" {
			iommu := readIOMMU()
			if iommu.GroupCount == 0 && !allowUnsafe {
				return fmt.Errorf("绑卡失败且主机无 IOMMU：请勾选「允许 unsafe-noiommu」后重试，或先写 GRUB 开 IOMMU 并重启。原始错误: %v", err)
			}
			return fmt.Errorf("绑定 vfio-pci 失败: %w", err)
		}
	}
	return nil
}

func unbindVFIO(pci string) error {
	devPath := filepath.Join("/sys/bus/pci/devices", pci)
	driverLink := filepath.Join(devPath, "driver")
	link, err := os.Readlink(driverLink)
	if err != nil {
		return nil
	}
	if filepath.Base(link) != "vfio-pci" {
		return fmt.Errorf("当前驱动是 %s，不是 vfio-pci", filepath.Base(link))
	}
	unbind := filepath.Join(driverLink, "unbind")
	if err := os.WriteFile(unbind, []byte(pci), 0o644); err != nil {
		return err
	}
	// try restore virtio-pci / igb / ixgbe etc via driver_override clear + drivers_probe
	_ = os.WriteFile(filepath.Join(devPath, "driver_override"), []byte("\n"), 0o644)
	_ = os.WriteFile("/sys/bus/pci/drivers_probe", []byte(pci), 0o644)
	return nil
}

// ValidPCI reports whether s looks like a PCI BDF.
func ValidPCI(s string) bool {
	return pciAddrRe.MatchString(strings.TrimSpace(s))
}

// writeDPDKOverlay rewrites the dpdk: section for Suricata.
func writeDPDKOverlay(capturePCI, blockPCI, mode string, workerThreads int) error {
	if !ValidPCI(capturePCI) {
		return fmt.Errorf("DPDK 采集口需为 PCI 地址，例如 0000:00:12.0")
	}
	if workerThreads <= 0 {
		workerThreads = 4
	}
	copyMode := "none"
	copyIface := "none"
	if mode == "ips" {
		if !ValidPCI(blockPCI) {
			return fmt.Errorf("DPDK IPS 需要阻断口 PCI 地址")
		}
		if strings.EqualFold(blockPCI, capturePCI) {
			return fmt.Errorf("阻断口不能和采集口相同")
		}
		copyMode = "ips"
		copyIface = blockPCI
	}

	var b strings.Builder
	b.WriteString("dpdk:\n")
	b.WriteString("  # managed by suricata-console\n")
	b.WriteString("  eal-params:\n")
	b.WriteString("    proc-type: primary\n")
	b.WriteString("  interfaces:\n")
	writeDPDKIface(&b, capturePCI, workerThreads, copyMode, copyIface)
	if mode == "ips" {
		writeDPDKIface(&b, blockPCI, workerThreads, copyMode, capturePCI)
	}
	b.WriteString("    - interface: default\n")
	b.WriteString("      threads: auto\n")
	b.WriteString("      promisc: true\n")
	b.WriteString("      multicast: true\n")
	b.WriteString("      checksum-checks: false\n")
	b.WriteString("      checksum-checks-offload: true\n")
	b.WriteString("      mtu: 1500\n")
	b.WriteString("      mempool-size: 65535\n")
	b.WriteString("      mempool-cache-size: 257\n")
	b.WriteString("      rx-descriptors: 1024\n")
	b.WriteString("      tx-descriptors: 1024\n")
	b.WriteString("      copy-mode: none\n")
	b.WriteString("      copy-iface: none\n")

	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, suricataYAMLName)
	return replaceYAMLTopKey(path, "dpdk", b.String())
}

func writeDPDKIface(b *strings.Builder, pci string, threads int, copyMode, copyIface string) {
	b.WriteString("    - interface: " + pci + "\n")
	b.WriteString(fmt.Sprintf("      threads: %d\n", threads))
	b.WriteString("      promisc: true\n")
	b.WriteString("      multicast: true\n")
	b.WriteString("      checksum-checks: false\n")
	b.WriteString("      checksum-checks-offload: true\n")
	b.WriteString("      mtu: 1500\n")
	b.WriteString("      mempool-size: 65535\n")
	b.WriteString("      mempool-cache-size: 257\n")
	b.WriteString("      rx-descriptors: 1024\n")
	b.WriteString("      tx-descriptors: 1024\n")
	b.WriteString("      copy-mode: " + copyMode + "\n")
	b.WriteString("      copy-iface: " + copyIface + "\n")
}

// disableAFPacketOverlay blanks af-packet to avoid conflicting with --dpdk.
func disableAFPacketOverlay() error {
	block := "af-packet:\n  # disabled by suricata-console while using DPDK\n  - interface: default\n"
	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, suricataYAMLName)
	return replaceYAMLTopKey(path, "af-packet", block)
}

func dpdkDockerArgs(capturePCI, blockPCI string) []string {
	args := []string{
		"--privileged",
		"--ulimit", "memlock=-1:-1",
		"-v", "/dev/hugepages:/dev/hugepages",
		"-v", "/sys/bus/pci:/sys/bus/pci",
		"-v", "/sys/kernel/mm/hugepages:/sys/kernel/mm/hugepages",
	}
	if _, err := os.Stat("/dev/vfio/vfio"); err == nil {
		args = append(args, "--device", "/dev/vfio/vfio")
	}
	seen := map[string]bool{}
	for _, pci := range []string{capturePCI, blockPCI} {
		if pci == "" {
			continue
		}
		groupLink := filepath.Join("/sys/bus/pci/devices", pci, "iommu_group")
		if link, err := os.Readlink(groupLink); err == nil {
			g := filepath.Base(link)
			dev := "/dev/vfio/" + g
			if !seen[dev] {
				if _, err := os.Stat(dev); err == nil {
					args = append(args, "--device", dev)
					seen[dev] = true
				}
			}
		}
	}
	return args
}

func atoiField(line string) int {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return 0
	}
	n, _ := strconv.Atoi(fields[1])
	return n
}

func readSysInt(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func readFileTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

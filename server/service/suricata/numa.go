package suricata

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

// HostNUMANodes lists NUMA nodes and their CPU membership.
func HostNUMANodes() []suricataModel.NUMANodeInfo {
	entries, err := os.ReadDir("/sys/devices/system/node")
	if err != nil {
		return fallbackSingleNode()
	}
	var out []suricataModel.NUMANodeInfo
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "node") || name == "node" {
			continue
		}
		id, err := strconv.Atoi(strings.TrimPrefix(name, "node"))
		if err != nil {
			continue
		}
		cpus := parseCPUList(strings.TrimSpace(readFileTrim(filepath.Join("/sys/devices/system/node", name, "cpulist"))))
		if len(cpus) == 0 {
			continue
		}
		mem := ""
		if b, err := os.ReadFile(filepath.Join("/sys/devices/system/node", name, "meminfo")); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.Contains(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 4 {
						kb, _ := strconv.ParseInt(fields[3], 10, 64)
						mem = fmt.Sprintf("%.1f GiB", float64(kb)/1024/1024)
					}
					break
				}
			}
		}
		out = append(out, suricataModel.NUMANodeInfo{ID: id, CPUs: cpus, MemTotal: mem})
	}
	if len(out) == 0 {
		return fallbackSingleNode()
	}
	return out
}

func fallbackSingleNode() []suricataModel.NUMANodeInfo {
	list := readOnlineCPUs()
	if len(list) == 0 {
		n := 1
		list = []int{0}
		_ = n
	}
	return []suricataModel.NUMANodeInfo{{ID: 0, CPUs: list}}
}

// CPUsForNUMA returns CPUs belonging to a NUMA node.
// numa < 0 is treated as node 0 (common for virtio / no-NUMA reporting).
func CPUsForNUMA(numa int) []int {
	nodes := HostNUMANodes()
	if numa < 0 {
		numa = 0
	}
	for _, n := range nodes {
		if n.ID == numa {
			return append([]int{}, n.CPUs...)
		}
	}
	if len(nodes) == 1 {
		return append([]int{}, nodes[0].CPUs...)
	}
	return readOnlineCPUs()
}

// ResolveIfacePCI finds the PCI BDF for a kernel interface name.
func ResolveIfacePCI(name string) string {
	start := filepath.Join("/sys/class/net", name, "device")
	resolved, err := filepath.EvalSymlinks(start)
	if err != nil {
		return ""
	}
	return findPCIParent(resolved)
}

// ResolveIfaceNUMA returns NUMA node for a kernel iface (-1 if unknown).
func ResolveIfaceNUMA(name string) int {
	pci := ResolveIfacePCI(name)
	if pci != "" {
		return ResolvePCINUMA(pci)
	}
	// try direct device numa_node
	return readNUMAFile(filepath.Join("/sys/class/net", name, "device", "numa_node"))
}

// ResolvePCINUMA returns NUMA node for a PCI device (-1 if unknown).
func ResolvePCINUMA(pci string) int {
	return readNUMAFile(filepath.Join("/sys/bus/pci/devices", pci, "numa_node"))
}

func readNUMAFile(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return -1
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return -1
	}
	return n
}

// EffectiveNUMA normalizes -1 to 0 for single-socket / virtio hosts.
func EffectiveNUMA(numa int) int {
	if numa < 0 {
		return 0
	}
	return numa
}

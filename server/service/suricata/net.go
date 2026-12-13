package suricata

import (
	"bufio"
	"bytes"
	"net"
	"os/exec"
	"regexp"
	"strings"

	suricataModel "github.com/niezhicheng/suricata-console/server/model/suricata"
)

var ifaceNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,14}$`)
var cidrRe = regexp.MustCompile(`^(?:(?:25[0-5]|2[0-4]\d|1?\d?\d)\.){3}(?:25[0-5]|2[0-4]\d|1?\d?\d)/(?:[0-9]|[12]\d|3[0-2])$`)

// ValidIface reports whether name looks like a Linux interface.
func ValidIface(name string) bool {
	return ifaceNameRe.MatchString(name)
}

// ValidCIDR reports whether value is an IPv4 CIDR.
func ValidCIDR(v string) bool {
	return cidrRe.MatchString(v)
}

// ListInterfaces returns non-virtual NICs for capture selection.
func ListInterfaces() ([]suricataModel.Interface, error) {
	cmd := exec.Command("ip", "-o", "-4", "addr", "show")
	out, err := cmd.Output()
	if err != nil {
		// fallback: bare link list
		return listLinksOnly()
	}
	addrs := map[string][]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 4 {
			continue
		}
		name := strings.TrimSuffix(fields[1], ":")
		cidr := fields[3]
		addrs[name] = append(addrs[name], cidr)
	}

	linkOut, err := exec.Command("ip", "-o", "link", "show").Output()
	if err != nil {
		return nil, err
	}
	var list []suricataModel.Interface
	sc = bufio.NewScanner(bytes.NewReader(linkOut))
	for sc.Scan() {
		line := sc.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimSuffix(fields[1], ":")
		if !ValidIface(name) || skipIface(name) {
			continue
		}
		state := "UNKNOWN"
		if strings.Contains(line, "state UP") {
			state = "UP"
		} else if strings.Contains(line, "state DOWN") {
			state = "DOWN"
		}
		pci := ResolveIfacePCI(name)
		numa := ResolveIfaceNUMA(name)
		item := suricataModel.Interface{
			Name:     name,
			State:    state,
			Addrs:    addrs[name],
			PCI:      pci,
			NUMANode: numa,
			CPUs:     CPUsForNUMA(numa),
		}
		if len(item.Addrs) > 0 {
			item.Reason = "已有 IP，适合管理；镜像口建议用不配 IP 的网卡"
		}
		list = append(list, item)
	}
	return list, nil
}

func listLinksOnly() ([]suricataModel.Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var list []suricataModel.Interface
	for _, iface := range ifaces {
		if !ValidIface(iface.Name) || skipIface(iface.Name) {
			continue
		}
		state := "DOWN"
		if iface.Flags&net.FlagUp != 0 {
			state = "UP"
		}
		var addrs []string
		as, _ := iface.Addrs()
		for _, a := range as {
			addrs = append(addrs, a.String())
		}
		pci := ResolveIfacePCI(iface.Name)
		numa := ResolveIfaceNUMA(iface.Name)
		list = append(list, suricataModel.Interface{
			Name:     iface.Name,
			State:    state,
			Addrs:    addrs,
			PCI:      pci,
			NUMANode: numa,
			CPUs:     CPUsForNUMA(numa),
		})
	}
	return list, nil
}

func skipIface(name string) bool {
	if name == "lo" || name == "docker0" {
		return true
	}
	prefixes := []string{"veth", "br-", "cni", "flannel", "tunl", "virbr", "dummy", "fwbr", "fwpr", "fwln", "tap"}
	for _, p := range prefixes {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// DefaultIface picks a reasonable capture interface.
func DefaultIface(list []suricataModel.Interface) string {
	for _, item := range list {
		if item.Name == "eth0" && item.State == "UP" {
			return item.Name
		}
	}
	for _, item := range list {
		if item.State == "UP" {
			return item.Name
		}
	}
	if len(list) > 0 {
		return list[0].Name
	}
	return ""
}

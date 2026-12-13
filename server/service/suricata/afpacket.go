package suricata

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/niezhicheng/suricata-console/server/global"
)

// writeAFPacketOverlay patches af-packet section for capture / optional IPS block iface.
func writeAFPacketOverlay(capture, block, mode string) error {
	path := filepath.Join(global.GVA_CONFIG.Suricata.LibDir, suricataYAMLName)
	var b strings.Builder
	b.WriteString("af-packet:\n")
	b.WriteString("  # managed by suricata-console\n")
	b.WriteString("  - interface: " + capture + "\n")
	b.WriteString("    threads: auto\n")
	b.WriteString("    cluster-id: 99\n")
	b.WriteString("    cluster-type: cluster_flow\n")
	b.WriteString("    defrag: yes\n")
	b.WriteString("    use-mmap: yes\n")
	b.WriteString("    tpacket-v3: yes\n")
	if mode == "ips" {
		if block == "" {
			return fmt.Errorf("IPS 模式需要设置阻断口")
		}
		if block == capture {
			return fmt.Errorf("阻断口不能和采集口相同")
		}
		b.WriteString("  - interface: " + block + "\n")
		b.WriteString("    threads: auto\n")
		b.WriteString("    cluster-id: 98\n")
		b.WriteString("    cluster-type: cluster_flow\n")
		b.WriteString("    defrag: yes\n")
		b.WriteString("    use-mmap: yes\n")
		b.WriteString("    tpacket-v3: yes\n")
		b.WriteString("    copy-mode: ips\n")
		b.WriteString("    copy-iface: " + capture + "\n")
	}
	return replaceYAMLTopKey(path, "af-packet", b.String())
}

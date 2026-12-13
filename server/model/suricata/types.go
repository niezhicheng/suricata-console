package suricata

// Interface is a host NIC that can be used for capture.
type Interface struct {
	Name     string   `json:"name"`
	State    string   `json:"state"`
	Addrs    []string `json:"addrs"`
	PCI      string   `json:"pci,omitempty"`
	NUMANode int      `json:"numa_node"` // -1 = unknown / single-socket fallback to 0
	CPUs     []int    `json:"cpus,omitempty"`
	Skip     bool     `json:"skip,omitempty"`
	Reason   string   `json:"reason,omitempty"`
}

// AffinityConfig maps Suricata threading CPU sets.
// management: 管理线程（flow manager / unix socket 等）
// receive: 收包/采集相关线程
// worker: 检测工作线程（detect），通常占多数核
type AffinityConfig struct {
	Enabled    bool  `json:"enabled"`
	Management []int `json:"management"`
	Receive    []int `json:"receive"`
	Worker     []int `json:"worker"`
}

// NUMANodeInfo is one NUMA node with its CPU set.
type NUMANodeInfo struct {
	ID       int    `json:"id"`
	CPUs     []int  `json:"cpus"`
	MemTotal string `json:"mem_total,omitempty"`
}

// HostCPU describes host processor layout for UI selection.
type HostCPU struct {
	Count     int            `json:"count"`
	List      []int          `json:"list"`
	NUMANodes []NUMANodeInfo `json:"numa_nodes,omitempty"`
}

// Status is the live Suricata instance snapshot for the console.
type Status struct {
	Phase         string         `json:"phase"`
	Step          string         `json:"step"`
	Error         string         `json:"error,omitempty"`
	Iface         string         `json:"iface"` // 兼容旧字段=采集口
	CaptureIface  string         `json:"capture_iface"`
	BlockIface    string         `json:"block_iface,omitempty"`
	HomeNet       string         `json:"home_net"`
	Mode          string         `json:"mode"`            // ids | ips
	CaptureMethod string         `json:"capture_method"`  // af-packet | dpdk
	Container     string         `json:"container"`
	RulesNote     string         `json:"rules,omitempty"`
	Interfaces    []Interface    `json:"interfaces"`
	LogTail       string         `json:"log_tail,omitempty"`
	CPU           HostCPU        `json:"cpu"`
	Affinity      AffinityConfig `json:"affinity"`
	DPDK          DPDKStatus     `json:"dpdk"`
}

// DPDKStatus is host + image readiness for Suricata DPDK capture.
type DPDKStatus struct {
	ImageSupport   bool           `json:"image_support"`
	Hugepages      HugepageInfo   `json:"hugepages"`
	IOMMU          IOMMUInfo      `json:"iommu"`
	VFIO           VFIOInfo       `json:"vfio"`
	Devices        []PCIDevice    `json:"devices"`
	GRUB           GRUBInfo       `json:"grub"`
	Ready          bool           `json:"ready"`
	Blocking       []string       `json:"blocking,omitempty"`
	Warnings       []string       `json:"warnings,omitempty"`
	RebootRequired bool           `json:"reboot_required"`
}

// HugepageInfo summarizes hugepage allocation.
type HugepageInfo struct {
	SizeKB    int   `json:"size_kb"`
	Total     int   `json:"total"`
	Free      int   `json:"free"`
	Total2M   int   `json:"total_2m"`
	Free2M    int   `json:"free_2m"`
	Total1G   int   `json:"total_1g"`
	Free1G    int   `json:"free_1g"`
	Mounted   bool  `json:"mounted"`
	MountPath string `json:"mount_path,omitempty"`
}

// IOMMUInfo describes IOMMU / vfio group readiness.
type IOMMUInfo struct {
	EnabledInCmdline bool   `json:"enabled_in_cmdline"`
	VendorHint       string `json:"vendor_hint"` // intel | amd | unknown
	GroupCount       int    `json:"group_count"`
	UnsafeNoIOMMU    bool   `json:"unsafe_noiommu"`
}

// VFIOInfo is kernel module status.
type VFIOInfo struct {
	ModuleLoaded bool `json:"module_loaded"`
	PCILoaded    bool `json:"pci_loaded"`
	DevExists    bool `json:"dev_exists"`
}

// PCIDevice is a PCI network function for DPDK bind.
type PCIDevice struct {
	PCI      string   `json:"pci"`
	Vendor   string   `json:"vendor"`
	Device   string   `json:"device"`
	Driver   string   `json:"driver"`
	KernelIf string   `json:"kernel_if,omitempty"`
	Addrs    []string `json:"addrs,omitempty"`
	NUMANode int      `json:"numa_node"`
	CPUs     []int    `json:"cpus,omitempty"`
	IOMMUGrp string   `json:"iommu_group,omitempty"`
	BoundVFIO bool     `json:"bound_vfio"`
	IsVirtio bool     `json:"is_virtio"`
	Note     string   `json:"note,omitempty"`
}

// GRUBInfo is current / proposed kernel cmdline for DPDK.
type GRUBInfo struct {
	CurrentCmdline string `json:"current_cmdline"`
	GrubFile       string `json:"grub_file"`
	GrubCmdline    string `json:"grub_cmdline"`
	ProposedExtra  string `json:"proposed_extra"`
	Applied        bool   `json:"applied"`
	NeedsReboot    bool   `json:"needs_reboot"`
}

// Alert is a normalized eve.json alert record.
type Alert struct {
	ID        string `json:"id"`
	Time      string `json:"time"`
	Src       string `json:"src"`
	Sport     any    `json:"sport,omitempty"`
	Dst       string `json:"dst"`
	Dport     any    `json:"dport,omitempty"`
	Proto     string `json:"proto"`
	Signature string `json:"signature"`
	SID       int    `json:"sid,omitempty"`
	Severity  int    `json:"severity"`
	Category  string `json:"category"`
	Action    string `json:"action,omitempty"` // triage: open|fp|handled|blocked
	Note      string `json:"note,omitempty"`
}

// RuleSummary is a compact view of loaded detection rules.
type RuleSummary struct {
	File      string `json:"file"`
	SizeBytes int64  `json:"size_bytes"`
	UpdatedAt string `json:"updated_at,omitempty"`
	CountHint string `json:"count_hint,omitempty"`
}

// TrafficPoint is a coarse traffic/alert counter for charts.
type TrafficPoint struct {
	Time   string `json:"time"`
	Alerts int    `json:"alerts"`
}

// TopSignature is a ranked alert signature.
type TopSignature struct {
	SID       int    `json:"sid"`
	Signature string `json:"signature"`
	Count     int    `json:"count"`
}

// OverviewStats is the console dashboard snapshot.
type OverviewStats struct {
	Phase      string         `json:"phase"`
	Container  string         `json:"container"`
	Mode       string         `json:"mode"`
	Total      int            `json:"total"`
	Open       int            `json:"open"`
	FP         int            `json:"fp"`
	Handled    int            `json:"handled"`
	High       int            `json:"high"`
	Medium     int            `json:"medium"`
	Low        int            `json:"low"`
	Timeline   []TrafficPoint `json:"timeline"`
	TopRules   []TopSignature `json:"top_rules"`
	RulesNote  string         `json:"rules,omitempty"`
	Iface      string         `json:"iface,omitempty"`
	HomeNet    string         `json:"home_net,omitempty"`
}

// RuleItem is one parsed detection rule.
type RuleItem struct {
	SID      int    `json:"sid"`
	Msg      string `json:"msg"`
	Classtype string `json:"classtype,omitempty"`
	Action   string `json:"action"`
	Enabled  bool   `json:"enabled"`
	Raw      string `json:"raw,omitempty"`
}

// RuleListResult is a paged rule list.
type RuleListResult struct {
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"page_size"`
	Disabled int        `json:"disabled"`
	Items    []RuleItem `json:"items"`
}

// RuleToggleRequest enables or disables one SID.
type RuleToggleRequest struct {
	SID     int  `json:"sid"`
	Enabled bool `json:"enabled"`
}

// LogsResult is a text log tail.
type LogsResult struct {
	Source string `json:"source"`
	Text   string `json:"text"`
}

// StartRequest starts or reconfigures the engine.
type StartRequest struct {
	Iface         string          `json:"iface"` // legacy alias of capture_iface
	CaptureIface  string          `json:"capture_iface"`
	BlockIface    string          `json:"block_iface"`
	HomeNet       string          `json:"home_net"`
	Mode          string          `json:"mode"`            // ids | ips
	CaptureMethod string          `json:"capture_method"`  // af-packet | dpdk
	Affinity      *AffinityConfig `json:"affinity,omitempty"`
}

// HugepageRequest allocates runtime 2M hugepages (no reboot).
type HugepageRequest struct {
	Count2M int `json:"count_2m"` // e.g. 1024 => 2GiB
}

// GRUBApplyRequest writes DPDK-related GRUB cmdline extras.
type GRUBApplyRequest struct {
	Hugepages2M int  `json:"hugepages_2m"` // default 1024
	EnableIOMMU bool `json:"enable_iommu"`  // default true
}

// PCIBindRequest binds or unbinds a PCI NIC for DPDK.
type PCIBindRequest struct {
	PCI            string `json:"pci"`
	Action         string `json:"action"` // bind | unbind
	AllowUnsafeIOMMU bool `json:"allow_unsafe_iommu"`
}

// RuleImportRequest imports a ruleset by content.
type RuleImportRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// RuleImportURLRequest imports a ruleset from HTTP(S) URL.
type RuleImportURLRequest struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// ImportedRuleFile is one dynamically imported rules file.
type ImportedRuleFile struct {
	Name      string `json:"name"`
	SizeBytes int64  `json:"size_bytes"`
	UpdatedAt string `json:"updated_at"`
	Lines     int    `json:"lines"`
}

// TriageRequest updates analyst judgment on an alert.
type TriageRequest struct {
	ID     string `json:"id"`
	Action string `json:"action"` // open|fp|handled
	Note   string `json:"note"`
}

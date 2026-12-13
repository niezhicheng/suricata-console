package initialize

import (
	"github.com/niezhicheng/suricata-console/server/global"
	"github.com/niezhicheng/suricata-console/server/service/suricata"
)

func Suricata() {
	if err := suricata.InitEngine(global.GVA_CONFIG.Suricata.DataDir); err != nil {
		global.GVA_LOG.Sugar().Fatalf("init suricata service failed: %v", err)
	}
}

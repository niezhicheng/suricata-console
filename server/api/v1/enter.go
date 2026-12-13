package v1

import (
	"github.com/niezhicheng/suricata-console/server/api/v1/suricata"
	"github.com/niezhicheng/suricata-console/server/api/v1/system"
)

var ApiGroupApp = new(ApiGroup)

type ApiGroup struct {
	SystemApiGroup   system.ApiGroup
	SuricataApiGroup suricata.ApiGroup
}

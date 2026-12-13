package router

import (
	"github.com/niezhicheng/suricata-console/server/router/suricata"
	"github.com/niezhicheng/suricata-console/server/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System   system.RouterGroup
	Suricata suricata.RouterGroup
}

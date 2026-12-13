package service

import "github.com/niezhicheng/suricata-console/server/service/suricata"

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SuricataServiceGroup suricata.ServiceGroup
}

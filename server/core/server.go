package core

import (
	"fmt"
	"net/http"
	"time"

	"github.com/niezhicheng/suricata-console/server/global"
	"github.com/niezhicheng/suricata-console/server/initialize"
)

func RunServer() {
	initialize.Zap()
	initialize.Viper("config.yaml")
	initialize.Suricata()
	Router := initialize.Routers()

	address := fmt.Sprintf(":%d", global.GVA_CONFIG.System.Addr)
	s := &http.Server{
		Addr:           address,
		Handler:        Router,
		ReadTimeout:    20 * time.Second,
		WriteTimeout:   20 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	global.GVA_LOG.Sugar().Infof("suricata-console listening on %s", address)
	global.GVA_LOG.Sugar().Fatal(s.ListenAndServe())
}

package initialize

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/niezhicheng/suricata-console/server/global"
	"github.com/spf13/viper"
)

func Viper(path string) *viper.Viper {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("读取配置失败: %w", err))
	}
	if err := v.Unmarshal(&global.GVA_CONFIG); err != nil {
		panic(fmt.Errorf("解析配置失败: %w", err))
	}
	applyEnvOverrides()
	global.GVA_VP = v
	return v
}

func applyEnvOverrides() {
	cfg := &global.GVA_CONFIG
	if v := os.Getenv("LISTEN"); v != "" {
		v = strings.TrimPrefix(v, ":")
		if n, err := strconv.Atoi(v); err == nil {
			cfg.System.Addr = n
		}
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		cfg.Suricata.DataDir = v
	}
	if v := os.Getenv("SURICATA_LIB_DIR"); v != "" {
		cfg.Suricata.LibDir = v
	}
	if v := os.Getenv("SURICATA_LOG_DIR"); v != "" {
		cfg.Suricata.LogDir = v
	}
	if v := os.Getenv("SURICATA_IMAGE"); v != "" {
		cfg.Suricata.Image = v
	}
	if v := os.Getenv("SURICATA_CONTAINER"); v != "" {
		cfg.Suricata.Container = v
	}
	if v := os.Getenv("WEB_DIR"); v != "" {
		cfg.System.WebDir = v
	}
}

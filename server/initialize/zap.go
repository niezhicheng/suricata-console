package initialize

import (
	"os"

	"github.com/niezhicheng/suricata-console/server/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func Zap() *zap.Logger {
	cfg := zap.NewDevelopmentConfig()
	cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	logger, err := cfg.Build()
	if err != nil {
		os.Stderr.WriteString("zap init failed: " + err.Error() + "\n")
		logger = zap.NewExample()
	}
	global.GVA_LOG = logger
	return logger
}

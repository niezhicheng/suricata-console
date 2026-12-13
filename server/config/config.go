package config

type Server struct {
	System   System   `mapstructure:"system" json:"system" yaml:"system"`
	Suricata Suricata `mapstructure:"suricata" json:"suricata" yaml:"suricata"`
	Zap      Zap      `mapstructure:"zap" json:"zap" yaml:"zap"`
}

type System struct {
	Env          string `mapstructure:"env" json:"env" yaml:"env"`
	Addr         int    `mapstructure:"addr" json:"addr" yaml:"addr"`
	RouterPrefix string `mapstructure:"router-prefix" json:"router-prefix" yaml:"router-prefix"`
	WebDir       string `mapstructure:"web-dir" json:"web-dir" yaml:"web-dir"`
}

type Suricata struct {
	LibDir    string `mapstructure:"lib-dir" json:"lib-dir" yaml:"lib-dir"`
	LogDir    string `mapstructure:"log-dir" json:"log-dir" yaml:"log-dir"`
	Image     string `mapstructure:"image" json:"image" yaml:"image"`
	Container string `mapstructure:"container" json:"container" yaml:"container"`
	DataDir   string `mapstructure:"data-dir" json:"data-dir" yaml:"data-dir"`
}

type Zap struct {
	Level         string `mapstructure:"level" json:"level" yaml:"level"`
	Format        string `mapstructure:"format" json:"format" yaml:"format"`
	Prefix        string `mapstructure:"prefix" json:"prefix" yaml:"prefix"`
	Director      string `mapstructure:"director" json:"director" yaml:"director"`
	ShowLine      bool   `mapstructure:"show-line" json:"show-line" yaml:"show-line"`
	LogInConsole  bool   `mapstructure:"log-in-console" json:"log-in-console" yaml:"log-in-console"`
}

package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Simulator SimulatorConfig `yaml:"simulator"`
}

type ServerConfig struct {
	Port        int    `yaml:"port"`
	MetricsPath string `yaml:"metricsPath"`
}

type SimulatorConfig struct {
	NPUCount       int      `yaml:"npuCount"`
	ModelName      string   `yaml:"modelName"`
	UpdateInterval string   `yaml:"updateInterval"`
	ContainerNames []string `yaml:"containerNames"`
	Namespace      string   `yaml:"namespace"`
}

func LoadConfig(path string) (*Config, error) {
	buf, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	err = yaml.Unmarshal(buf, cfg)
	if err != nil {
		return nil, err
	}

	// 设置默认值
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 9401
	}
	if cfg.Server.MetricsPath == "" {
		cfg.Server.MetricsPath = "/metrics"
	}
	if cfg.Simulator.NPUCount == 0 {
		cfg.Simulator.NPUCount = 1
	}
	if cfg.Simulator.UpdateInterval == "" {
		cfg.Simulator.UpdateInterval = "5s"
	}

	return cfg, nil
}

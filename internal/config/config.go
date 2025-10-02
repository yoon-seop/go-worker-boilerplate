package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type WorkerConfig struct {
	Size int `yaml:"size"`
}

type ServerConfig struct {
	HTTPAddr string `yaml:"http_addr"`
}

type RedisConfig struct {
	Addr            string `yaml:"addr"`
	Password        string `yaml:"password"`
	DB              int    `yaml:"db"`
	ListKey         string `yaml:"list_key"`
	BRPopTimeoutSec int    `yaml:"brpop_timeout_sec"`
}

type QueueConfig struct {
	Driver string      `yaml:"driver"`
	Redis  RedisConfig `yaml:"redis"`
}

type Config struct {
	Env    string       `json:"env"`
	Worker WorkerConfig `yaml:"worker"`
	Server ServerConfig `yaml:"server"`
	Queue  QueueConfig  `yaml:"queue"`
}

func LoadConfig() (Config, error) {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	file := fmt.Sprintf("configs/config.%s.yaml", env)

	data, err := os.ReadFile(file)
	if err != nil {
		return Config{}, fmt.Errorf("cannot read config file %s: %w", file, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("cannot unmarshal yaml: %w", err)
	}

	cfg.Env = env
	return cfg, nil
}

package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Env      string        `yaml:"env"`
	Server   ServerConfig  `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig   `yaml:"redis"`
	Crypto   CryptoConfig  `yaml:"crypto"`
	Session  SessionConfig `yaml:"session"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
}

type DatabaseConfig struct {
	Path string `yaml:"path"`
}

type RedisConfig struct {
	Addr string `yaml:"addr"`
	DB   int    `yaml:"db"`
}

type CryptoConfig struct {
	AESKey string `yaml:"aes_key"`
}

type SessionConfig struct {
	CookieName string `yaml:"cookie_name"`
	TTLSeconds int    `yaml:"ttl_seconds"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) IsDebug() bool {
	return c.Env == "debug"
}

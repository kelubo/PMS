// Package config 定义 PMS 各组件共享的配置结构。
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 全局配置，对应 configs/config.yaml（该文件不入库）。
type Config struct {
	Server ServerConfig `yaml:"server"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	Auth   AuthConfig   `yaml:"auth"`
}

// ServerConfig HTTP API 参数。前端由 Nginx 托管，/pms/api 反向代理到该服务。
type ServerConfig struct {
	Listen string `yaml:"listen"`
}

// MySQLConfig 数据库连接参数。
type MySQLConfig struct {
	DSN             string `yaml:"dsn"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime_minutes"`
}

// AuthConfig 本地登录配置（与 Assets/IPMS/HRMS 同构，PBKDF2）。
type AuthConfig struct {
	Provider        string     `yaml:"provider"`
	SessionTTLHours int        `yaml:"session_ttl_hours"`
	Users           []AuthUser `yaml:"users"`
}

// AuthUser 本地账号。密码只保存 PBKDF2 哈希。
type AuthUser struct {
	Username     string `yaml:"username" json:"username"`
	PasswordHash string `yaml:"password_hash" json:"-"`
}

// Load 从指定路径加载 YAML 配置。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置 %s 失败: %w", path, err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置 %s 失败: %w", path, err)
	}
	if cfg.Server.Listen == "" {
		cfg.Server.Listen = "127.0.0.1:8088"
	}
	if cfg.Auth.Provider == "" {
		cfg.Auth.Provider = "local"
	}
	return cfg, nil
}

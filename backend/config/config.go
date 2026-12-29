package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Server struct {
	Port int `yaml:"port"`
}

type DB struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

// DSN 拼出 gorm 用的 MySQL 连接串
func (d DB) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		d.User, d.Password, d.Host, d.Port, d.DBName)
}

type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type JWT struct {
	Secret string        `yaml:"secret"`
	Exp    time.Duration `yaml:"exp"`
}

type Config struct {
	Server Server `yaml:"server"`
	DB     DB     `yaml:"db"`
	Redis  Redis  `yaml:"redis"`
	JWT    JWT    `yaml:"jwt"`
}

// Load 读取并解析 yaml 配置文件
func Load(path string) (*Config, error) {
	_ = godotenv.Load() // 加载 .env 到进程环境变量，没有该文件也不报错

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件 %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件 %s: %w", path, err)
	}
	if pwd := os.Getenv("DB_PASSWORD"); pwd != "" {
		cfg.DB.Password = pwd
	}
	if pwd := os.Getenv("REDIS_PASSWORD"); pwd != "" {
		cfg.Redis.Password = pwd
	}
	return &cfg, nil
}

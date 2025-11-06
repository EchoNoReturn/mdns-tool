package config

import (
	"io/ioutil"
	"os"

	"gopkg.in/yaml.v3"
)

// 服务结构体
type Service struct {
	Name         string   `yaml:"name"`
	Type         string   `yaml:"type"`
	Port         int      `yaml:"port"`
	Domain       string   `yaml:"domain"`
	Txt          []string `yaml:"txt"`
	RegisteredAt string   `yaml:"registered_at,omitempty"`
}

type Config struct {
	Services []Service `yaml:"services"`
}

// 读取 YAML 配置
func ReadConfig(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// 写入 service.yaml
func WriteServices(path string, services []Service) error {
	out := Config{Services: services}
	data, err := yaml.Marshal(&out)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}

// 读取 service.yaml
func ReadServices(path string) ([]Service, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return []Service{}, nil
	}
	cfg, err := ReadConfig(path)
	if err != nil {
		return nil, err
	}
	return cfg.Services, nil
}

// 解析单服务配置（无 services 字段）
func UnmarshalSingleService(data []byte, svc *Service) error {
	return yaml.Unmarshal(data, svc)
}

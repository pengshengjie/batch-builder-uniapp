package main

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// Config 配置结构
type Config struct {
	VersionCode int        `json:"versionCode" toml:"versionCode" yaml:"versionCode"`
	WorkDir     string     `json:"workDir" toml:"workDir" yaml:"workDir"` // 工作目录（必须配置）
	Tenants     [][]string `json:"tenants" toml:"tenants" yaml:"tenants"`
}

// LoadTOMLConfig 从TOML文件加载配置
// 优点：支持注释，可读性强，类型丰富
// 推荐使用此方法加载配置
func LoadTOMLConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	var config Config
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析TOML失败: %v", err)
	}

	return &config, nil
}

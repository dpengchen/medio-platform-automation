package services

import (
	"encoding/json"
	"media-platfrom-automation/global"
	"os"
)

type SettingsService struct{}

// GetSettings 获取配置文件
func (s *SettingsService) GetSettings() global.DatabaseConfig {
	_, err := os.Stat("./config.json")
	if err != nil {
		return global.Config
	}
	content, err := os.ReadFile("./config.json")
	if err != nil {
		return global.Config
	}
	var config global.DatabaseConfig
	err = json.Unmarshal(content, &config)
	if err != nil {
		return global.Config
	}
	return config
}

// SetSettings 保存配置文件
func (s *SettingsService) SetSettings(settings global.DatabaseConfig) Result {
	global.Config = settings
	global.ConnectionBrowser()
	global.InitOpenAiClient()
	content, err := json.Marshal(settings)
	if err != nil {
		return R(500, err.Error())
	}
	err = os.WriteFile("./config.json", content, 0644)
	if err != nil {
		return R(500, err.Error())
	}
	return R(200, "保存配置成功")
}

// TestConnection 测试数据库连接
func (s *SettingsService) TestConnection() Result {
	err := global.ConnectionDB()
	global.ConnectionBrowser()
	global.InitOpenAiClient()
	if err != nil {
		return R(500, err.Error())
	}
	return R(200, "链接成功")
}

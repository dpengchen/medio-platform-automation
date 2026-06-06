package global

import (
	"fmt"
	"log"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/playwright-community/playwright-go"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var Db *gorm.DB

type DatabaseConfig struct {
	Host           string `json:"host"`
	Port           string `json:"port"`
	Database       string `json:"database"`
	Username       string `json:"username"`
	Password       string `json:"password"`
	ConnectionType string `json:"connectionType"`
	EndPointUrl    string `json:"endPointUrl"`
	AiUrl          string `json:"aiUrl"`
	AiKey          string `json:"aiKey"`
	Model          string `json:"model"`
}

var Config DatabaseConfig

var OpenAiClient openai.Client

var Browser *playwright.Browser = nil

func InitOpenAiClient() {
	if Config.AiKey == "" || Config.AiUrl == "" {
		return
	}
	OpenAiClient = openai.NewClient(
		option.WithBaseURL(Config.AiUrl),
		option.WithAPIKey(Config.AiKey),
	)
}

func ConnectionDB() error {
	db, err := gorm.Open(mysql.Open(
		fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			Config.Username, Config.Password, Config.Host, Config.Port, Config.Database,
		)),
		&gorm.Config{})
	if err != nil {
		return err
	}

	// 测试连接
	err = db.Exec("show tables").Error
	if err != nil {
		return err
	}
	Db = db

	_ = db.AutoMigrate(&VideoData{}, &Tag{})
	return nil
}

func ConnectionBrowser() {

	run, err := playwright.Run()
	if err != nil {
		log.Println(err.Error())
		return
	}

	browser, err := run.Chromium.ConnectOverCDP(Config.EndPointUrl)
	if err != nil {
		log.Println(err.Error())
		return
	}

	Browser = &browser
}

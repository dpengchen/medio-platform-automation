package global

import (
	"fmt"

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
}

var Config DatabaseConfig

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

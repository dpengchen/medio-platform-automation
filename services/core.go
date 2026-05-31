package services

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type Result struct {
	Code int `json:"code"`
	Data any `json:"data"`
}

func R(code int, data any) Result {
	return Result{
		Code: code,
		Data: data,
	}
}

// EventSendLog 发送日志
func EventSendLog(app *application.App, topic, msg string) {
	app.Event.Emit(topic, time.Now().Format("[2006-01-02 15:04:05] ")+msg)
}

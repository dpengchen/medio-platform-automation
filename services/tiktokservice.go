package services

import (
	"fmt"
	"log"
	"time"

	"github.com/playwright-community/playwright-go"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type TikTokService struct {
	App *application.App
}

type SearchForm struct {
	Mode             bool   `json:"mode"`
	Keywords         string `json:"keywords"`
	VideoStartTime   string `json:"videoStartTime"`
	CommentStartTime string `json:"commentStartTime"`
	ReplyPrompt      string `json:"replyPrompt"`
	AiReply          bool   `json:"aiReply"`
}

// SearchKeywordGetCustomer 搜索关键词获取客户
func (t *TikTokService) SearchKeywordGetCustomer(form SearchForm) Result {
	pw, err := playwright.Run()
	if err != nil {
		t.sendLog("运行playwright失败", err)
		return R(500, err.Error())
	}

	browser, err := pw.Chromium.Launch(
		playwright.BrowserTypeLaunchOptions{
			Headless: new(bool),
		},
	)
	if err != nil {
		t.sendLog("运行playwright Chromium 失败", err)
		return R(500, err.Error())
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if err != nil {
		t.sendLog("打开新标签页失败", err)
		return R(500, err.Error())
	}
	defer page.Close()

	//进入抖音页面
	_, err = page.Goto("https://www.douyin.com/jingxuan", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	if err != nil {
		t.sendLog("访问URL失败", err)
		return R(500, err.Error())
	}

	_, _ = page.Content()

	//判断存不存在 登录按钮
	if isVisible, _ := page.Locator(`//p[text()='登录']`).IsVisible(); isVisible {
		t.sendLog("获取到登录按钮，正在尝试登录")
		time.Sleep(time.Second * 3)
		//保存二维码图片
		qrcode := page.Locator("//img[@*='二维码']")
		if isVisible, _ = qrcode.IsVisible(); isVisible {

			//获取元素图片路径
			imgData, _ := qrcode.GetAttribute("src")

			t.sendLog(fmt.Sprintf("获取到二维码，正在发送：%s", imgData))

			//发送登录二维码
			t.App.Event.Emit("tiktok-login-img", map[string]string{
				"data": imgData,
				"type": "image",
			})

			//等待元素消失
			_ = qrcode.WaitFor(playwright.LocatorWaitForOptions{
				State: playwright.WaitForSelectorStateDetached,
			})

			t.sendLog("扫码完成，正在登录")

		} else {
			loginBtn := page.Locator("//div[text()='一键登录']")
			if visible, _ := loginBtn.IsVisible(); visible {
				_ = loginBtn.Click()
				t.sendLog("使用上次登录信息进行登录")
			} else {
				t.sendLog("没有找到上次登录信息，请手动完成登录！")
				time.Sleep(time.Second * 10)
			}
		}

	} else {
		log.Println("未查询到登录按钮")
	}

	_ = page.Locator(`input[type="text"]`).Fill(form.Keywords)
	_ = page.Locator(`button[@*="searchbar-button"]`).Click()
	time.Sleep(time.Second * 10)
	return R(200, "任务执行完毕")
}

// SearchBigVGetCustomer 搜索大V获取客户
func (t *TikTokService) SearchBigVGetCustomer(form SearchForm) {

}

// 发送日志
func (t *TikTokService) sendLog(msg string, err ...error) {
	errMsg := "\t"
	if len(err) > 0 {
		for _, e := range err {
			errMsg += e.Error() + "\t"
		}
	}
	EventSendLog(t.App, "tiktok-log", msg+errMsg)
}

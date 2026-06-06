package test

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/playwright-community/playwright-go"
)

type Temp struct {
}

var t Temp

func (t *Temp) sendLog(msg string, err ...error) {
	fmt.Println(msg, err)
}
func R(code int, msg string) string {
	return ""
}
func TestTiktokSearchKeyword(test *testing.T) {
	SearchKeywordGetCustomer()
}

func TestUnMarshalData(t *testing.T) {
	file, err := os.Open("./searchData.json")
	if err != nil {
		t.Error()
	}

	defer file.Close()

	all, err := io.ReadAll(file)
	if err != nil {
		t.Error()
	}

	var data map[string]any

	err = json.Unmarshal(all, &data)

	if err != nil {
		t.Error()
	}
	list := data["data"].([]any)
	log.Println(reflect.TypeOf(list[0]).String())

}

// SearchKeywordGetCustomer 搜索关键词获取客户
func SearchKeywordGetCustomer() string {
	pw, err := playwright.Run()
	if err != nil {
		t.sendLog("运行playwright失败", err)
		return R(500, err.Error())
	}

	browser, err := pw.Chromium.ConnectOverCDP("ws://localhost:9222/devtools/browser/4c1b0598-21cb-420c-9eb5-d8c04c389cd9")
	if err != nil {
		t.sendLog("运行playwright Chromium 失败", err)
		return R(500, err.Error())
	}
	defer browser.Close()

	contexts := browser.Contexts()

	context := contexts[0]
	page, err := context.NewPage()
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
	loginBtn := page.Locator(`//p[text()='登录']`)
	if isVisible, _ := loginBtn.IsVisible(); isVisible {
		t.sendLog("获取到登录按钮，正在尝试登录")
		time.Sleep(time.Second * 3)
		//保存二维码图片
		qrcode := page.Locator("//img[@*='二维码']")
		_ = qrcode.WaitFor(playwright.LocatorWaitForOptions{
			State:   playwright.WaitForSelectorStateVisible,
			Timeout: playwright.Float(10000),
		})
		if isVisible, _ = qrcode.IsVisible(); isVisible {

			//获取元素图片路径
			imgData, _ := qrcode.GetAttribute("src")

			t.sendLog(fmt.Sprintf("获取到二维码，正在发送：%s", imgData))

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

	searchInput := page.Locator(`input[type="text"]`)
	_ = searchInput.Click()
	_ = searchInput.Fill("景怡苑")
	//点击按钮后获取响应内容
	response, err := page.ExpectResponse("https://www.douyin.com/aweme/v1/web/general/search/single/**",
		func() error {
			err = page.Locator(`//button[@*="searchbar-button"]`).Click()
			if err != nil {
				log.Println("点击搜索按钮失败", err.Error())
			}
			return nil
		},
	)
	if err != nil {
		t.sendLog("截取响应内容失败：", err)
		return R(500, err.Error())
	}
	body, err := response.Body()
	log.Println(string(body))
	return R(200, "任务执行完毕")
}

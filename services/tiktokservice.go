package services

import (
	"encoding/json"
	"log"
	"math/rand"
	"media-platfrom-automation/global"
	"strings"
	"time"

	"github.com/playwright-community/playwright-go"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type TikTokService struct {
	App *application.App
}

type SortType int

const (
	Normal SortType = iota
	Time
	Digg
)

type SearchForm struct {
	Keywords         string   `json:"keywords"`
	SortBy           SortType `json:"sortBy"`
	SpiderNumber     int      `json:"spiderNumber"`
	CommentStartTime string   `json:"commentStartTime"`
	ReplyPrompt      string   `json:"replyPrompt"`
	AiReply          bool     `json:"aiReply"`
}

// SearchKeywordGetCustomer 搜索关键词获取客户
func (t *TikTokService) SearchKeywordGetCustomer(form SearchForm) Result {
	pw, err := playwright.Run()
	if err != nil {
		t.sendLog("运行playwright失败", err)
		return R(500, err.Error())
	}

	//判断代理浏览器是否为空
	if strings.TrimSpace(global.Config.EndPointUrl) == "" {
		return R(500, "代理浏览器url为空，请先填写代理url")
	}

	browser, err := pw.Chromium.ConnectOverCDP(global.Config.EndPointUrl)
	if err != nil {
		t.sendLog("运行playwright Chromium 失败", err)
		return R(500, err.Error())
	}
	defer browser.Close()

	context := browser.Contexts()[0]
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

	//点击搜索按钮
	searchInput := page.Locator(`input[type="text"]`)
	_ = searchInput.WaitFor(playwright.LocatorWaitForOptions{
		State: playwright.WaitForSelectorStateVisible,
	})
	time.Sleep(3 * time.Second)
	_ = searchInput.Click()
	//输入关键词
	_ = searchInput.Fill(form.Keywords)
	//点击按钮后获取响应内容
	_ = page.Locator(`//button[@*="searchbar-button"]`).Click()

	//等待请求
	response, err := page.ExpectResponse("https://www.douyin.com/aweme/v1/web/general/search/single/**", func() error {
		time.Sleep(time.Second * 2)
		_ = page.Locator(`//*[text()="筛选"]`).Hover()
		time.Sleep(time.Second * 2)
		switch form.SortBy {
		case Normal:
			_ = page.Locator(`//*[text()="综合排序"]`).Click()
		case Time:
			_ = page.Locator(`//*[text()="最新发布"]`).Click()
		case Digg:
			_ = page.Locator(`//*[text()="最多点赞"]`).Click()
		}
		return nil
	})
	if err != nil {
		t.sendLog("截取响应内容失败：", err)
		return R(500, err.Error())
	}
	body, err := response.Body()
	if err != nil {
		return R(500, err.Error())
	}

	//处理请求内容
	form.SpiderNumber -= handleResp(body)

	for form.SpiderNumber > 0 {
		//监听抖音数据
		response, err = page.ExpectResponse("https://www.douyin.com/aweme/v1/web/general/search/single/**", func() error {
			//滚动到底部等待加载下一页
			_, _ = page.Evaluate("document.querySelector('.child-route-container').scrollTo(0,document.querySelector('.child-route-container').scrollHeight)")
			return nil
		})
		if err != nil {
			t.sendLog("截取响应内容失败：", err)
			return R(500, err.Error())
		}
		body, err = response.Body()
		if err != nil {
			return R(500, err.Error())
		}

		//处理请求内容
		form.SpiderNumber -= handleResp(body)

		waitSecond := rand.Intn(10) + 5
		time.Sleep(time.Duration(waitSecond) * time.Second)
	}

	time.Sleep(time.Second * 10)
	return R(200, "任务执行完毕")
}

// 处理响应内容
func handleResp(body []byte) int {
	//解析响应内容
	var data map[string]any
	_ = json.Unmarshal(body, &data)
	var dataList = data["data"].([]any)

	//读取每条视频数据
	var statistics, shareInfo map[string]any
	var awemeId string
	var ok bool
	for _, item := range dataList {
		data = item.(map[string]any)
		data, ok = data["aweme_info"].(map[string]any)
		if !ok {
			continue
		}
		awemeId = data["aweme_id"].(string)
		createTime := data["create_time"].(float64)
		statistics = data["statistics"].(map[string]any)
		shareInfo = data["share_info"].(map[string]any)

		merger := data["statistics"].(map[string]any)
		merger["aweme_id"] = awemeId

		merger["video_time"] = time.Unix(int64(createTime), 0).Format("2006-01-02 15:04:05")

		log.Println(statistics, shareInfo)

		//合并两个map
		for k, v := range shareInfo {
			merger[k] = v
		}

		mergerData, _ := json.Marshal(merger)
		var videoData global.VideoData
		_ = json.Unmarshal(mergerData, &videoData)

		global.Db.Save(&videoData)
	}

	return len(dataList)
}

// SearchBigVGetCustomer 搜索大V获取客户
func (t *TikTokService) SearchBigVGetCustomer(form SearchForm) {

}

// GetVideoRecords 获取视频记录列表
func (t *TikTokService) GetVideoRecords() []global.VideoData {
	var list []global.VideoData
	global.Db.Find(&list)
	return list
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

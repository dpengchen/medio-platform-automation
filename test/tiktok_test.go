package test

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"media-platfrom-automation/services"
	"strings"
	"testing"
	"time"

	"github.com/playwright-community/playwright-go"
)

func TestTikTokBatchCommentReply(t *testing.T) {
	TikTokBatchCommentReply("景怡苑", 2)

}

func TestMarshal(t *testing.T) {
	var strArr = []string{"骄傲的哈里发", "阿道夫了哈地方", "half给打坏了"}
	log.Printf("内容是：%v", strArr)
}

func TikTokBatchCommentReply(keyword string, spiderCount int) services.Result {

	run, err := playwright.Run()
	if err != nil {
		return sendLog(500, "启动playwright失败", "启动playwright浏览器失败"+err.Error())
	}

	browser, err := run.Chromium.ConnectOverCDP("ws://localhost:9222/devtools/browser/6f8537de-1f5f-4ed5-967c-c67d5648c037")
	if err != nil {
		return sendLog(500, "playwright浏览器连接失败：", "playwright浏览器连接失败"+err.Error())
	}

	context := browser.Contexts()[0]
	page, err := context.NewPage()
	if err != nil {
		return sendLog(500, "创建新标签失败：", "创建新标签失败"+err.Error())
	}

	sendLog(200, "请确保连接到的浏览器已经登录tiktok")

	//加载第一页
	_, err = page.ExpectResponse("https://www.douyin.com/aweme/v1/web/general/search/single/**", func() error {
		//第一页
		_, _ = page.Goto("https://www.douyin.com/search/" + keyword)
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		return nil
	})
	if err != nil {
		//如果等待获取成功了，就等待一秒等页面获取得到dom
		time.Sleep(1 * time.Second)
	}

	start := 0
	for {

		if err != nil {

			return sendLog(500, "加载第一页失败：", err.Error())
		}

		videoContainer := page.Locator("#waterFallScrollContainer")
		videoList := videoContainer.Locator("div")
		count, err := videoList.Count()
		if err != nil {
			return sendLog(500, "获取视频数量失败：", err.Error())
		}

		//处理视频列表内容
		tiktokVideoDetails(&start, &videoList, &page, &context)

		//如果还需要爬取则下一页
		if count >= spiderCount {
			break
		}
	}

	return services.R(500, "执行完成")
}

func tiktokVideoDetails(start *int, videoListPoint *playwright.Locator, pagePoint *playwright.Page, contextPoint *playwright.BrowserContext) services.Result {
	page := *pagePoint
	videoList := *videoListPoint

	count, err := videoList.Count()
	if err != nil {
		return sendLog(500, "获取视频列表失败", err.Error())
	}
	for ; *start < count; *start++ {
		child := videoList.Nth(*start)
		html, err := child.InnerHTML()
		if err != nil {
			return sendLog(500, "获取innerHtml失败", err.Error())
		}
		if strings.Contains(html, "相关搜索") {
			continue
		}

		err = child.Click()
		if err != nil {
			return sendLog(500, "点击视频元素失败", err.Error())
		}
		err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateDomcontentloaded})
		if err != nil {
			return sendLog(500, "等待页面加载失败", err.Error())
		}

		//暂停视频
		go func() {
			time.Sleep(time.Duration(rand.Intn(3)+5) * time.Second)
			_ = page.Keyboard().Press("Space")
		}()

		//获取评论内容
		response, err := page.ExpectResponse("https://www.douyin.com/aweme/v1/web/comment/list/*", func() error {
			time.Sleep(time.Second * time.Duration(rand.Intn(2)+1))
			return page.Keyboard().Press("x")
		})
		if err != nil {
			return sendLog(500, "拦截评论响应失败", err.Error())
		}

		data, err := response.Body()
		if err != nil {
			return sendLog(500, "获取评论响应失败", err.Error())
		}

		//解析评论
		var dataMap map[string]any
		err = json.Unmarshal(data, &dataMap)
		if err != nil {
			return sendLog(500, "解析结构体失败")
		}
		//没有评论
		if dataMap["comments"] == nil {
			//点击返回
			_ = page.Keyboard().Press("Esc")
			continue
		}

		//处理评论
		handleComments(dataMap, pagePoint, contextPoint)

		//返回上个页面
		_ = page.Keyboard().Press("Esc")
	}

	return sendLog(200, "操作成功")
}

func handleComments(dataMap map[string]any, pagePoint *playwright.Page, contextPoint *playwright.BrowserContext) services.Result {

	page := *pagePoint
	context := *contextPoint

	//对评论进行分析
	comments := dataMap["comments"].([]any)
	for _, val := range comments {
		time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
		comment := val.(map[string]any)
		//跳过作者信息
		if comment["label_text"] == "作者" {
			continue
		}

		user := comment["user"].(map[string]any)

		//点击用户昵称
		err := page.Locator(fmt.Sprintf("//*[text()='%s']", user["nickname"])).Click()
		//点击失败返回
		if err != nil {
			continue
		}

		//进入了新的标签页
		time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
		pages := context.Pages()
		var newPage playwright.Page
		for _, p := range pages {
			title, _ := p.Title()
			if strings.Contains(title, user["nickname"].(string)) {
				newPage = p
				continue
			}
			log.Println(title)
		}
		if newPage == nil {
			continue
		}

		title, _ := newPage.Title()
		sendLog(200, "=========================\n当前页面标签：", title)

		_ = newPage.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
			State: playwright.LoadStateLoad,
		})

		_, err = newPage.Evaluate("document.querySelectorAll('.semi-button')[2].click()")
		if err != nil {
			_ = newPage.Close()
			log.Println("点击私信失败", err.Error())
			continue
		}
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		sendInput := newPage.Locator("//div[@*='发送消息']")

		//TODO 先固定发送打招呼内容
		err = sendInput.Fill("最近还有在看房吗？我这边根据您的需求整理出了优惠的房源，我发您看看可以吗？")
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		if err != nil {
			log.Println("发送私信失败", err.Error())
			_ = newPage.Close()
			continue
		}
		err = sendInput.Press("Enter")
		time.Sleep(time.Second * time.Duration(rand.Intn(2)+1))
		if err != nil {
			log.Println("发送enter失败", err.Error())
			_ = newPage.Close()
			continue
		}
		_ = newPage.Close()
	}

	return services.R(200, "处理完成")
}

func sendLog(state int, logArgs ...string) services.Result {
	log.Println(strings.Join(logArgs, ""))
	return services.R(state, strings.Join(logArgs, ""))
}

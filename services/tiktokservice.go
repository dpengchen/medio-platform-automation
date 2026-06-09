package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"media-platfrom-automation/global"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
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
	CommentStartTime int      `json:"commentStartTime"`
	ReplyPrompt      string   `json:"replyPrompt"`
}

func (t *TikTokService) TikTokBatchCommentReply(form SearchForm) Result {

	if global.Browser == nil {
		return t.sendLog(500, "未配置浏览器CDP！")
	}

	ctx := (*global.Browser).Contexts()[0]
	page, err := ctx.NewPage()
	if err != nil {
		return t.sendLog(500, "创建新标签失败：", "创建新标签失败"+err.Error())
	}

	t.sendLog(200, "请确保连接到的浏览器已经登录tiktok")

	//第一页
	_, _ = page.Goto("https://www.douyin.com/search/" + form.Keywords)
	time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))

	//加载第一页
	_, err = page.ExpectResponse("https://www.douyin.com/aweme/v1/web/general/search/single/**", func() error {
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
		//如果等待获取成功了，就等待一秒等页面获取得到dom
		time.Sleep(1 * time.Second)
	}

	start := 0
	for {

		if err != nil {

			return t.sendLog(500, "加载第一页失败：", err.Error())
		}

		videoContainer := page.Locator("#waterFallScrollContainer")
		videoList := videoContainer.Locator(">div")
		count, err := videoList.Count()
		if err != nil {
			return t.sendLog(500, "获取视频数量失败：", err.Error())
		}

		//处理视频列表内容
		t.tiktokVideoDetails(&start, &videoList, &page, &ctx, form)

		//如果还需要爬取则下一页
		if count >= form.SpiderNumber {
			break
		}
	}

	return R(500, "执行完成")
}

func (t *TikTokService) tiktokVideoDetails(start *int, videoListPoint *playwright.Locator, pagePoint *playwright.Page, contextPoint *playwright.BrowserContext, form SearchForm) Result {
	page := *pagePoint
	videoList := *videoListPoint

	count, err := videoList.Count()
	if err != nil {
		return t.sendLog(500, "获取视频列表失败", err.Error())
	}
	for ; *start < count; *start++ {
		child := videoList.Nth(*start)
		log.Println("当前child index：", *start)
		html, err := child.InnerHTML()
		videoTitle, _ := child.InnerText()
		if err != nil {
			return t.sendLog(500, "获取innerHtml失败", err.Error())
		}
		if strings.Contains(html, "相关搜索") {
			continue
		}

		err = child.Click()
		if err != nil {
			return t.sendLog(500, "点击视频元素失败", err.Error())
		}
		err = page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{State: playwright.LoadStateDomcontentloaded})
		if err != nil {
			return t.sendLog(500, "等待页面加载失败", err.Error())
		}

		//暂停视频
		time.Sleep(time.Duration(rand.Intn(3)+5) * time.Second)
		_ = page.Keyboard().Press("Space")

		//获取评论内容
		response, err := page.ExpectResponse("https://www.douyin.com/aweme/v1/web/comment/list/*", func() error {
			time.Sleep(time.Second * time.Duration(rand.Intn(2)+1))
			return page.Keyboard().Press("x")
		})
		if err != nil {
			return t.sendLog(500, "拦截评论响应失败", err.Error())
		}

		for {

			//读取内容
			data, err := response.Body()
			if err != nil {
				return t.sendLog(500, "获取评论响应失败", err.Error())
			}

			//解析评论
			var dataMap map[string]any
			err = json.Unmarshal(data, &dataMap)
			if err != nil {
				return t.sendLog(500, "解析结构体失败")
			}
			//没有评论
			if dataMap["comments"] == nil {
				t.sendLog(500, "视频没有评论")
				//点击返回
				break
			} else {
				//处理评论
				t.handleComments(dataMap, pagePoint, contextPoint, form, videoTitle)
			}

			//出现了没有更多评论
			exists, err := page.Locator("//*[text()='暂时没有更多评论']").Count()
			if err == nil && exists != 0 {
				break
			}

			response, err = page.ExpectResponse("https://www.douyin.com/aweme/v1/web/comment/list/*", func() error {
				time.Sleep(time.Second * time.Duration(rand.Intn(2)+1))
				//移动到最底部加载最新的评论
				_, err = page.Evaluate("document.querySelector('.comment-mainContent').scrollTo(0,document.querySelector('.comment-mainContent').scrollHeight)")
				return err
			})
			if err != nil {
				return t.sendLog(500, "拦截评论响应失败", err.Error())
			}

		}
		//返回上个页面
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		_ = page.Keyboard().Press("Escape")
	}

	return t.sendLog(200, "操作成功")
}

func (t *TikTokService) handleComments(dataMap map[string]any, pagePoint *playwright.Page, contextPoint *playwright.BrowserContext, form SearchForm, videoTitle string) Result {

	page := *pagePoint
	context2 := *contextPoint

	//对评论进行分析
	comments := dataMap["comments"].([]any)
	t.sendLog(200, "当前处理评论个数", fmt.Sprint(len(comments)))

	unixMills := time.Now().AddDate(0, 0, -form.CommentStartTime).Unix()
	var list = make([]any, 0)
	var textList []map[string]any
	for _, val := range comments {
		comment := val.(map[string]any)
		//判断是否在日期内
		createTime := int64(comment["create_time"].(float64))

		//发布日期小于约定时间内跳过
		if createTime < unixMills {
			log.Println(comment["text"].(string))
			continue
		}
		//不要作者的信息
		if comment["label_text"] == "作者" {
			continue
		}
		commentData := global.CommentData{
			SearchKeyword: form.Keywords,
			AwemeId:       comment["aweme_id"].(string),
			Cid:           comment["cid"].(string),
			Uid:           comment["user"].(map[string]any)["uid"].(string),
			SecUid:        comment["user"].(map[string]any)["sec_uid"].(string),
			ShortId:       comment["user"].(map[string]any)["short_id"].(string),
			Nickname:      comment["user"].(map[string]any)["nickname"].(string),
			Text:          comment["text"].(string),
			CreateTime:    comment["create_time"].(float64),
		}

		//查询数据库中是否有记录
		var count int64
		//并且有处理过
		global.Db.Model(&global.CommentData{}).Where("aweme_id = ? and cid = ? and handle_time != 0", commentData.AwemeId, commentData.Cid).Count(&count)

		//之前评论发送过信息，处理过
		if count > 0 {
			continue
		}

		//保存
		_ = global.Db.Save(&commentData).Error

		textList = append(textList, map[string]any{
			"index": len(list),
			"text":  comment["text"].(string),
		})
		//满足条件的放到list中
		list = append(list, comment)
	}
	if len(textList) == 0 {
		return t.sendLog(200, "没有符合的评论内容")
	}
	textListByte, _ := json.Marshal(textList)
	t.sendLog(200, "发送AI数据", string(textListByte))

	//AI处理判断那些评论可以进行回复
	res, err := global.OpenAiClient.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model: global.Config.Model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(`你是一个抖音寻客客服，你需要查看一个json数组评论，更具用户提供的视频标题以及数据中的内容来判断哪条信息是需要回复，只要出现了表示感兴趣有提问就需要回复，注意这里视频标题和评论内容都是在别人的媒体视频得来的；所以回复的内容要能吸引别人回复想要进行了解，可以根据用户提供的产品内容结合评论的内容进行回答吸引，但是记住不要编造提供产品不存在的内容，是首次与客户的第一条信息用您好开头；然后返回索引和回复内容，例如返回：[{"index":1,"replayText":"回复内容填在这里"}]；如果没有就返回空数组，例如：[]。直接返回json！`),
			openai.UserMessage(fmt.Sprintf("# 产品：\n%s \n\n # 视频标题内容：\n%s。\n\n# 评论数组：\n%s", form.ReplyPrompt, videoTitle, string(textListByte))),
		},
	})
	if err != nil {
		return t.sendLog(500, "ai错误：", err.Error())
	}

	aiResp := res.Choices[0].Message.Content
	t.sendLog(200, "AI响应内容", aiResp)
	var indexList []map[string]any
	err = json.Unmarshal([]byte(aiResp), &indexList)
	if err != nil {
		return t.sendLog(500, "解析响应内容错误", err.Error())
	}

	for _, val := range indexList {
		index := int(val["index"].(float64))
		replayText := val["replayText"].(string)
		comment := list[index].(map[string]any)
		//跳过作者信息
		if comment["label_text"] == "作者" {
			continue
		}

		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
		user := comment["user"].(map[string]any)

		//点击用户昵称
		err := page.Locator(fmt.Sprintf("//*[text()='%s']", user["nickname"])).Click()
		//点击失败返回
		if err != nil {
			continue
		}

		//进入了新的标签页
		time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
		pages := context2.Pages()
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
		t.sendLog(200, "=========================\n当前页面标签：", title)

		_ = newPage.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
			State: playwright.LoadStateLoad,
		})

		//点击私信
		time.Sleep(time.Duration(rand.Intn(3)+3) * time.Second)
		_, err = newPage.Evaluate(`document.querySelectorAll("button.semi-button.semi-button-secondary")[1].click()`)
		if err != nil {
			_ = newPage.Close()
			t.sendLog(500, "点击私信失败", err.Error())
			continue
		}
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		sendInput := newPage.Locator(".messageEditorinputArea")

		//发送AI信息
		err = sendInput.Fill(replayText)
		time.Sleep(time.Second * time.Duration(rand.Intn(3)+1))
		if err != nil {
			t.sendLog(500, "发送私信失败", err.Error())
			_ = newPage.Close()
			continue
		}
		//回车确认
		err = sendInput.Press("Enter")
		time.Sleep(time.Second * time.Duration(rand.Intn(2)+1))
		if err != nil {
			t.sendLog(500, "发送enter失败", err.Error())
			_ = newPage.Close()
			continue
		}

		//修改内容
		err = global.Db.Model(&global.CommentData{
			AwemeId: comment["aweme_id"].(string),
			Cid:     comment["cid"].(string),
		}).UpdateColumns(map[string]interface{}{
			"reply_text":  replayText,
			"handle_time": float64(time.Now().Unix()),
		}).Error

		if err != nil {
			t.sendLog(500, "修改数据库记录失败！", err.Error())
		}

		//抖音发言要留有足够的停留时间
		time.Sleep(time.Second * time.Duration(rand.Intn(10)+10))
		_ = newPage.Close()
	}

	return R(200, "处理完成")
}

// SearchKeywordGetCustomerOld 搜索关键词获取客户
func (t *TikTokService) SearchKeywordGetCustomerOld(form SearchForm) Result {
	pw, err := playwright.Run()
	if err != nil {
		t.sendLog(500, "运行playwright失败", err.Error())
		return R(500, err.Error())
	}

	//判断代理浏览器是否为空
	if strings.TrimSpace(global.Config.EndPointUrl) == "" {
		return R(500, "代理浏览器url为空，请先填写代理url")
	}

	browser, err := pw.Chromium.ConnectOverCDP(global.Config.EndPointUrl)
	if err != nil {
		t.sendLog(500, "运行playwright Chromium 失败", err.Error())
		return R(500, err.Error())
	}
	defer browser.Close()

	context := browser.Contexts()[0]
	page, err := context.NewPage()
	if err != nil {
		t.sendLog(500, "打开新标签页失败", err.Error())
		return R(500, err.Error())
	}
	defer page.Close()

	//进入抖音页面
	_, err = page.Goto("https://www.douyin.com/jingxuan", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	if err != nil {
		t.sendLog(500, "访问URL失败", err.Error())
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
		t.sendLog(500, "截取响应内容失败：", err.Error())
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
			t.sendLog(500, "截取响应内容失败：", err.Error())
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
		var videoData global.CommentData
		_ = json.Unmarshal(mergerData, &videoData)

		global.Db.Save(&videoData)
	}

	return len(dataList)
}

// SearchBigVGetCustomer 搜索大V获取客户
func (t *TikTokService) SearchBigVGetCustomer(form SearchForm) {

}

// GetVideoRecords 获取视频记录列表
func (t *TikTokService) GetVideoRecords() []global.CommentData {
	var list []global.CommentData
	global.Db.Find(&list)
	return list
}

// 发送日志
func (t *TikTokService) sendLog(state int, infos ...string) Result {
	EventSendLog(t.App, "tiktok-log", strings.Join(infos, " "))
	log.Println(strings.Join(infos, " "))
	return R(state, strings.Join(infos, " "))
}

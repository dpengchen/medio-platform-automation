package global

type VideoData struct {
	AwemeId   string `json:"aweme_id" gorm:"primaryKey"`
	VideoTime string `json:"video_time"`
	// statistics 字段
	CommentCount   int `json:"comment_count"`
	DiggCount      int `json:"digg_count"`
	DownloadCount  int `json:"download_count"`
	PlayCount      int `json:"play_count"`
	ShareCount     int `json:"share_count"`
	ForwardCount   int `json:"forward_count"`
	LiveWatchCount int `json:"live_watch_count"`
	CollectCount   int `json:"collect_count"`

	// share_info 字段
	ShareURL      string `json:"share_url"`
	ShareDesc     string `json:"share_desc"`
	ShareTitle    string `json:"share_title"`
	ShareLinkDesc string `json:"share_link_desc"`
	ShareQuote    string `json:"share_quote"`
	ShareDescInfo string `json:"share_desc_info"`

	TagId int `json:"tagId"`
}

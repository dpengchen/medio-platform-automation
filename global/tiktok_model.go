package global

type CommentData struct {
	SearchKeyword string  `json:"searchKeyword" gorm:"column:search_keyword;index"`
	AwemeId       string  `json:"aweme_id" gorm:"primaryKey"`   //aweme_id	视频id拼接 http://douyin.com/video/[aweme_id]
	Cid           string  `json:"cid" gorm:"primaryKey;unique"` //cid 		评论ID
	Uid           string  `json:"uid" gorm:"unique"`            //uid		用户长ID
	SecUid        string  `json:"secUid" gorm:"unique"`         //sec_uid 	拼接可访问用户主页 http://douyin.com/user/[sec_uid]
	ShortId       string  `json:"shortId" gorm:"unique"`        //short_id	抖音号
	Nickname      string  `json:"nickname"`                     //nickname	昵称
	Text          string  `json:"text"`                         //text 		评论内容
	CreateTime    float64 `json:"createTime"`                   //create_time 评论时间
	ReplyText     string  `json:"replyText"`                    //回复内容
	HandleTime    float64 `json:"handleTime"`                   //处理评论日期
}

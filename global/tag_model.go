package global

type Tag struct {
	Id         int    `gorm:"primaryKey,autoIncrement" json:"tagId"`
	TagName    string `json:"tagName" gorm:"unique"`
	VideoCount int    `json:"videoCount" gorm:"-"`
}

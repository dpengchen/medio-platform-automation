package services

import "media-platfrom-automation/global"

type CoreService struct{}

func (g *CoreService) CreateTag(tagName string) Result {
	tag := global.Tag{
		TagName: tagName,
	}
	err := global.Db.Create(&tag).Error
	if err != nil {
		return R(500, err.Error())
	}
	return R(200, "创建标签成功")
}

func (g *CoreService) ListTag() Result {
	var list []global.Tag
	err := global.Db.Raw("select tag_id,tag_name,count(aweme_id) as video_count from tag left join video_data where video_data.tag_id = tag.id").Scan(&list).Error
	if err != nil {
		return R(500, err.Error())
	}
	return R(200, list)
}

func (g *CoreService) RemoveTag(tagId int) Result {
	if err := global.Db.Delete(global.Tag{Id: tagId}).Error; err != nil {
		return R(500, err.Error())
	}
	return R(200, "删除标签成功")
}

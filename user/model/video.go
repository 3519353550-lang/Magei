package model

import (
	"gorm.io/gorm"
	"user/pkg"
	"user/users"
)

type Video struct {
	gorm.Model
	Title   string `gorm:"type:varchar(30);not null;comment:视频标题"`
	Url     string `gorm:"type:varchar(30);not null;comment:视频链接"`
	Content string `gorm:"type:text;not null;comment:视频内容"`
	Types   int64  `gorm:"type:int(10);default:0;comment:类型"`
	Status  int64  `gorm:"type:int(11);default:0;comment:状态"`
	UserId  int64  `gorm:"type:int(11);default:0;comment:用户Id"`
}

func (v *Video) AddVideo(db *gorm.DB) error {
	return db.Create(v).Error
}

func (v *Video) VideoList(list []*users.VideoList, in *users.VideoListRequest, db *gorm.DB) []*users.VideoList {
	tx := db.Model(&Video{})
	if in.Title != "" {
		tx.Where("title like ?", "%"+in.Title+"%")
	}
	if in.Content != "" {
		tx.Where("content like ?", "%"+in.Content+"%")
	}
	if in.Types != 0 {
		tx.Where("types = ?", in.Types)
	}

	if in.Id != 0 {
		tx.Where("id = ?", in.Id)
	}
	tx.Find(&list)
	return list
}

func (v *Video) VideoMessageList(list []*users.VideoList, in *users.VideoMessageListRequest, db *gorm.DB) []*users.VideoList {
	db.Model(&Video{}).Scopes(pkg.Paginate(int(in.Page), int(in.Size))).Find(&list)
	return list
}

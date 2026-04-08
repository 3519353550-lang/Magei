package model

import (
	"gorm.io/gorm"
	"user/users"
)

type User struct {
	gorm.Model
	Username string `gorm:"type:varchar(30);not null;comment:用户名"`
	Password string `gorm:"type:varchar(32);not null;comment:密码"`
	Image    string `gorm:"type:varchar(225);not null;comment:头像"`
	Status   int64  `gorm:"type:int(11);default:0;comment:状态"`
}

func (u User) UserList(list []*users.UserList, db *gorm.DB, in *users.UserListRequest) []*users.UserList {

	/*
		SELECT
		  users.id,
		  users.username,
		  users.image,
		  videos.title,
		  videos.url,
		  videos.content,
		  videos.types,
		  videos.`status`
		FROM
		  `users`
		  LEFT JOIN videos ON users.id = videos.user_id
	*/
	db.Model(&User{}).Select("users.id",
		"users.username",
		"users.image",
		"videos.title",
		"videos.url",
		"videos.content",
		"videos.types",
		"videos.`status`").
		Where("users.id = ? AND videos.status != 0", in.Id).
		Joins("LEFT JOIN videos ON users.id = videos.user_id").
		Find(&list)
	return list
}

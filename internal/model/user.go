package model

import "time"

type User struct {
	ID        int64     `gorm:"column:id;primaryKey"                                  json:"id"         bson:"id"`
	Username  string    `gorm:"column:username;type:varchar(64);uniqueIndex;not null" json:"username"   bson:"username"`
	Password  string    `gorm:"column:password;type:varchar(256);not null"            json:"-"          bson:"password"`
	Avatar    string    `gorm:"column:avatar;type:varchar(512);default:''"            json:"avatar"     bson:"avatar"`
	Status    int8      `gorm:"column:status;type:tinyint;default:1"                  json:"status"     bson:"status"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"                      json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"                      json:"updated_at" bson:"updated_at"`
}

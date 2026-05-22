package model

import "time"

func (Group) TableName() string { return "groups" }

type Group struct {
	ID        int64     `gorm:"column:id;primaryKey;autoIncrement"           json:"id"         bson:"id"`
	Name      string    `gorm:"column:name;type:varchar(128);not null"       json:"name"       bson:"name"`
	OwnerID   int64     `gorm:"column:owner_id;not null"                     json:"owner_id"   bson:"owner_id"`
	MaxMember int       `gorm:"column:max_member;default:500"                json:"max_member" bson:"max_member"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"             json:"created_at" bson:"created_at"`
}

type GroupMember struct {
	GroupID  int64     `gorm:"column:group_id;primaryKey"            json:"group_id"  bson:"group_id"`
	UserID   int64     `gorm:"column:user_id;primaryKey"             json:"user_id"   bson:"user_id"`
	Role     int8      `gorm:"column:role;type:tinyint;default:0"    json:"role"      bson:"role"`
	JoinedAt time.Time `gorm:"column:joined_at;autoCreateTime"       json:"joined_at" bson:"joined_at"`
}

const (
	RoleMember int8 = 0 // 普通成员
	RoleAdmin  int8 = 1 // 管理员
	RoleOwner  int8 = 2 // 群主
)

const MaxGroupMembers = 500

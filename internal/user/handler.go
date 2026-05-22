package user

import (
	"combat-im/internal/model"
	"combat-im/pkg/jwt"
	myjwt "combat-im/pkg/jwt"
	"combat-im/pkg/mysql"
	"combat-im/pkg/redis"
	"combat-im/pkg/snowflake"
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log"
	"net/http"
	"strconv"
	"time"
)

var jwtExpire = 7 * 24 * time.Hour

func Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" required:"true"`
		Password string `json:"password" required:"true"`
		Avatar   string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password required"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	uid := snowflake.GenerateSnowInt64()
	user := model.User{
		ID:       uid,
		Username: req.Username,
		Password: string(hash),
		Avatar:   req.Avatar,
		Status:   1, // 此用户状态正常
	}
	if err := mysql.DB.Create(&user).Error; err != nil {
		log.Printf("❌ 注册用户uid:%d失败，错误信息: %v\n", user.ID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("注册失败: %v", err)})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"uid": strconv.FormatInt(uid, 10)}})
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" required:"true"`
		Password string `json:"password" required:"true"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "账号密码错误"})
		return
	}

	var user model.User
	err := mysql.DB.Where("username = ?", req.Username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
		return
	}
	if err != nil {
		log.Printf("用户 %s 登录出错: %v\n", user.Username, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器错误"})
		return
	}

	// 检查用户账号是否异常
	if user.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "账号异常"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "账号密码错误"})
		return
	}

	token, err := jwt.GenerateToken(user.ID, user.Username, jwtExpire)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("生成token失败: %v", err)})
		return
	}

	ctx := context.Background()
	key := redis.SessionPrefix + strconv.FormatInt(user.ID, 10) // session:123456789 作用是为了区分不同用户的会话信息
	redis.RDB.Set(ctx, key, token, jwtExpire)                   // 将token存储在redis中，过期时间与jwt一致

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"token":    token,
			"uid":      strconv.FormatInt(user.ID, 10),
			"username": user.Username,
			"avatar":   user.Avatar,
		},
	})
}

func CreateGroup(c *gin.Context) {
	uid := getUID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req struct {
		Name      string `json:"name"`
		MaxMember int    `json:"max_member"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "group name required"})
		return
	}
	if req.MaxMember <= 0 || req.MaxMember > model.MaxGroupMembers {
		req.MaxMember = model.MaxGroupMembers
	}

	group := model.Group{
		Name:      req.Name,
		OwnerID:   uid,
		MaxMember: req.MaxMember,
	}
	if err := mysql.DB.Create(&group).Error; err != nil {
		log.Printf("create group error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create group failed"})
		return
	}

	mysql.DB.Create(&model.GroupMember{
		GroupID: group.ID,
		UserID:  uid,
		Role:    model.RoleOwner,
	})

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"group_id": group.ID}})
}

func GetGroup(c *gin.Context) {
	gid, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var g model.Group
	err := mysql.DB.First(&g, gid).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "group not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	var members []model.GroupMember
	if err := mysql.DB.Where("group_id = ?", gid).Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{"group": g, "members": members},
	})
}

func AddGroupMember(c *gin.Context) {
	uid := getUID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	gid, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	var req struct {
		UserID int64 `json:"user_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.UserID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
		return
	}

	var count int64
	mysql.DB.Model(&model.GroupMember{}).Where("group_id = ?", gid).Count(&count)
	if int(count) >= model.MaxGroupMembers {
		c.JSON(http.StatusForbidden, gin.H{"error": "group is full"})
		return
	}

	err := mysql.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&model.GroupMember{
		GroupID: gid,
		UserID:  req.UserID,
		Role:    model.RoleMember,
	}).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "add member failed"})
		return
	}

	ctx := context.Background()
	redis.RDB.Del(ctx, redis.GroupMembersPrefix+strconv.FormatInt(gid, 10))

	c.JSON(http.StatusOK, gin.H{"code": 0})
}

func getUID(c *gin.Context) int64 {
	v, ok := c.Get("claims")
	if !ok {
		return 0
	}
	claims, ok := v.(*myjwt.Claims)
	if !ok {
		return 0
	}
	return claims.UserID
}

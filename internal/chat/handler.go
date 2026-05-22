package chat

import (
	"combat-im/internal/model"
	myjwt "combat-im/pkg/jwt"
	"combat-im/pkg/kafka"
	"combat-im/pkg/mongo"
	"combat-im/pkg/redis"
	"combat-im/pkg/snowflake"
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"net/http"
	"strconv"
	"time"
)

const maxOfflinePush = 200

// ProcessMessage 处理发送消息的逻辑，生成消息ID和序列号，保存到MongoDB，并发送到Kafka
func ProcessMessage(fromUID int64, ClientMsgID string, toID int64, chatType int, contentType int, content string) *model.Message {
	ctx := context.Background()
	msgID := snowflake.GenerateSnow()
	seq := nextSeq(fromUID, toID, chatType)
	if seq == 0 {
		log.Printf("[×] 获取消息序列号失败，to_id: %d, chat_type: %d\n", toID, chatType)
		return nil
	}

	msg := &model.Message{
		MsgID:       msgID,
		FromUID:     fromUID,
		ToID:        toID,
		ChatType:    chatType,
		ContentType: contentType,
		Content:     content,
		Seq:         seq,
		Status:      model.MsgStatusNormal,
		CreatedAt:   time.Now(),
	}

	// 发送信息到kafka
	topic := kafkaTopic(chatType)
	marshal, _ := json.Marshal(msg)
	if err := kafka.Produce(ctx, topic, []byte(msgID), marshal); err != nil {
		log.Printf("[×] 发送消息到Kafka失败，msg_id: %s, 错误信息: %v\n", msgID, err)
		return nil
	}

	// 持久化消息到mongodb
	_, err := mongo.Collection("messages").InsertOne(ctx, msg)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			log.Printf("[×] 消息已存在，msg_id: %s\n", msgID)
			return msg
		}
		log.Printf("[×] 保存消息失败，msg_id: %s, 错误信息: %v\n", msgID, err)
		return nil
	}

	return msg
}

// nextSeq 获取消息序列号，单聊和群聊分开计数，保证每个toID的seq递增
func nextSeq(fromID int64, toID int64, chatType int) int64 {
	ctx := context.Background()
	prefix := "single"
	if chatType == model.ChatTypeGroup {
		prefix = "group"
	}
	key := redis.SeqPrefix + prefix + ":" + strconv.FormatInt(min(toID, fromID), 10) + ":" + strconv.FormatInt(max(toID, fromID), 10)
	seq, err := redis.RDB.Incr(ctx, key).Result()
	if err != nil {
		log.Printf("[×] 获取消息序列号失败，key: %s, 错误信息: %v\n", key, err)
		return 0
	}
	return seq
}

// kafkaTopic 根据聊天类型返回对应的Kafka主题，单聊和群聊分开处理
func kafkaTopic(chatType int) string {
	if chatType == model.ChatTypeGroup {
		return "msg.group"
	}
	return "msg.single"
}

// GetHistory 获取消息历史记录，支持分页加载，按照seq降序排列，返回给前端
func GetHistory(c *gin.Context) {
	toID, _ := strconv.ParseInt(c.Query("to_id"), 10, 64)
	chatType, _ := strconv.Atoi(c.Query("chat_type")) // 1单聊，2群聊 atoi的作用是将字符串转换为整数
	seqStr := c.Query("seq")
	if seqStr == "" {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": []messageDTO{}})
		return
	}
	fromUID := getUID(c)
	limitStr := c.Query("limit")

	limit := 50
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 200 {
		limit = l
	}

	filter := bson.M{
		"$or": []bson.M{
			{"from_uid": fromUID, "to_id": toID, "chat_type": chatType, "status": model.MsgStatusNormal},
			{"from_uid": toID, "to_id": fromUID, "chat_type": chatType, "status": model.MsgStatusNormal},
		},
	}

	seq, err := strconv.ParseInt(seqStr, 10, 64)
	if err != nil || seq <= 0 {
		c.JSON(http.StatusOK, gin.H{"code": 0, "data": []messageDTO{}})
		return
	}
	filter["seq"] = bson.M{"$lte": seq}

	// 降序排列
	opts := options.Find().SetSort(bson.M{"seq": -1}).SetLimit(int64(limit))
	ctx := context.Background()
	cursor, err := mongo.Collection("messages").Find(ctx, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var messages []model.Message
	if err := cursor.All(ctx, &messages); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": toMessageDTOs(messages)})
}

// GetOffline 获取离线消息，先从Redis中获取，如果数量超过maxOfflinePush，则分页返回，并删除已返回的消息，剩余的继续保留在Redis中
func GetOffline(c *gin.Context) {
	uid := getUID(c)
	if uid == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	ctx := context.Background()
	key := redis.OfflinePrefix + strconv.FormatInt(uid, 10)

	count, _ := redis.RDB.LLen(ctx, key).Result()
	if count == 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{"messages": []messageDTO{}, "has_more": false},
		})
		return
	}

	if count <= maxOfflinePush {
		msgs := make([]model.Message, 0, count)
		for i := int64(0); i < count; i++ {
			val, err := redis.RDB.LPop(ctx, key).Result()
			if err != nil {
				break
			}
			var msg model.Message
			if json.Unmarshal([]byte(val), &msg) == nil {
				msgs = append(msgs, msg)
			}
		}
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{"messages": toMessageDTOs(msgs), "has_more": false},
		})
		return
	}

	limit := int64(maxOfflinePush)
	/*
		List: [A, B, C, D, E]  count=5, limit=3

		LRange(-3, -1) → 取 [C, D, E]（读，不删）

		LTrim(0, 5-3-1) = LTrim(0, 1) → 只保留 [A, B]，删除其余
	*/
	vals, _ := redis.RDB.LRange(ctx, key, -limit, -1).Result()
	redis.RDB.LTrim(ctx, key, 0, count-limit-1)

	msgs := make([]model.Message, 0, len(vals))
	for _, val := range vals {
		var msg model.Message
		if json.Unmarshal([]byte(val), &msg) == nil {
			msgs = append(msgs, msg)
		}
	}

	remaining, _ := redis.RDB.LLen(ctx, key).Result()
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{"messages": toMessageDTOs(msgs), "has_more": remaining > 0},
	})
}

// getUID 从Gin上下文中获取用户ID，JWT认证成功后会将用户信息存储在上下文中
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

// messageDTO 是返回给前端的消息数据结构，包含消息ID、发送者ID、接收者ID、聊天类型、内容类型、内容、序列号、状态和创建时间等字段
type messageDTO struct {
	MsgID       string    `json:"msg_id"`
	FromUID     string    `json:"from_uid"`
	ToID        string    `json:"to_id"`
	ChatType    int       `json:"chat_type"`
	ContentType int       `json:"content_type"`
	Content     string    `json:"content"`
	Seq         int64     `json:"seq"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// toMessageDTOs 将内部的消息数据结构转换为返回给前端的消息数据结构
func toMessageDTOs(messages []model.Message) []messageDTO {
	if len(messages) == 0 {
		return []messageDTO{}
	}
	result := make([]messageDTO, 0, len(messages))
	for _, msg := range messages {
		result = append(result, messageDTO{
			MsgID:       msg.MsgID,
			FromUID:     strconv.FormatInt(msg.FromUID, 10),
			ToID:        strconv.FormatInt(msg.ToID, 10),
			ChatType:    msg.ChatType,
			ContentType: msg.ContentType,
			Content:     msg.Content,
			Seq:         msg.Seq,
			Status:      msg.Status,
			CreatedAt:   msg.CreatedAt,
		})
	}
	return result
}

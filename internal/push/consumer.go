package push

import (
	"combat-im/internal/gateway"
	"combat-im/internal/model"
	"combat-im/pkg/kafka"
	"combat-im/pkg/mongo"
	"combat-im/pkg/redis"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"
)

const offlineTTL = 7 * 24 * time.Hour

// ConsumeMessages 从Kafka消费消息并处理
func ConsumeMessages(ctx context.Context, reader *kafka.Reader) {
	for {
		m, err := reader.FetchMessage(ctx) // 阻塞等待新消息
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("拉取消息失败: %v\n", err)
			time.Sleep(time.Second)
			continue
		}

		var msg model.Message
		if err := json.Unmarshal(m.Value, &msg); err != nil {
			log.Printf("反序列化消息失败: %v\n", err)
			reader.CommitMessages(context.Background(), m) // 提交offset，跳过这条坏消息 手动提交offset
			continue
		}
		fmt.Println("收到消息: ", msg)
		if err := deliverMessage(&msg); err != nil {
			log.Printf("运输消息失败: %v\n", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}

		reader.CommitMessages(context.Background(), m) // 成功处理后提交offset
	}
}

// deliverMessage 根据消息类型分发消息
func deliverMessage(msg *model.Message) error {
	if msg.ChatType == model.ChatTypeGroup {
		return deliverGroupMessage(msg)
	}
	return deliverSingleMessage(msg)
}

// deliverSingleMessage 处理单聊消息
func deliverSingleMessage(msg *model.Message) error {
	ctx := context.Background()
	uid := msg.ToID

	routeKey := redis.RoutePrefix + strconv.FormatInt(uid, 10)
	_, err := redis.RDB.Get(ctx, routeKey).Result() // 检查用户是否在线
	if err == nil {
		// 在线
		return pushToUser(uid, msg)
	}
	// 离线
	return saveOffline(ctx, uid, msg)
}

// deliverGroupMessage 处理群聊消息
func deliverGroupMessage(msg *model.Message) error {
	ctx := context.Background()
	groupID := msg.ToID

	members := getGroupMembers(ctx, groupID)
	for _, memberUID := range members {
		if memberUID == msg.FromUID {
			continue
		}

		routeKey := redis.RoutePrefix + strconv.FormatInt(memberUID, 10)
		_, err := redis.RDB.Get(ctx, routeKey).Result()
		if err == nil {
			return pushToUser(memberUID, msg)
		} else {
			return saveOffline(ctx, memberUID, msg)
		}
	}

	return nil
}

// saveOffline 将消息保存到Redis离线列表
func saveOffline(ctx context.Context, uid int64, msg *model.Message) error {
	data, _ := json.Marshal(msg)
	key := redis.OfflinePrefix + strconv.FormatInt(uid, 10)

	pipe := redis.RDB.Pipeline()
	pipe.LPush(ctx, key, string(data))
	pipe.Expire(ctx, key, offlineTTL)
	_, err := pipe.Exec(ctx)
	return err
}

// pushToUser 通过Gateway推送消息到在线用户
func pushToUser(uid int64, msg *model.Message) error {
	pushData := model.PushMsgData{
		MsgID:       msg.MsgID,
		FromUID:     strconv.FormatInt(msg.FromUID, 10),
		ToID:        strconv.FormatInt(msg.ToID, 10),
		ChatType:    msg.ChatType,
		ContentType: msg.ContentType,
		Content:     msg.Content,
		Seq:         msg.Seq,
		CreatedAt:   msg.CreatedAt,
	}

	wsMsg := model.WSMessage{
		Cmd:  model.CmdPushMsg,
		Seq:  msg.Seq,
		Data: pushData,
	}

	pushBytes, _ := json.Marshal(wsMsg)
	online := gateway.DefaultHub.PushToUser(uid, pushBytes)
	if !online {
		return saveOffline(context.Background(), uid, msg)
	}
	return nil
}

// getGroupMembers 从MongoDB获取群成员列表，并缓存到Redis
func getGroupMembers(ctx context.Context, groupID int64) []int64 {
	cacheKey := redis.GroupMembersPrefix + strconv.FormatInt(groupID, 10)

	members, err := redis.RDB.SMembers(ctx, cacheKey).Result()
	if err == nil && len(members) > 0 {
		result := make([]int64, 0, len(members))
		for _, m := range members {
			uid, _ := strconv.ParseInt(m, 10, 64)
			result = append(result, uid)
		}
		return result
	}

	type groupDoc struct {
		Members []int64 `bson:"members"`
	}
	var doc groupDoc
	err = mongo.Collection("groups").FindOne(ctx, map[string]interface{}{
		"group_id": groupID,
	}).Decode(&doc)
	if err != nil {
		log.Printf("get group doc error: %v", err)
		return nil
	}

	if len(doc.Members) > 0 {
		strMembers := make([]interface{}, 0, len(doc.Members))
		for _, uid := range doc.Members {
			strMembers = append(strMembers, strconv.FormatInt(uid, 10))
		}
		redis.RDB.SAdd(ctx, cacheKey, strMembers...)
		redis.RDB.Expire(ctx, cacheKey, 10*time.Minute)
	}

	return doc.Members
}

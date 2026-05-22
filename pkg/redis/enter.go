package redis

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
	"log"
)

var RDB *redis.Client

// 键前缀
const (
 	SessionPrefix      = "session:"       // 用户会话
 	RoutePrefix        = "route:"         // 用户路由
 	OfflinePrefix      = "offline:"       // 离线消息
 	SeqPrefix          = "seq:"           // 消息序列号
 	ReadSeqPrefix      = "read_seq:"      // 已读序列号
 	GroupMembersPrefix = "group_members:" // 群成员列表
)

func InitRedis() {
	RDB = redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.addr"),
		DB:       viper.GetInt("redis.db"),
		Password: viper.GetString("redis.password"),
		PoolSize: viper.GetInt("redis.pool_size"),
	})

	ctx := context.Background()
	if err := RDB.Ping(ctx).Err(); err != nil {
		log.Fatalln("❌ redis发送ping失败: ", err)
	}
	fmt.Println("✅ redis连接成功")
}

func CloseRedis() {
	if RDB != nil {
		_ = RDB.Close()
	}
}

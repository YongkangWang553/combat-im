package mongo

import (
	"context"
	"fmt"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"time"
)

var (
	Client   *mongo.Client
	Database *mongo.Database
)

func InitMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	opts := options.Client().ApplyURI(viper.GetString("mongodb.uri"))
	if viper.GetInt("mongodb.max_pool_size") > 0 {
		// 设置连接池的最大连接数
		opts.SetMaxPoolSize(uint64(viper.GetInt("mongodb.max_pool_size")))
	}
	username := viper.GetString("mongodb.username")
	if username != "" {
		cred := options.Credential{
			Username:   username,
			Password:   viper.GetString("mongodb.password"),
			AuthSource: "admin",
		}
		opts.SetAuth(cred)
	}

	var err error
	Client, err = mongo.Connect(ctx, opts)
	if err != nil {
		log.Fatalln("❌ 连接 MongoDB 失败:", err)
	}

	if err = Client.Ping(ctx, nil); err != nil {
		log.Fatalln("❌ MongoDB发送ping失败:", err)
	}
	Database = Client.Database(viper.GetString("mongodb.database"))
	fmt.Println("✅ 成功连接 MongoDB:", Database.Name())
}

func Collection(name string) *mongo.Collection {
	return Database.Collection(name)
}

func CloseMongo() {
	if Client != nil {
		_ = Client.Disconnect(context.Background())
	}
}

// IsDuplicateKeyError 判断错误是否为 MongoDB 的重复键错误 简单来说就是 插入了一个已经存在的msg_id
func IsDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	return mongo.IsDuplicateKeyError(err)
}

// EnsureIndexes 确保 MongoDB 中的索引存在，若不存在则创建
func EnsureIndexes() {
	ctx := context.Background()
	msgs := Collection("messages")

	/*
		对于messages集合，创建索引。
	*/
	msgs.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "msg_id", Value: 1}}, // 索引字段是msg_id，升序
		Options: options.Index().SetUnique(true),   // 设置唯一索引，确保msg_id的唯一性
	})

	msgs.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "to_id", Value: 1},
			{Key: "chat_type", Value: 1},
			{Key: "seq", Value: -1},
		}, // 复合索引，按照to_id、chat_type升序，seq降序
	})
}

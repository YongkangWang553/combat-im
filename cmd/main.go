package main

import (
	"combat-im/internal/gateway"
	"combat-im/internal/push"
	"combat-im/internal/route"
	"combat-im/pkg/jwt"
	"combat-im/pkg/kafka"
	"combat-im/pkg/mongo"
	"combat-im/pkg/mysql"
	"combat-im/pkg/redis"
	"combat-im/pkg/snowflake"
	"context"
	"embed"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var (
	//go:embed static
	staticFS embed.FS
	secret   = "server.gateway.jwt_secret"
	nodeId   = "snowflake.node_id"
)

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("../.")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalln("❌ 配置文件读取失败：", err)
	}
	fmt.Println("✅ 配置文件读取成功")
}

func main() {
	mysql.InitMySQL()

	mongo.InitMongo()
	mongo.EnsureIndexes()

	redis.InitRedis()

	kafka.InitKafkaProducer()

	jwt.InitJWT(viper.GetString(secret))

	snowflake.InitSnow(viper.GetInt64(nodeId))

	defer func() {
		mysql.CloseMySQL()
		mongo.CloseMongo()
		redis.CloseRedis()
		kafka.CloseKafkaProducer()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 开启一个默认Hub
	gateway.DefaultHub = gateway.NewHub()
	go gateway.DefaultHub.Run()

	// 开启kafka的消费者
	singleReader := kafka.NewConsumer(viper.GetString("kafka.topics.single"), viper.GetString("kafka.consumer_group"))
	groupReader := kafka.NewConsumer(viper.GetString("kafka.topics.group"), viper.GetString("kafka.consumer_group"))

	var consumerWg sync.WaitGroup
	consumerWg.Add(2)
	go func() {
		defer consumerWg.Done()
		push.ConsumeMessages(ctx, singleReader)
	}()
	go func() {
		defer consumerWg.Done()
		push.ConsumeMessages(ctx, groupReader)
	}()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	route.Setup(r, staticFS)

	server := &http.Server{
		Addr:    viper.GetString("server.gateway.port"),
		Handler: r,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务启动失败: %v\n", err)
		}
	}()

	<-ctx.Done()
	log.Println("收到退出信号，开始优雅关闭...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP服务关闭失败: %v\n", err)
	}
	if err := gateway.DefaultHub.Shutdown(shutdownCtx); err != nil {
		log.Printf("Hub关闭失败: %v\n", err)
	}
	singleReader.Close()
	groupReader.Close()
	consumerWg.Wait()
}

package kafka

import (
	"context"
	"fmt"
	"github.com/spf13/viper"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

var Producer *kafka.Writer

func InitKafkaProducer() {
	Producer = &kafka.Writer{
		Addr:         kafka.TCP(viper.GetStringSlice("kafka.brokers")...),
		Balancer:     &kafka.LeastBytes{},   // 简单来说是指定了消息发送到哪个分区。LeastBytes表示将消息发送到当前负载最小的分区。
		BatchSize:    100,                   // 批量发送的消息数量，达到这个数量后会触发一次发送。
		BatchTimeout: 10 * time.Millisecond, // 批量发送的时间间隔，即使BatchSize未达到，也会在这个时间后触发一次发送。
		RequiredAcks: kafka.RequireAll,      // 指定消息发送的确认级别，RequireAll表示需要所有副本都确认收到消息后才算发送成功。
		Compression:  kafka.Snappy,          // 指定消息压缩算法，Snappy是一种高效的压缩算法，可以减少网络传输的数据量，提高性能。
	}
	fmt.Println("✅ Kafka生产者初始化成功")
}

func Produce(ctx context.Context, topic string, key []byte, value []byte) error {
	err := Producer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   key,
		Value: value,
	})
	if err != nil {
		log.Println("⚠️ Kafka生产者发送消息失败: ", err)
		return err
	}
	return nil
}

func CloseKafkaProducer() {
	if Producer != nil {
		Producer.Close()
	}
}

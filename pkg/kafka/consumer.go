package kafka

import (
	"github.com/segmentio/kafka-go"
	"github.com/spf13/viper"
	"time"
)

type Reader = kafka.Reader
type Message = kafka.Message

func NewConsumer(topic string, groupID string) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers:        viper.GetStringSlice("kafka.brokers"),
		Topic:          topic,       // 订阅的主题
		GroupID:        groupID,     // 消息消费组ID，多个消费者可以使用相同的GroupID来实现负载均衡
		MinBytes:       1,           // 每次从Kafka拉取的最小数据量，单位是字节
		MaxBytes:       10e6,        // 每次从Kafka拉取的最大数据量，单位是字节 此时的值表示每次从Kafka拉取的最大数据量为10MB
		CommitInterval: time.Second, // 自动提交偏移量的时间间隔，单位是秒 todo?对偏移量的理解模糊
		/*
			消息在分区中是右侧进入的
				offset是Kafka中用来标识消息位置的一个数字，每个消息在Kafka中都有一个唯一的offset。
				消费者通过提交offset来告诉Kafka它已经成功处理了哪些消息，以便Kafka可以在消费者重启或重新分配分区时正确地从上次提交的offset继续消费。
			    常用的策略有三种：earliset、latest、specific
					- earliest：从最早的消息开始消费，即从offset为0的位置开始消费。这意味着消费者会处理所有现有的消息，直到达到最新的消息。
					- latest：  从最新的消息开始消费，即从当前的offset位置开始消费。这意味着消费者只会处理在它启动后发布的消息，而不会处理之前已经存在的消息。
					- specific：从指定的offset位置开始消费。这允许消费者从任意位置开始消费消息，而不仅仅是最早或最新的位置。
		*/
		StartOffset: kafka.LastOffset,
	})
}

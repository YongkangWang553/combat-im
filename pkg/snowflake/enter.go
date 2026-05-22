package snowflake

import (
	"fmt"
	sf "github.com/bwmarrin/snowflake"
	"log"
	"sync"
)

/*
fatal 和 panic 的区别：
	fatal会调用os.Exit(1)，直接退出程序，不会执行defer语句。
	panic会引发一个运行时错误，可以被recover捕获，允许程序继续执行defer语句。
*/

var (
	node *sf.Node
	once sync.Once
)

func InitSnow(nodeID int64) {
	once.Do(func() {
		var err error
		node, err = sf.NewNode(nodeID)
		if err != nil {
			log.Panic("❌ 初始化雪花算法失败: ", err)
		}
	})
	fmt.Println("✅ 初始化雪花算法成功")
}

func GenerateSnow() string {
	if node == nil {
		log.Panic("❌ 雪花算法未初始化")
	}
	return node.Generate().String()
}

func GenerateSnowInt64() int64 {
	if node == nil {
		log.Panic("❌ 雪花算法未初始化")
	}
	return node.Generate().Int64()
}

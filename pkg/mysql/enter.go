package mysql

import (
	"combat-im/internal/model"
	"fmt"
	"github.com/spf13/viper"
	mysqlDriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

var DB *gorm.DB

func InitMySQL() {
	// 若数据库不存在则创建
	dsnNoDB := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8mb4&parseTime=True&loc=Local",
		viper.GetString("mysql.user"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetInt("mysql.port"),
	)
	initDB, err := gorm.Open(mysqlDriver.Open(dsnNoDB), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold: 1 * time.Second, // 慢 SQL 阈值
			},
		),
	})
	if err != nil {
		log.Fatalln("连接MySQL失败：", err)
	}
	if err := initDB.Exec("CREATE DATABASE IF NOT EXISTS " + viper.GetString("mysql.database") + " DEFAULT CHARSET utf8mb4").Error; err != nil {
		log.Fatalln("创建数据库失败：", err)
	}
	rawDB, _ := initDB.DB() // raw：原始的
	if rawDB != nil {
		_ = rawDB.Close()
	}

	// 连接到指定数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		viper.GetString("mysql.user"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetInt("mysql.port"),
		viper.GetString("mysql.database"),
	)
	DB, err = gorm.Open(mysqlDriver.Open(dsn), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold: 1 * time.Second, // 慢 SQL 阈值
			},
		),
	})
	if err != nil {
		log.Fatalln("连接MySQL失败：", err)
	}
	sqlDB, _ := DB.DB()
	// 设置最大连接数 -> 连接池中最多有几个连接
	sqlDB.SetMaxOpenConns(viper.GetInt("mysql.max_open_conns"))
	// 设置最大空闲连接数 -> 没人用连接池时，连接池中保持几个连接
	sqlDB.SetMaxIdleConns(viper.GetInt("mysql.max_idle_conns"))
	// 设置连接的最大生命周期，0表示无限制 -> 一个连接最多活多久
	sqlDB.SetConnMaxLifetime(time.Duration(viper.GetInt("mysql.max_conn_lifetime")) * time.Minute)

	if err = sqlDB.Ping(); err != nil {
		log.Fatalln("MySQL发送ping失败: ", err)
	}

	if err := DB.AutoMigrate(&model.User{}, &model.Group{}, &model.GroupMember{}); err != nil {
		log.Fatalln("MySQL迁移表失败: ", err)
	}

	fmt.Println("✅ MySQL连接成功！")
}

func CloseMySQL() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err == nil {
			_ = sqlDB.Close()
			fmt.Println("✅ MySQL连接已关闭")
			return
		}
	}
	fmt.Println("❌ MySQL连接关闭失败")
}

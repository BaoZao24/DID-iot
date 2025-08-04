package main

import (
	"iot-did-server/api"
	"iot-did-server/models"
	"iot-did-server/utils"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config, err := utils.LoadConfig(".")
	if err != nil {
		log.Fatal("无法加载配置:", err)
	}

	// 初始化数据库
	db, err := models.InitDB(config)
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
	}

	// 初始化区块链客户端
	blockchainClient, err := utils.InitBlockchainClient(config)
	if err != nil {
		log.Fatal("区块链客户端初始化失败:", err)
	}

	// 创建Gin路由
	router := gin.Default()

	// 设置路由
	api.SetupRouter(router, db, blockchainClient)

	// 启动服务器
	log.Printf("服务器启动在 %s", config.ServerAddress)
	router.Run(config.ServerAddress)
}

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	server "github.com/nats-io/nats-server/v2/server"
)

func main() {
	go startNATS()
	startAPI()
}

func startAPI() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	r.POST("/greed", func(ctx *gin.Context) {
		name := ctx.Query("name")
		if name == "" {
			name = "Guest"
		}
		ctx.JSON(200, gin.H{
			"message": "Hello " + name,
		})
	})
	r.Run(":9090")
}

func startNATS() {

	// 配置 NATS Server
	opts := &server.Options{
		Port: 9990, // NATS 默认端口
		// 其他可选配置
		JetStream: true, // 如果需要消息持久化
		// 开启日志
		Debug:   true,  // 打印调试日志（包含连接、订阅、发布）
		Trace:   true,  // 打印协议级别的收发内容
		NoLog:   false, // 允许日志输出
		Logtime: true,  // 打印日志时间戳
	}

	// 创建 server 实例
	s, err := server.NewServer(opts)
	if err != nil {
		log.Fatal(err)
	}

	// 启用标准输出日志
	s.ConfigureLogger()

	// 客户端设备连接回调
	// 通过监听客户端连接数的变化来检测连接/断开
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		
		var lastClientCount int
		for range ticker.C {
			currentCount := s.NumClients()
			if currentCount != lastClientCount {
				if currentCount > lastClientCount {
					log.Printf("[NATS] Device connected - Total clients: %d", currentCount)
				} else {
					log.Printf("[NATS] Device disconnected - Total clients: %d", currentCount)
				}
				lastClientCount = currentCount
			}
		}
	}()

	// 启动 server
	go s.Start()

	// 等待 server 就绪
	if !s.ReadyForConnections(10 * time.Second) {
		log.Fatal("NATS Server did not start")
	}

	fmt.Println("Embedded NATS Server started on port 9990")

	// NATS Server 已通过 ReadyForConnections() 返回为就绪，
	// 因此不需要额外的 sleep 等待。直接启动客户端事件监控。
	// 这样更可靠且不依赖任意的等待时间。
	setupClientEventMonitoring(s)

}

// setupClientEventMonitoring 设置客户端事件监听
func setupClientEventMonitoring(s *server.Server) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastClientCount int
	for range ticker.C {
		currentCount := s.NumClients()
		if currentCount != lastClientCount {
			if currentCount > lastClientCount {
				log.Printf("[NATS Callback] 📱 Device connected - Total clients: %d", currentCount)
				// 这里可以调用您的业务逻辑，例如数据库记录、消息通知等
				onDeviceConnected(currentCount)
			} else if currentCount < lastClientCount {
				log.Printf("[NATS Callback] 📱 Device disconnected - Total clients: %d", currentCount)
				// 这里可以调用您的业务逻辑，例如数据库记录、消息通知等
				onDeviceDisconnected(currentCount)
			}
			lastClientCount = currentCount
		}
	}
}

// onDeviceConnected 设备连接成功的业务逻辑回调
func onDeviceConnected(totalClients int) {
	log.Printf("[Callback] Device connected successfully!")
	log.Printf("[Callback] Current total connections: %d", totalClients)
	// TODO: 添加您的业务逻辑
	// - 记录连接日志到数据库
	// - 发送连接通知
	// - 更新在线状态
	// - 等等
}

// onDeviceDisconnected 设备断开连接的业务逻辑回调
func onDeviceDisconnected(totalClients int) {
	log.Printf("[Callback] Device disconnected!")
	log.Printf("[Callback] Current total connections: %d", totalClients)
	// TODO: 添加您的业务逻辑
	// - 记录断开日志到数据库
	// - 清理设备资源
	// - 更新在线状态
	// - 等等
}

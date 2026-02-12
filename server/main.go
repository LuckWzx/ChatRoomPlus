package main

import (
	DB "chatroomPlus/DB/sqlCache"
	"chatroomPlus/common"
	"chatroomPlus/server/ClientHandle"
	"fmt"
	"net"
	"sync"
)

var (
	initErr error // 初始化错误信息
)

func init() {
	//数据库初始化
	initErr = DB.InitDB()
}

func main() {
	// 创建服务器
	server := &common.Server{
		Clients: sync.Map{},
	}

	if initErr != nil {
		fmt.Println("server/main数据库初始化失败..........................")
	}
	fmt.Println("server/main完成数据库初始化..............................")
	// 监听端口
	listener, err := net.Listen("tcp", "0.0.0.0:8888")
	if err != nil {
		fmt.Println("服务器启动失败:", err)
		return
	}

	defer func() {
		//系统监听关闭
		listener.Close()
		//数据库资源释放，数据库关闭
		DB.Cleanup()
	}()

	fmt.Println("服务器已启动，等待客户端连接...")

	// 接收客户端连接
	for {
		conn, err2 := listener.Accept()
		if err2 != nil {
			fmt.Println("接受连接失败:", err2)
			continue
		}
		fmt.Printf("客户端[%s]已连接\n", conn.RemoteAddr())
		go ClientHandle.HandleClientRequest(conn, server)
	}
}

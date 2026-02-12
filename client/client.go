package main

import (
	"bufio"
	"chatroomPlus/DB/userInfo"
	"chatroomPlus/utils"
	"fmt"
	"net"
	"os"
)

func main() {
	//net.TCPAddr{}
	//net.TCPConn{}
	//net.TCPListener{}

	// 获取用户名
	var username, password string
	// 连接到服务器
	conn, err := net.Dial("tcp", "127.0.0.1:8888")
	if err != nil {
		fmt.Println("连接服务器失败:", err)
		os.Exit(1)
	}
	defer conn.Close()
	//用户注册
	RegisterUser := utils.Register()
	if RegisterUser.Username != "" && RegisterUser.Password != "" {
		UserRegister := userInfo.UserRequest{UserInfo: RegisterUser, RequestType: userInfo.Register}
		utils.DeliverMessage(UserRegister, conn)
	}

	//用户登录
	username, password = utils.Login()
	var userLogin = userInfo.User{
		Username: username,
		Password: password,
	}
	UserLogin := userInfo.UserRequest{UserInfo: userLogin, RequestType: userInfo.Login}
	utils.DeliverMessage(UserLogin, conn)

	// 启动接收消息的协程
	go receiveMessages(conn)

	// 发送消息
	fmt.Println("连接到服务器！输入 'exit' 退出，输入check可以显示展示在线用户")
	fmt.Println("输入private进行用户私聊")
	var msg = userInfo.UserRequest{RequestType: userInfo.Content}
	for {
		fmt.Print("> ")
		message := utils.ReadLine()
		if message == "exit" {
			msg.ChatContent = message
			utils.DeliverMessage(msg, conn)
			break
		}
		msg.ChatContent = message
		utils.DeliverMessage(msg, conn)
	}
}

// receiveMessages 从服务器接收消息并打印
func receiveMessages(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("与服务器连接断开")
			os.Exit(0)
		}
		fmt.Print(utils.TrimNewLine(message) + "\n")
	}
}

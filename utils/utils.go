package utils

import (
	"bufio"
	"chatroomPlus/DB/userInfo"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
)

// ReadLine 从标准输入读取一行
func ReadLine() string {

	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("utils包用户退出")
		return ""
	}
	return strings.TrimSpace(line)
}

// TrimNewLine 去掉字符串末尾的换行符
func TrimNewLine(s string) string {
	return strings.TrimRight(s, "\n")
}

// Register 用户注册
func Register() (user userInfo.User) {
	fmt.Println("-----------------------注册------------------------------")
	fmt.Println("如果已注册，输入‘已注册’跳过注册.")
	for {
		fmt.Println("请输入用户名")
		username := ReadLine()
		if username == "已注册" {
			return user
		}
		if IsNotEmpty(username) {
			user.Username = username
			break
		} else {
			continue
		}
	}
	for {
		fmt.Println("请输入密码")
		password := ReadLine()
		if IsNotEmpty(password) {
			user.Password = password
			break
		} else {
			continue
		}
	}
	return user

}

// Login 用户输入
func Login() (username string, password string) {
	fmt.Println("-----------------------登录-------------------------------")
	var flag = true
	for flag {
		fmt.Print("请输入您的网名:")
		username = ReadLine()
		if !IsNotEmpty(username) {
			continue
		}
		flag = false
	}
	flag = true
	for flag {
		fmt.Print("请输入您的密码: ")
		password = ReadLine()
		if !IsNotEmpty(password) {
			continue
		}
		flag = false
	}
	return username, password

}

func IsNotEmpty(input string) bool {
	if input == "" {
		fmt.Println("输入为空，请从新输入！")
		return false
	}
	return true
}

func DeliverMessage(msg userInfo.UserRequest, conn net.Conn) {
	//核心步骤，将user结构体序列化位JSON字节流
	msgJson, err := json.Marshal(msg)
	if err != nil {
		fmt.Println("utils包序列化用户信息失败:", err)
		os.Exit(1)
	}
	// 发送用户名到服务器
	_, err = conn.Write(append(msgJson, '\n'))
	if err != nil {
		fmt.Println("utils包发送用户或消息失败:", err)
		os.Exit(1)
	}
}

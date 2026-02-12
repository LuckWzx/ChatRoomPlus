package ClientHandle

import (
	"bufio"
	DB "chatroomPlus/DB/sqlCache"
	cmd "chatroomPlus/DB/sqlCommand"
	"chatroomPlus/DB/userInfo"
	"chatroomPlus/common"
	"encoding/json"
	"fmt"
	"net"
)

// HandleClientRequest 处理单个客户端的请求（注册/登录）
// 注意：函数首字母小写（仅包内可见），符合Go的命名规范
func HandleClientRequest(conn net.Conn, server *common.Server) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	var currentUser userInfo.User // 记录当前登录成功的用户
	var client *common.Client
	for scanner.Scan() {
		// 读取客户端发送的JSON字节
		data := scanner.Bytes()
		if len(data) == 0 {
			continue
		}

		// 1. 解析客户端发送的请求（包含Action+User）
		var req userInfo.UserRequest
		err := json.Unmarshal(data, &req)
		if err != nil {
			fmt.Printf("客户端[%s]解析请求失败：%v\n", conn.RemoteAddr(), err)
			// 向客户端返回错误提示
			conn.Write([]byte("解析请求失败，请检查格式\n"))
			continue
		}
		// 2. 根据Action分支处理：注册/登录
		switch req.RequestType {
		case userInfo.Register:
			// 处理注册逻辑
			handleRegister(conn, req.UserInfo)
		case userInfo.Login:
			// 处理登录逻辑，返回是否登录成功
			loginSuccess := handleLogin(conn, req.UserInfo)
			if loginSuccess {
				currentUser = req.UserInfo // 记录登录成功的用户
				// 登录成功后添加客户端到服务器
				if server.AddClient(conn, currentUser.Username) {
					// 启动处理客户端消息的协程
					value, _ := server.Clients.Load(currentUser.Username)
					client = value.(*common.Client)
					//go server.ProcessClient(client)
				}
			} else {
				conn.Write([]byte("程序退出\n"))
				return
			}
		case userInfo.Content:
			fmt.Println("clienthandl包下，开始广播消息。。。。。。。。。。。。。。。。。。。。。。。。。。。。。。。", currentUser.Username)
			server.ProcessClient(req.ChatContent, client)
			//server.Broadcast(req.ChatContent, client)

		default:
			fmt.Printf("客户端[%s]未知操作类型：%s\n", conn.RemoteAddr(), req.RequestType)
			conn.Write([]byte("未知操作类型，仅支持register/login\n"))
		}
	}

	// 客户端断开连接后，从服务器移除
	if currentUser.Username != "" {
		var client = common.Client{Conn: conn, Name: currentUser.Username}
		server.RemoveClient(&client)
		fmt.Printf("客户端[%s](%s)已断开连接\n", conn.RemoteAddr(), currentUser.Username)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("客户端[%s]读取数据失败：%v\n", conn.RemoteAddr(), err)
	}
}

// handleRegister 处理用户注册
func handleRegister(conn net.Conn, user userInfo.User) {
	// 1. 先检查用户是否已存在
	existUser := DB.QueryUserByName(user.Username, cmd.SelectUser)
	if existUser.Username != "" { // 用户名已存在
		fmt.Printf("客户端[%s]注册失败：用户名%s已存在\n", conn.RemoteAddr(), user.Username)
		conn.Write([]byte("用户名已注册，输入‘已注册’跳过注册\n"))
		return
	}

	//fmt.Println(user, ".................................................插入用户")
	// 2. 执行插入操作
	success := DB.InsertUser(user, cmd.InsertUser)
	if success {
		fmt.Printf("客户端[%s]注册成功：用户名%s\n", conn.RemoteAddr(), user.Username)
		conn.Write([]byte("注册成功，请登录\n"))
	} else {
		fmt.Printf("客户端[%s]注册失败：用户名%s插入数据库失败\n", conn.RemoteAddr(), user.Username)
		conn.Write([]byte("注册失败，请重试\n"))
	}
}

// handleLogin 处理用户登录（校验密码）
func handleLogin(conn net.Conn, user userInfo.User) bool {
	// 1. 查询用户信息
	existUser := DB.QueryUserByName(user.Username, cmd.SelectUser)
	if existUser.Username == "" { // 用户名不存在
		fmt.Printf("客户端[%s]登录失败：用户名%s不存在\n", conn.RemoteAddr(), user.Username)
		conn.Write([]byte("用户名不存在\n"))
		return false
	}

	// 2. 校验密码
	if existUser.Password != user.Password {
		fmt.Printf("客户端[%s]登录失败：用户名%s密码错误\n", conn.RemoteAddr(), user.Username)
		conn.Write([]byte("用户名或密码错误\n"))
		return false
	}

	// 3. 登录成功
	fmt.Printf("客户端[%s]登录成功：用户名%s\n", conn.RemoteAddr(), user.Username)
	conn.Write([]byte("登录成功，进入聊天室\n"))
	return true
}

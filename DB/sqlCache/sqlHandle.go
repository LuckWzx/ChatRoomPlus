package sqlCache

import (
	"chatroomPlus/DB/userInfo"
	"database/sql"
	"fmt"
)

// 获取预处理语句（懒加载：有则复用，无则创建）
func getStmt(sqlStr string) (*sql.Stmt, error) {
	// 加锁保证并发安全
	stmtMu.Lock()
	defer stmtMu.Unlock()
	if db == nil {
		return nil, fmt.Errorf("数据库连接未初始化（db为nil）")
	}

	// 缓存中存在则直接返回
	if stmt, ok := stmtCache[sqlStr]; ok {
		return stmt, nil
	}

	// 缓存中不存在则创建
	stmt, err := db.Prepare(sqlStr)
	if err != nil {
		return nil, err
	}
	// 存入缓存
	stmtCache[sqlStr] = stmt
	return stmt, nil
}

// QueryUserByName 根据用户姓名查询用户
func QueryUserByName(name string, sqlStr string) (user userInfo.User) {
	//SelectUser string = "SELECT password FROM user_info WHERE username = ?"
	// 获取预处理语句（首次创建，后续复用）
	stmt, err := getStmt(sqlStr)
	if err != nil {
		fmt.Printf("获取预处理语句失败：%v\n", err)
		return user
	}
	rows, err := stmt.Query(name)
	if err != nil {
		fmt.Printf("查询失败：%v\n", err)
		return user
	}
	defer rows.Close()

	fmt.Printf("\n查询姓名为%v的用户：\n", name)
	for rows.Next() {
		var id int
		var username, password string
		err = rows.Scan(&id, &username, &password)
		if err != nil {
			fmt.Printf("扫描数据失败：%v\n", err)
			continue
		}
		user.Username = name
		user.Password = password
		fmt.Printf("ID：%d，姓名：%s，密码：%s\n", id, name, password)
	}

	if err = rows.Err(); err != nil {
		fmt.Printf("遍历结果集失败：%v\n", err)
	}
	return user
}

// InsertUser 插入用户
func InsertUser(user userInfo.User, sqlStr string) bool {
	// 获取预处理语句（首次创建，后续复用）
	stmt, err := getStmt(sqlStr)
	if err != nil {
		fmt.Printf("获取预处理语句失败：%v\n", err)
		return false
	}
	//defer stmt.Close()
	_, err = stmt.Exec(user.Username, user.Password)
	if err != nil {
		fmt.Printf("用户添加失败, err:%v\n", err)
		return false
	}
	return true

}

// Cleanup 清理所有预处理语句和数据库连接
func Cleanup() {
	stmtMu.Lock()
	defer stmtMu.Unlock()

	// 关闭所有缓存的预处理语句
	for _, stmt := range stmtCache {
		_ = stmt.Close()
	}
	// 清空缓存
	stmtCache = make(map[string]*sql.Stmt)

	if db != nil {
		_ = db.Close()
	}
	fmt.Println("sqlHandle所有资源已释放")
}

package sqlCache

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"sync"
	"time"
)

var (
	db *sql.DB
	// 预处理语句缓存池 + 互斥锁（保证并发安全）
	stmtCache = make(map[string]*sql.Stmt)
	stmtMu    sync.Mutex
)

func InitDB() (err error) {
	dsn := "root:11235813@tcp(118.31.10.161:3306)/demo_ecommerce"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	err = db.Ping()
	if err != nil {
		return err
	}
	db.SetConnMaxLifetime(time.Second * 300)
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)
	return nil
}

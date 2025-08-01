package db

import (
	"database/sql"
	"fmt"
	"log"
)

// 数据库连接信息参数
const (
	USERNAME = "root"      //mysql账号用户名
	PASSWORD = "rootroot"  //mysql账号密码
	NETWORK  = "tcp"       //连接方式
	SERVER   = "127.0.0.1" //ip
	PORT     = 3306        //port
	DATABASE = "mysql"     //库名
)

// 用于信息传输的结构体数据
type AddResult struct {
	result int
}

// 数据库相关函数
func GetDBConnect() (*sql.DB, error) {
	conn := fmt.Sprintf("%s:%s@%s(%s:%d)/%s", USERNAME, PASSWORD, NETWORK, SERVER, PORT, DATABASE)
	//获取DB连接驱动
	db, err := sql.Open("mysql", conn)
	if err != nil {
		log.Println("do connect db error:", err.Error())
	}
	return db, err
}

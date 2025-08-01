package main

import (
	"a02/db"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
	r.POST("/addTwoNumber", func(c *gin.Context) {
		// 接口参数获取
		number01 := c.PostForm("number1")
		number02 := c.PostForm("number2")
		sum := number01 + number02

		// 接口参数获取
		//params := c.Request.URL.Query()
		//log.Println("Params:", params)
		//调用数据库函数
		resultFlag := saveResult(sum)
		if true == resultFlag {
			//接口返回数据组装
			c.JSON(http.StatusOK, gin.H{
				"message": "Data saved successfully",
			})
		} else {
			c.JSON(http.StatusExpectationFailed, gin.H{
				"message": "Data saved failed!",
			})
		}
	})
	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}

func saveResult(result int) bool {
	var flag bool = false
	// Connect to the database
	db, err := db.GetDBConnect()

	//操作成功返回true，保存出错打印错误返回false
	_, err = db.Exec("INSERT INTO add_result_tab (`result`) VALUES (?)", result)
	if err != nil {
		log.Println("do saveUser error:", err.Error())
		flag = false
	}

	flag = true

	defer db.Close()

	// Make sure the connection is available
	err = db.Ping()
	if err != nil {
		log.Println("do db.Ping() error:", err.Error())
	}

	return flag
}

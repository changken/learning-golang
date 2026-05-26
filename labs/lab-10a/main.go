package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// in-memory store（取代 DB，專注在 Gin 語法）
var users = []User{
	{ID: 1, Name: "Ken", Email: "ken@example.com"},
	{ID: 2, Name: "Gary", Email: "gary@example.com"},
}
var nextID = 3

// TODO 1: 實作 getUsers handler
// 回傳所有 users，HTTP 200，JSON 格式
// 提示：c.JSON(http.StatusOK, users)
func getUsers(c *gin.Context) {
	c.JSON(http.StatusOK, users)
}

// TODO 2: 實作 getUserByID handler
// 從 URL 取得 :id 參數，找到對應 user 回傳
// 找不到回傳 404 + {"error": "user not found"}
// 提示：c.Param("id")，strconv.Atoi(idStr)
func getUserByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for _, u := range users {
		if u.ID == id {
			c.JSON(http.StatusOK, u)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
}

// TODO 3: 實作 createUser handler
// 從 request body 解析 JSON 到 User struct
// 指派新的 ID，加入 users slice，回傳 201 + 新 user
// 提示：c.ShouldBindJSON(&user)
func createUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.ID = nextID
	nextID++
	users = append(users, user)

	c.JSON(http.StatusCreated, users)
}

// TODO 4: 實作 deleteUser handler
// 找到對應 :id 的 user，從 slice 移除，回傳 204 No Content
// 找不到回傳 404
func deleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i, u := range users {
		if u.ID == id {
			// 從 slice 移除第 i 個元素
			users = append(users[:i], users[i+1:]...)
			c.Status(http.StatusNoContent)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
}

func main() {
	// TODO 5: 建立 Gin router（含 logger + recovery middleware）
	r := gin.Default()

	// TODO 6: 註冊四個路由
	r.GET("/users", getUsers)
	r.GET("/users/:id", getUserByID)
	r.POST("/users", createUser)
	r.DELETE("/users/:id", deleteUser)

	// TODO 7: 啟動 server 在 :8080
	r.Run(":8080")
}

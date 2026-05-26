package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// TODO 1: 補上 JSON struct tags（讓 JSON key 變成小寫
// snake_case）
// 提示：`json:"field_name"`
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type Response struct {
	Message string `json:"message"`
	User    User   `json:"user"`
}

// Middleware：logging（已完成，觀察寫法）
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s\n", r.Method, r.URL.Path)
		next(w, r)
	}
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// TODO 2: 設定 response Content-Type 為
	//application/json
	w.Header().Set("content-type", "application/json")

	var user User
	// TODO 3: 從 r.Body 解碼 JSON 到 user 變數
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON"})
		return
	}

	resp := Response{
		Message: "User created!",
		User:    user,
	}

	// TODO 4: 把 resp 編碼成 JSON 寫入 w
	json.NewEncoder(w).Encode(resp)
}

func main() {
	// TODO 5: 用 loggingMiddleware 包住 createUserHa
	//再註冊路由
	http.HandleFunc("/users", loggingMiddleware(createUserHandler))

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

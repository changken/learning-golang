package main

import (
	"fmt"
	"net/http"
)

// TODO 1: 實作 helloHandler
// 只允許 GET，回傳 "Hello, Go!"
// 其他 method 回傳 405 Method Not Allowed
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintf(w, "Hello Go!")
}

// TODO 2: 實作 pingHandler，不管什麼 method 都回傳
// "pong"
func pingHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "pong")
}

func main() {
	// TODO 3: 註冊兩個路由
	// GET /hello → helloHandler
	// GET /ping  → pingHandler
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/ping", pingHandler)

	fmt.Println("Server running on http://localhost:8080")

	// TODO 4: 啟動 server，監聽 :8080
	// 提示：http.ListenAndServe 回傳 error，記得處理
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}

package main

import "fmt"

// TODO 1: 定義一個函式 add，接收兩個 int，回傳一個 int
func add(a int, b int) int {
	  return a + b
}

// TODO 2: 定義一個函式 greet，接收 string 名字，回傳
//string
func greet(name string) string {
	  return "Hello, " + name + "!"
}

func main() {
	  // TODO 3: 用 := 宣告變數 result，存放 add(3, 7)
	  result := add(3, 7)

	  // TODO 4: 用 := 宣告變數 msg，存放 greet("Gopher
//的結果
	  msg := greet("Gopher")

	  fmt.Println(result)
	  fmt.Println(msg)
}
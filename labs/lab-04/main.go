package main

import (
	"errors"
	"fmt"
)

// TODO 1: 定義 divide 函式
// 接收 a, b float64，回傳 (float64, error) 兩個值
func divide(a, b float64) (float64, error) {
	// TODO 2: 如果 b == 0，回傳 0 和一個 error
	// 提示：errors.New("cannot divide by zero")
	if b == 0 {
		return 0, errors.New("cannot divide by zero") //傳結果，error 給 nil
	}
	return a / b, nil
}

func main() {
	// TODO 4: 呼叫 divide(10, 2)，用 result, err
	//接住兩個回傳值
	result, err := divide(10, 2)

	// TODO 5: 檢查 err，若不是 nil 就印出錯誤並 retu
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("10 / 2 =", result)

	// TODO 6: 再呼叫一次 divide(5, 0)，同樣處理 erro
	result2, err := divide(5, 0)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("5 / 0 =", result2)
}

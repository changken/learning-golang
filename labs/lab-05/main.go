package main

import (
	"fmt"
	// TODO 1: 匯入 sync 和 time 套件
	"sync"
	"time"
)

func process(name string, wg *sync.WaitGroup) {
	// TODO 2: 函式結束時通知 WaitGroup（用
	//defer，確保一定執行）
	// 提示：defer wg.___()
	defer wg.Done()

	fmt.Println(name, "started")
	time.Sleep(time.Millisecond * 100) // 模擬工作
	fmt.Println(name, "done")
}

func main() {
	// TODO 3: 宣告一個 WaitGroup
	var wg sync.WaitGroup

	tasks := []string{"Task-A", "Task-B", "Task-C"}

	for _, name := range tasks {
		// TODO 4: 每啟動一個 goroutine 前，告訴
		wg.Add(1)

		// TODO 5: 用 go 關鍵字讓 process 在背景
		// 注意：name 要用區域變數傳入，避免 clos
		n := name
		go process(n, &wg)
	}

	// TODO 6: 等待所有 goroutine 完成
	wg.Wait()
	fmt.Println("All done!")
}

package main

import (
	"fmt"
	"sync"
)

func producer(ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	items := []string{"apple", "banana", "cherry"}
	for _, item := range items {
		// TODO 1: 把 item 送進 channel
		ch <- item
		fmt.Println("Sent:", item)
	}
	// TODO 2: 送完後關閉 channel
	close(ch)
}

func consumer(ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO 3: 用 range 從 channel 持續讀取，直到 cha
	//被關閉
	for msg := range ch {
		fmt.Println("Received:", msg)
	}
}

func main() {
	// TODO 4: 建立一個 string 類型的 channel（unbuff
	// 提示：make(chan string)
	ch := make(chan string)

	var wg sync.WaitGroup
	wg.Add(2)

	// TODO 5: 用 go 啟動 producer 和 consumer
	go producer(ch, &wg)
	go consumer(ch, &wg)

	wg.Wait()
	fmt.Println("Pipeline done!")
}

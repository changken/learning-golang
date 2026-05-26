package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

type Task struct {
	ID   int
	Name string
	Done bool
}

// in-memory store
var tasks []Task
var nextID = 1

// TODO 1: 實作 listCmd
// 印出所有 tasks，格式：[x] 1. task name 或 [ ] 1. task name
// 提示：cobra.Command{Use: "list", Short: "...", Run: func(cmd, args){...}}
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		if len(tasks) == 0 {
			fmt.Println("No tasks yet.")
			return
		}
		for _, t := range tasks {
			status := "[ ]"
			if t.Done == true {
				status = "[x]"
			}
			fmt.Printf("%s %d. %s\n", status, t.ID, t.Name)
		}
	},
}

// TODO 2: 實作 addCmd
// 從 --name flag 取得 task 名稱，加入 tasks slice
// 提示：cmd.Flags().StringP("name", "n", "", "Task name")
var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task",
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			fmt.Println("Error: --name is required")
			os.Exit(1)
		}
		task := Task{ID: nextID, Name: name, Done: false}
		nextID++
		tasks = append(tasks, task)
		fmt.Printf("Added task %d: %s\n", task.ID, task.Name)
	},
}

// TODO 3: 實作 doneCmd
// 從 --id flag 取得 task ID，將對應 task 的 Done 設為 true
// 找不到印出 "task not found"
var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Mark a task as done",
	Run: func(cmd *cobra.Command, args []string) {
		idStr, _ := cmd.Flags().GetString("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			fmt.Println("Error: --id must be a number")
			os.Exit(1)
		}

		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Done = true
				fmt.Printf("Task %d marked as done!\n", id)
				return
			}
		}
		fmt.Println("task not found")
	},
}

// rootCmd 是 CLI 的進入點
var rootCmd = &cobra.Command{
	Use:   "tasks",
	Short: "A simple task manager CLI",
}

func main() {
	// TODO 4: 幫 addCmd 加上 --name flag（shorthand "n"，預設空字串）
	// 提示：addCmd.Flags().StringP("name", "n", "", "Task name")
	addCmd.Flags().StringP("name", "n", "", "Task name")

	// TODO 5: 幫 doneCmd 加上 --id flag（shorthand "i"，預設空字串）
	doneCmd.Flags().StringP("id", "i", "", "Task ID")

	// TODO 6: 把三個子命令加入 rootCmd
	// 提示：rootCmd.AddCommand(...)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(doneCmd)

	// TODO 7: 執行 rootCmd，處理 error
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

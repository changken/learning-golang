package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"done"`
}

var tasks []Task
var nextID = 1

const dbFile = "tasks.json"

// saveTasks 將 tasks 儲存到 JSON 檔案
func saveTasks() {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Error encoding tasks:", err)
		return
	}
	err = os.WriteFile(dbFile, data, 0644)
	if err != nil {
		fmt.Println("Error saving tasks:", err)
	}
}

// loadTasks 從 JSON 檔案讀取 tasks
func loadTasks() {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return
	}

	data, err := os.ReadFile(dbFile)
	if err != nil {
		fmt.Println("Error reading tasks:", err)
		return
	}

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Error parsing tasks:", err)
		return
	}

	// 找出目前最大的 ID，確保下一個 ID 是正確的
	for _, t := range tasks {
		if t.ID >= nextID {
			nextID = t.ID + 1
		}
	}
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		loadTasks()
		if len(tasks) == 0 {
			fmt.Println("No tasks yet.")
			return
		}
		for _, t := range tasks {
			status := "[ ]"
			if t.Done {
				status = "[x]"
			}
			fmt.Printf("%s %d. %s\n", status, t.ID, t.Name)
		}
	},
}

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new task",
	Run: func(cmd *cobra.Command, args []string) {
		loadTasks()
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			fmt.Println("Error: --name is required")
			os.Exit(1)
		}

		task := Task{ID: nextID, Name: name, Done: false}
		tasks = append(tasks, task)
		nextID++

		saveTasks()
		fmt.Printf("Added task %d: %s\n", task.ID, task.Name)
	},
}

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Mark a task as done",
	Run: func(cmd *cobra.Command, args []string) {
		loadTasks()
		idStr, _ := cmd.Flags().GetString("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			fmt.Println("Error: --id must be a number")
			os.Exit(1)
		}

		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Done = true
				saveTasks()
				fmt.Printf("Task %d marked as done!\n", id)
				return
			}
		}
		fmt.Println("task not found")
	},
}

var rootCmd = &cobra.Command{
	Use:   "tasks",
	Short: "A simple task manager CLI",
}

func main() {
	addCmd.Flags().StringP("name", "n", "", "Task name")
	doneCmd.Flags().StringP("id", "i", "", "Task ID")

	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(doneCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

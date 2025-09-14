package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID      int64   `json:"id"`
	Content string  `json:"content"`
	Status  string  `json:"status"`
	DueDate *string `json:"dueDate"`
}

func LoadTasks() ([]Task, error) {
	file, err := os.ReadFile(DATA)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
	}
	var tasks []Task
	unmarshalErr := json.Unmarshal(file, &tasks)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}
	return tasks, nil
}

func ListTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("📭 No tasks yet.")
		return
	}
	totalTasks := len(tasks)
	fmt.Printf("📋 Your Tasks(%d): \n", totalTasks)
	for _, task := range tasks {
		fmt.Printf("%d. %s | Status: %s \n", task.ID, task.Content, task.Status)
	}
}

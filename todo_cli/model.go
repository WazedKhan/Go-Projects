package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Task struct {
	ID        int        `json:"id"`
	Content   string     `json:"content"`
	Status    string     `json:"status"`
	DueDate   *string    `json:"dueDate"`
	CreatedAt *time.Time `json:"createdAt"`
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

func storeTasks(tasks []Task) error {
	content, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(DATA, content, 0644)
}

func AddTask(tasks []Task, task Task) error {
	task.ID = len(tasks)
	task.Status = OPEN
	now := time.Now()
	task.CreatedAt = &now
	tasks = append(tasks, task)
	err := storeTasks(tasks)
	if err != nil {
		return err
	}
	fmt.Println("✅ Added task:", task.Content, "| Status:", OPEN)
	return nil
}

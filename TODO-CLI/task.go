package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	DueDate string `json:"due_date,omitempty"`
}

func LoadTasks() ([]Task, error) {
	file, err := os.ReadFile(DB)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil // no tasks yet
		}
		return nil, fmt.Errorf("failed to open tasks file: %v", err)
	}

	var tasks []Task
	unmarshalErr := json.Unmarshal(file, &tasks)
	if unmarshalErr != nil {
		return nil, fmt.Errorf("failed to unmarshal tasks file: %v", unmarshalErr)
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(DB, data, 0644)
}

func AddTask(tasks []Task, name string, dueDate string) ([]Task, error) {
	newTask := Task{
		ID:      len(tasks) + 1,
		Name:    name,
		Status:  OPEN,
		DueDate: dueDate,
	}
	tasks = append(tasks, newTask)

	err := saveTasks(tasks)
	if err != nil {
		return tasks, err
	}
	fmt.Println("✅ Added task:", name, "| Due:", dueDate, "| Status:", OPEN)
	return tasks, nil
}

func ListTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("📭 No tasks yet.")
		return
	}
	totalTask := len(tasks)
	fmt.Printf("📋 Your Tasks(%d): \n", totalTask)
	for _, t := range tasks {
		fmt.Printf("%d. %s | Status: %s | Due: %s\n", t.ID, t.Name, t.Status, t.DueDate)
	}
}

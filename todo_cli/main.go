package main

import (
	"fmt"
	"strings"
)

func PrintHelp() {
	fmt.Println("\n📝 Available commands:")
	fmt.Println("----------------------")
	commands := map[string]string{
		"add":  "Add a new task: todo add <task>",
		"list": "List all tasks: todo list",
		//"done":   "Mark a task as done: todo done <task_id>",
		//"delete": "Delete a task: todo delete <task_id>",
		//"help":   "Show this help message: todo help",
		"quit": "Exit the application: todo quit or q",
	}

	for cmd, desc := range commands {
		fmt.Printf("• %-7s → %s\n", cmd, desc)
	}
	fmt.Println()
}

func main() {
	fmt.Println("Welcome to the TODO CLI application!")
	PrintHelp()
	for {
		input := TakeInput()
		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}
		if strings.TrimSpace(input) == QUIT || strings.TrimSpace(input) == "q" {
			fmt.Println("Exiting the application. 👋 Goodbye!")
			break
		}

		if parts[0] != PREFIX {
			fmt.Println("⚠️ Command must start with 'todo'")
			continue
		}

		if len(parts) < 2 {
			fmt.Println("⚠️ Missing command. Type 'todo help'")
			continue
		}

		cmd, value, err := ParsePrompt(input)
		if err != nil {
			fmt.Println(err)
			continue
		}
		tasks, err := LoadTasks()
		if err != nil {
			fmt.Println(err)
		}

		switch cmd {
		case QUIT:
			fmt.Println("Exiting the application. Goodbye!")
			break
		case ADD:
			task := Task{
				Content: value,
			}
			err := AddTask(tasks, task)
			if err != nil {
				fmt.Println(err)
			}
		case LIST:
			ListTasks(tasks)
		}
	}
}

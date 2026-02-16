package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func takeInput() string {
	fmt.Print(">>> ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return input
}

func main() {
	fmt.Println("=========== Welcome to TODO CLI ===========")
	tasks, err := LoadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}

	for {

		input := takeInput()
		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		if parts[0] != PREFIX {
			fmt.Println("⚠️ Command must start with 'todo'")
			continue
		}

		if len(parts) < 2 {
			fmt.Println("⚠️ Missing command. Type 'todo help'")
			continue
		}

		command := parts[1]

		switch command {
		case QUIT:
			fmt.Println("👋 Goodbye")
			return
		case HELP:
			fmt.Println("Available commands: todo add <task>, todo list, todo quit")
		case LIST:
			ListTasks(tasks)
		case ADD:
			name, dueDate, err := ParseAddCommand(input)
			if err != nil {
				fmt.Println(err)
			}

			tasks, err = AddTask(tasks, name, dueDate)
			if err != nil {
				fmt.Println("❌ Error saving task:", err)
			}
		default:
			fmt.Println("❓ Unknown command. Type 'todo help'")
		}
	}
}

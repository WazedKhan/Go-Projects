package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Welcome to the TODO CLI application!")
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
			fmt.Printf("Adding task: %s\n", value)
		case LIST:
			ListTasks(tasks)
		}
	}
}

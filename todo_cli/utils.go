package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func TakeInput() string {
	print(">>> ")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return input
}

func ParsePrompt(prompt string) (string, string, error) {
	fields := strings.Fields(prompt)
	if len(fields) < 2 {
		return "", "", fmt.Errorf("usage: todo add <task>")
	}

	cmd := strings.TrimSpace(fields[1])
	value := strings.TrimSpace(prompt[len(PREFIX+" "+fields[1])+1:])
	value = strings.Trim(value, `"`)
	return cmd, value, nil

}

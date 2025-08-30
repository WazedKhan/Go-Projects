package main

import (
	"fmt"
	"strings"
)

func ParseAddCommand(cmd string) (name string, due string, err error) {
	fields := strings.Fields(cmd)

	if len(fields) < 3 {
		return "", "", fmt.Errorf("usage: todo add <task> [due_date]")
	}
	rest := strings.TrimSpace(cmd[len(PREFIX+" "+ADD):])
	rest = strings.Trim(rest, `"`)
	name = rest
	due = ""
	return name, due, nil
}

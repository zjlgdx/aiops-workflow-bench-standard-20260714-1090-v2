package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

type todo struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
	Title  string `json:"title"`
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "version" {
		fmt.Fprintln(stdout, "todo-bench seed")
		return 0
	}

	if len(args) == 2 && args[0] == "add" {
		title := strings.TrimSpace(args[1])
		if title == "" {
			fmt.Fprintln(stderr, "title must not be empty")
			return 1
		}

		path, ok := databasePath(stderr)
		if !ok {
			return 1
		}
		todos, err := loadTodos(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		id := nextID(todos)
		todos = append(todos, todo{ID: id, Status: "active", Title: title})
		if err := saveTodos(path, todos); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintf(stdout, "added %d\n", id)
		return 0
	}

	if len(args) > 0 && args[0] == "done" {
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: todo done <id>")
			return 2
		}
		id, err := strconv.Atoi(args[1])
		if err != nil || id < 1 {
			fmt.Fprintf(stderr, "invalid todo ID: %s\n", args[1])
			return 1
		}

		path, ok := databasePath(stderr)
		if !ok {
			return 1
		}
		todos, err := loadTodos(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for i := range todos {
			if todos[i].ID != id {
				continue
			}
			if todos[i].Status != "done" {
				todos[i].Status = "done"
				if err := saveTodos(path, todos); err != nil {
					fmt.Fprintln(stderr, err)
					return 1
				}
			}
			fmt.Fprintf(stdout, "completed %d\n", id)
			return 0
		}
		fmt.Fprintf(stderr, "todo %d not found\n", id)
		return 1
	}

	if len(args) > 0 && args[0] == "list" {
		status := ""
		switch {
		case len(args) == 1:
		case len(args) == 3 && args[1] == "--status":
			status = args[2]
			if status != "active" && status != "done" {
				fmt.Fprintf(stderr, "unsupported status: %s\n", status)
				return 1
			}
		default:
			fmt.Fprintln(stderr, "usage: todo list [--status active|done]")
			return 2
		}

		path, ok := databasePath(stderr)
		if !ok {
			return 1
		}
		todos, err := loadTodos(path)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		sort.Slice(todos, func(i, j int) bool {
			return todos[i].ID < todos[j].ID
		})
		for _, item := range todos {
			if status != "" && item.Status != status {
				continue
			}
			fmt.Fprintf(stdout, "%d\t%s\t%s\n", item.ID, item.Status, item.Title)
		}
		return 0
	}

	fmt.Fprintln(stderr, "usage: todo <add|list|done>")
	return 2
}

func databasePath(stderr io.Writer) (string, bool) {
	path := os.Getenv("TODO_DB")
	if path == "" {
		fmt.Fprintln(stderr, "TODO_DB must be set")
		return "", false
	}
	return path, true
}

func loadTodos(path string) ([]todo, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read todo database: %w", err)
	}

	var todos []todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("read todo database: %w", err)
	}
	return todos, nil
}

func nextID(todos []todo) int {
	maxID := 0
	for _, item := range todos {
		if item.ID > maxID {
			maxID = item.ID
		}
	}
	return maxID + 1
}

func saveTodos(path string, todos []todo) error {
	data, err := json.Marshal(todos)
	if err != nil {
		return fmt.Errorf("write todo database: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write todo database: %w", err)
	}
	return nil
}

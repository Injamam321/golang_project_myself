package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

const storeFile = "tasks.json"

// loadTasks reads tasks.json and returns the slice of tasks.
// If the file doesn't exist it returns an empty slice.
func loadTasks() ([]Task, error) {
	if _, err := os.Stat(storeFile); os.IsNotExist(err) {
		return []Task{}, nil
	}
	b, err := os.ReadFile(storeFile)
	if err != nil {
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// saveTasks writes tasks to tasks.json atomically.
func saveTasks(tasks []Task) error {
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	tmp := storeFile + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, storeFile)
}

func nextID(tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func cmdAdd(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: todo add \"task title\"")
		return
	}
	title := strings.Join(args, " ")
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}
	t := Task{ID: nextID(tasks), Title: title, Done: false}
	tasks = append(tasks, t)
	if err := saveTasks(tasks); err != nil {
		fmt.Println("Error saving task:", err)
		return
	}
	fmt.Printf("Added task: #%d %s\n", t.ID, t.Title)
}

func cmdList() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found. Add one with: todo add \"Buy milk\"")
		return
	}
	fmt.Println("Your tasks:")
	for _, t := range tasks {
		status := "[ ]"
		if t.Done {
			status = "[x]"
		}
		fmt.Printf("%s #%d %s\n", status, t.ID, t.Title)
	}
}

func cmdDone(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: todo done <id>")
		return
	}
	idStr := args[0]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("ID must be a number.")
		return
	}
	tasks, err := loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks:", err)
		return
	}
	found := false
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			found = true
			break
		}
	}
	if !found {
		fmt.Println("No task found with ID:", id)
		return
	}
	if err := saveTasks(tasks); err != nil {
		fmt.Println("Error saving tasks:", err)
		return
	}
	fmt.Println("Marked task as done:", id)
}

func cmdClear() {
	if err := saveTasks([]Task{}); err != nil {
		fmt.Println("Error clearing tasks:", err)
		return
	}
	fmt.Println("All tasks cleared.")
}

func printHelp(prog string) {
	fmt.Printf("Usage: %s <command> [args]\n", prog)
	fmt.Println("Commands:")
	fmt.Println("  add \"task title\"   - add a new task")
	fmt.Println("  list                - list all tasks")
	fmt.Println("  done <id>           - mark a task done")
	fmt.Println("  clear               - delete all tasks")
	fmt.Println("  help                - show this help")
}

func main() {
	prog := filepath.Base(os.Args[0])
	if len(os.Args) < 2 {
		printHelp(prog)
		return
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "add":
		cmdAdd(args)
	case "list":
		cmdList()
	case "done":
		cmdDone(args)
	case "clear":
		cmdClear()
	case "help":
		printHelp(prog)
	default:
		fmt.Println("Unknown command:", cmd)
		printHelp(prog)
	}
}
